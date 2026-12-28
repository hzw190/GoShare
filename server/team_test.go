package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPasswordChangeAndTeamDissolve(t *testing.T) {
	t.Setenv("GOSHARE_SECURE", "0")
	dir := t.TempDir()
	a := newApp(dir)
	defer a.db.Close()
	srv := httptest.NewServer(a.handler(nil))
	defer srv.Close()
	root := person{t: t, url: srv.URL}
	owner := root.user("owner2")
	member := root.user("member2")
	tid := owner.call("create", obj{"name": "dissolve"}, 200)["team"]
	code := owner.call("invite", obj{"team": tid}, 200)["invite"]
	member.call("apply", obj{"invite": code}, 200)
	apps := owner.call("state", obj{"team": tid}, 200)["applications"].([]any)
	owner.call("approve", obj{"team": tid, "id": int64(apps[0].(obj)["id"].(float64))}, 200)

	owner.call("password", obj{"current": "wrong", "next": "new-local-2026"}, 401)
	owner.call("password", obj{"current": "test-local-2026", "next": "new-local-2026"}, 200)
	owner.call("logout", nil, 200)
	owner.call("login", obj{"email": "owner2@example.test", "password": "test-local-2026"}, 401)
	owner.call("login", obj{"email": "owner2@example.test", "password": "new-local-2026"}, 200)

	member.call("dissolve", obj{"team": tid}, 403)
	owner.call("dissolve", obj{"team": tid}, 200)
	state := owner.call("state", nil, 200)
	if len(state["teams"].([]any)) != 0 {
		t.Fatal("team still listed for owner")
	}
	state = member.call("state", nil, 200)
	notices := state["notices"].([]any)
	if len(notices) != 1 {
		t.Fatalf("expected one notice, got %v", notices)
	}
	notice := notices[0].(obj)
	if notice["title"] != "车队已解散" {
		t.Fatal(notice)
	}
	id := int64(notice["id"].(float64))
	member.call("notice", obj{"id": id}, 200)
	state = member.call("state", nil, 200)
	if len(state["notices"].([]any)) != 0 {
		t.Fatal("notice not marked read")
	}
	if count(a.db, "SELECT count(*) FROM teams") != 0 ||
		count(a.db, "SELECT count(*) FROM members") != 0 ||
		count(a.db, "SELECT count(*) FROM invites") != 0 {
		t.Fatal("team data not removed")
	}
}

func TestKeySecretCopy(t *testing.T) {
	t.Setenv("GOSHARE_SECURE", "0")
	dir := t.TempDir()
	a := newApp(dir)
	defer a.db.Close()
	srv := httptest.NewServer(a.handler(nil))
	defer srv.Close()
	root := person{t: t, url: srv.URL}
	owner := root.user("keyowner")
	other := root.user("keyother")
	tid := owner.call("create", obj{"name": "keys"}, 200)["team"]
	secret := owner.call("key", obj{"team": tid, "name": "laptop"}, 200)["secret"].(string)
	state := owner.call("state", obj{"team": tid}, 200)
	keys := state["keys"].([]any)
	if len(keys) != 1 || keys[0].(obj)["copyable"] != 1.0 {
		t.Fatalf("expected copyable key, got %v", keys)
	}
	id := int64(keys[0].(obj)["id"].(float64))
	got := owner.call("keySecret", obj{"id": id}, 200)["secret"]
	if got != secret {
		t.Fatal("keySecret did not return full key")
	}
	other.call("keySecret", obj{"id": id}, 404)
	// Legacy keys without encrypted secret rotate to a new copyable key.
	var ownerID int64
	check(a.db.QueryRow("SELECT owner FROM teams WHERE id=?", int64(tid.(float64))).Scan(&ownerID))
	run(a.db, "INSERT INTO keys(team,uid,label,prefix,hash,at) VALUES(?,?,?,?,?,?)", tid, ownerID, "legacy", "gs_legacy", hash("gs_legacy"), now())
	var legacy int64
	check(a.db.QueryRow("SELECT id FROM keys WHERE label='legacy'").Scan(&legacy))
	rotated := owner.call("keySecret", obj{"id": legacy}, 200)
	if rotated["rotated"] != true || !strings.HasPrefix(rotated["secret"].(string), "gs_") {
		t.Fatal("legacy key was not rotated")
	}
	if owner.call("keySecret", obj{"id": legacy}, 200)["secret"] != rotated["secret"] {
		t.Fatal("rotated key not stable")
	}
}

func TestMemberDailySeries(t *testing.T) {
	a := fixture(t)
	n := now()
	run(a.db, "INSERT INTO requests(team,uid,at,model,allowance,state) VALUES(1,1,?,'x',?, 'ok')", n-3600, scale)
	run(a.db, "INSERT INTO requests(team,uid,at,model,allowance,state) VALUES(1,2,?,'x',?, 'ok')", n-3600, 2*scale)
	rows := a.state(1, 1)["memberDaily"].([]obj)
	if len(rows) != 2 {
		t.Fatalf("member daily rows %v", rows)
	}
	total := int64(0)
	for _, row := range rows {
		total += row["allowance"].(int64)
		if (row["at"].(int64))%86400 != 0 {
			t.Fatalf("bucket alignment %v", row)
		}
	}
	if total != int64(3*scale) {
		t.Fatalf("member daily total %d", total)
	}
}
