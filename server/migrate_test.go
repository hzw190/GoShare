package server

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyIDMigration(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	box := a.box
	run(a.db, "INSERT INTO users(id,email,name,password) VALUES(1,'o@test.invalid','Owner',x'00'),(2,'m@test.invalid','Mika',x'00')")
	teamSecret := box.Seal(nil, nil, []byte("upstream-secret"), []byte("1"))
	run(a.db, "INSERT INTO teams(id,name,owner,seats,secret,plan) VALUES(1,'Team',1,2,?,'go')", teamSecret)
	run(a.db, "INSERT INTO members(team,uid,weight) VALUES(1,1,2),(1,2,1)")
	invite := box.Seal(nil, nil, []byte("invite-code"), []byte("invite:1"))
	run(a.db, "INSERT INTO invites(team,hash,expires,token) VALUES(1,'ihash',9999999999,?)", invite)
	run(a.db, "INSERT INTO applications(team,uid,at) VALUES(1,2,100)")
	keySecret := box.Seal(nil, nil, []byte("gs_full_key"), []byte("key:1"))
	run(a.db, "INSERT INTO keys(id,team,uid,label,prefix,hash,at,secret) VALUES(7,1,1,'laptop','gs_prefix','khash',100,?)", keySecret)
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,allowance,price,state) VALUES(9,1,2,?,'m',123,456,'ok')", now())
	run(a.db, "INSERT INTO request_meta(request,endpoint,session_source,session_key,session_hint) VALUES(9,'/v1/responses','derived','abcdef0123456789','derived:system+user+tools')")
	run(a.db, "INSERT INTO snapshots(team,at,monthly,reset) VALUES(1,100,5,200)")
	run(a.db, "INSERT INTO audit(id,team,uid,action,at) VALUES(5,1,1,'同意成员 #2 加入',?)", now())
	run(a.db, "INSERT INTO audit_info(event,operation,resource,kind,changes) VALUES(5,'create','Mika','成员','角色 · 成员')")
	run(a.db, "INSERT INTO rules(team,uid,models,updated_at) VALUES(1,0,'[\"m\"]',100),(1,2,'[\"m\"]',100)")
	run(a.db, "INSERT INTO model_cache(key,models,updated_at) VALUES(1,'[]',100)")
	run(a.db, "INSERT INTO notices(id,uid,kind,title,body,at) VALUES(3,2,'team_dissolved','车队已解散','x',100)")
	run(a.db, "INSERT INTO sessions(hash,uid,expires) VALUES('shash',1,9999999999)")
	check(a.db.Close())

	b := newApp(dir)
	defer b.db.Close()
	var owner, mate, team, request, key, audit, notice int64
	check(b.db.QueryRow("SELECT id FROM users WHERE email='o@test.invalid'").Scan(&owner))
	check(b.db.QueryRow("SELECT id FROM users WHERE email='m@test.invalid'").Scan(&mate))
	check(b.db.QueryRow("SELECT id FROM teams WHERE name='Team'").Scan(&team))
	check(b.db.QueryRow("SELECT id FROM requests WHERE model='m'").Scan(&request))
	check(b.db.QueryRow("SELECT id FROM keys WHERE label='laptop'").Scan(&key))
	check(b.db.QueryRow("SELECT id FROM audit WHERE action LIKE '同意成员%'").Scan(&audit))
	check(b.db.QueryRow("SELECT id FROM notices WHERE title='车队已解散'").Scan(&notice))
	for name, id := range map[string]int64{"owner": owner, "mate": mate, "team": team, "request": request, "key": key, "audit": audit, "notice": notice} {
		if id < idMin || id > 999999999999 {
			t.Fatalf("%s ID is not 12 digits: %d", name, id)
		}
	}
	var teamOwner, memberUID, requestUID, keyTeam, keyUID, auditUID, noticeUID, sessionUID int64
	var metaRequest, ruleUID int64
	var action, models string
	check(b.db.QueryRow("SELECT owner FROM teams WHERE id=?", team).Scan(&teamOwner))
	check(b.db.QueryRow("SELECT uid FROM members WHERE team=? AND uid=?", team, mate).Scan(&memberUID))
	check(b.db.QueryRow("SELECT uid FROM requests WHERE id=?", request).Scan(&requestUID))
	check(b.db.QueryRow("SELECT team,uid FROM keys WHERE id=?", key).Scan(&keyTeam, &keyUID))
	check(b.db.QueryRow("SELECT uid,action FROM audit WHERE id=?", audit).Scan(&auditUID, &action))
	check(b.db.QueryRow("SELECT uid FROM notices WHERE id=?", notice).Scan(&noticeUID))
	check(b.db.QueryRow("SELECT uid FROM sessions WHERE hash='shash'").Scan(&sessionUID))
	check(b.db.QueryRow("SELECT request FROM request_meta").Scan(&metaRequest))
	check(b.db.QueryRow("SELECT uid FROM rules WHERE uid>0").Scan(&ruleUID))
	check(b.db.QueryRow("SELECT models FROM rules WHERE uid=0").Scan(&models))
	if teamOwner != owner || memberUID != mate || requestUID != mate || keyTeam != team || keyUID != owner || auditUID != owner || noticeUID != mate || sessionUID != owner || metaRequest != request || ruleUID != mate {
		t.Fatalf("foreign references not remapped: owner=%d mate=%d team=%d req=%d key=%d audit=%d notice=%d session=%d meta=%d rule=%d", owner, mate, team, request, key, audit, notice, sessionUID, metaRequest, ruleUID)
	}
	if action != "同意成员 Mika 加入" {
		t.Fatalf("audit action not cleaned: %q", action)
	}
	if count(b.db, "SELECT count(*) FROM model_cache WHERE key=?", team) != 1 {
		t.Fatal("model cache key not remapped")
	}
	var cipher []byte
	check(b.db.QueryRow("SELECT secret FROM teams WHERE id=?", team).Scan(&cipher))
	if b.decrypt(team, cipher) != "upstream-secret" {
		t.Fatal("team secret not re-encrypted")
	}
	var token []byte
	check(b.db.QueryRow("SELECT token FROM invites WHERE team=?", team).Scan(&token))
	if raw, err := b.box.Open(nil, nil, token, []byte("invite:"+fmt.Sprint(team))); err != nil || string(raw) != "invite-code" {
		t.Fatalf("invite token not re-encrypted: %v %q", err, raw)
	}
	var keyCipher []byte
	check(b.db.QueryRow("SELECT secret FROM keys WHERE id=?", key).Scan(&keyCipher))
	if raw, err := b.box.Open(nil, nil, keyCipher, []byte("key:"+fmt.Sprint(team))); err != nil || string(raw) != "gs_full_key" {
		t.Fatalf("key secret not re-encrypted: %v %q", err, raw)
	}
}

func TestInviteTokenPersistenceAndMigration(t *testing.T) {
	dir := t.TempDir()
	check(os.WriteFile(filepath.Join(dir, "master.key"), make([]byte, 32), 0600))
	db, err := sql.Open("sqlite", filepath.Join(dir, "goshare.db"))
	check(err)
	// Simulate a pre-token invites table to exercise the additive migration.
	run(db, "CREATE TABLE invites(team INTEGER PRIMARY KEY, hash TEXT UNIQUE NOT NULL, expires INTEGER NOT NULL)")
	check(db.Close())

	a := newApp(dir)
	run(a.db, "INSERT INTO users VALUES(1,'o@test.invalid','Owner',x'00'),(2,'m@test.invalid','Mate',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats) VALUES(1,'Team',1,2)")
	run(a.db, "INSERT INTO members VALUES(1,1,1),(1,2,1)")
	inv := a.mutate(1, input{Team: 1}, "invite")["invite"].(string)
	if got := a.localState(1, 1, 0)["invite"]; got != inv {
		t.Fatalf("owner invite token %v want %v", got, inv)
	}
	if got := a.localState(2, 1, 0)["invite"]; got != nil {
		t.Fatalf("member saw invite token %v", got)
	}
	check(a.db.Close())
	b := newApp(dir)
	defer b.db.Close()
	var ownerID, teamID int64
	check(b.db.QueryRow("SELECT id FROM users WHERE email='o@test.invalid'").Scan(&ownerID))
	check(b.db.QueryRow("SELECT id FROM teams WHERE name='Team'").Scan(&teamID))
	if ownerID < idMin || teamID < idMin {
		t.Fatalf("legacy IDs were not migrated: owner=%d team=%d", ownerID, teamID)
	}
	if got := b.localState(ownerID, teamID, 0)["invite"]; got != inv {
		t.Fatalf("invite token lost after restart: %v", got)
	}
}

func TestAdditiveUpgrade(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	run(a.db, "INSERT INTO users VALUES(1,'one@test.invalid','Owner',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,budget) VALUES(1,'Team',1,3,?)", 10*scale)
	run(a.db, "INSERT INTO members VALUES(1,1,1)")
	run(a.db, "INSERT INTO requests(team,uid,at,model,state,code,allowance) VALUES(1,1,?,'example','ok',200,120)", now())
	run(a.db, "INSERT INTO audit(team,uid,action,at) VALUES(1,1,'创建了车队',?)", now())
	// Reconstruct the v1 layout inside the temporary fixture only.
	run(a.db, "DROP TABLE request_meta; DROP TABLE audit_info; PRAGMA user_version=1;")
	check(a.db.Close())
	a = newApp(dir)
	defer a.db.Close()
	var uid, tid int64
	check(a.db.QueryRow("SELECT id FROM users WHERE email='one@test.invalid'").Scan(&uid))
	check(a.db.QueryRow("SELECT id FROM teams WHERE name='Team'").Scan(&tid))
	page := a.logs(uid, input{Team: tid, Action: "requests"})["rows"].([]obj)
	if len(page) != 1 || page[0]["ttft"] != nil || page[0]["allowance"] != int64(20) {
		t.Fatal(page)
	}
	if got := count(a.db, "SELECT budget FROM teams WHERE id=?", tid); got != 10*scale {
		t.Fatalf("budget = %d", got)
	}
	events := a.logs(uid, input{Team: tid, Action: "audit", Outcome: "create"})["rows"].([]obj)
	if len(events) != 1 || events[0]["action"] != "创建了车队" {
		t.Fatal(events)
	}
}

func TestRevertIntermediateScale(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	run(a.db, "INSERT INTO users VALUES(1,'one@test.invalid','Owner',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,budget) VALUES(1,'Team',1,3,?)", 60*scale)
	run(a.db, "INSERT INTO members VALUES(1,1,1)")
	run(a.db, "INSERT INTO requests(team,uid,at,model,state,code,allowance) VALUES(1,1,?,'example','ok',200,120)", now())
	run(a.db, "PRAGMA user_version=7")
	check(a.db.Close())
	a = newApp(dir)
	defer a.db.Close()
	if got := count(a.db, "SELECT allowance FROM requests"); got != 20 {
		t.Fatalf("v7 allowance not normalized: %d", got)
	}
	if got := count(a.db, "SELECT budget FROM teams"); got != 10*scale {
		t.Fatalf("v7 budget not normalized: %d", got)
	}
	var version int
	check(a.db.QueryRow("PRAGMA user_version").Scan(&version))
	if version != 8 {
		t.Fatalf("schema version = %d", version)
	}
}

func TestV6KeepsNormalizedScale(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	run(a.db, "INSERT INTO users VALUES(1,'one@test.invalid','Owner',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,budget) VALUES(1,'Team',1,3,?)", 10*scale)
	run(a.db, "INSERT INTO members VALUES(1,1,1)")
	run(a.db, "INSERT INTO requests(team,uid,at,model,state,code,allowance) VALUES(1,1,?,'example','ok',200,20)", now())
	run(a.db, "PRAGMA user_version=6")
	check(a.db.Close())
	a = newApp(dir)
	defer a.db.Close()
	if got := count(a.db, "SELECT allowance FROM requests"); got != 20 {
		t.Fatalf("v6 allowance changed: %d", got)
	}
	if got := count(a.db, "SELECT budget FROM teams"); got != 10*scale {
		t.Fatalf("v6 budget changed: %d", got)
	}
}

func TestUpgradeBeforeKeyEncryption(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	run(a.db, "ALTER TABLE keys DROP COLUMN secret")
	run(a.db, "ALTER TABLE teams DROP COLUMN plan")
	run(a.db, "ALTER TABLE request_meta DROP COLUMN session_key")
	run(a.db, "INSERT INTO users VALUES(1,'old@example.test','Owner',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner) VALUES(1,'Legacy',1)")
	run(a.db, "INSERT INTO members(team,uid) VALUES(1,1)")
	run(a.db, "INSERT INTO keys(id,team,uid,label,prefix,hash,at) VALUES(1,1,1,'Legacy','demo',?,?)", hash("test-only"), now())
	check(a.db.Close())

	b := newApp(dir)
	defer b.db.Close()
	if count(b.db, "SELECT count(*) FROM keys k JOIN teams t ON k.team=t.id WHERE k.id>=? AND k.secret IS NULL AND t.plan=''", idMin) != 1 {
		t.Fatal("legacy key or team missing after upgrade")
	}
	if count(b.db, "SELECT count(*) FROM pragma_table_info('request_meta') WHERE name='session_key'") != 1 {
		t.Fatal("missing request session column")
	}
}
