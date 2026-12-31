package server

import (
	"crypto/cipher"
	"database/sql"
	_ "embed"
	"fmt"
	"sort"
)

const idMin = int64(100000000000)

//go:embed schema.sql
var schema string

func migrate(db *sql.DB, box cipher.AEAD) {
	var version int
	check(db.QueryRow("PRAGMA user_version").Scan(&version))
	run(db, schema)

	// Older databases may lack the encrypted columns read by migrateLegacyIDs.
	ensureColumn := func(table, name, definition string) {
		if count(db, "SELECT count(*) FROM pragma_table_info(?) WHERE name=?", table, name) == 0 {
			run(db, "ALTER TABLE "+table+" ADD COLUMN "+name+" "+definition)
		}
	}
	ensureColumn("invites", "token", "BLOB")
	ensureColumn("keys", "secret", "BLOB")
	ensureColumn("keys", "disabled", "INTEGER NOT NULL DEFAULT 0")
	ensureColumn("teams", "plan", "TEXT NOT NULL DEFAULT ''")
	ensureColumn("request_meta", "session_source", "TEXT")
	ensureColumn("request_meta", "session_key", "TEXT")
	ensureColumn("request_meta", "session_hint", "TEXT")
	migrateLegacyIDs(db, box)
	switch {
	case version == 7:
		// Undo the short-lived raw-allowance experiment: restore ÷6
		// subscription-price scale for both consumption and budgets.
		run(db, "UPDATE requests SET allowance=CAST(ROUND(allowance/6.0) AS INTEGER) WHERE allowance<>0")
		run(db, "UPDATE teams SET budget=CAST(ROUND(budget/6.0) AS INTEGER) WHERE budget<>0")
	case version < 6:
		// Older databases stored raw opencode.allowance values (Go full monthly
		// allowance = 60 units); normalize them to subscription-price dollars.
		run(db, "UPDATE requests SET allowance=CAST(ROUND(allowance/6.0) AS INTEGER) WHERE allowance<>0")
	}
	run(db, "PRAGMA user_version=8")
}

// migrateLegacyIDs replaces legacy sequential identifiers with fixed-length
// random IDs across every table and re-encrypts values bound to team IDs.
// It is a no-op for databases that already use fixed-length IDs.
func migrateLegacyIDs(db *sql.DB, box cipher.AEAD) {
	n := count(db, `SELECT
	 (SELECT count(*) FROM users WHERE id<?)+
	 (SELECT count(*) FROM teams WHERE id<?)+
	 (SELECT count(*) FROM requests WHERE id<?)+
	 (SELECT count(*) FROM keys WHERE id<?)+
	 (SELECT count(*) FROM audit WHERE id<?)+
	 (SELECT count(*) FROM notices WHERE id<?)`,
		idMin, idMin, idMin, idMin, idMin, idMin)
	if n == 0 {
		return
	}
	run(db, "PRAGMA foreign_keys=OFF")
	defer run(db, "PRAGMA foreign_keys=ON")
	tx, err := db.Begin()
	check(err)
	defer tx.Rollback()

	fresh := func(used map[int64]bool) int64 {
		for {
			id := newID()
			if !used[id] {
				used[id] = true
				return id
			}
		}
	}
	remap := func(table string) map[int64]int64 {
		out := map[int64]int64{}
		used := map[int64]bool{}
		var olds []int64
		for _, row := range query(tx, "SELECT id FROM "+table) {
			old := row["id"].(int64)
			olds = append(olds, old)
			used[old] = true
		}
		for _, old := range olds {
			out[old] = fresh(used)
		}
		return out
	}
	users := remap("users")
	teams := remap("teams")
	requests := remap("requests")
	keys := remap("keys")
	audits := remap("audit")
	notices := remap("notices")

	// Re-encrypt blobs whose AEAD associated data contains the old team ID.
	for old, next := range teams {
		var secret []byte
		err := tx.QueryRow("SELECT secret FROM teams WHERE id=?", old).Scan(&secret)
		if err == nil && len(secret) > 0 {
			plain, openErr := box.Open(nil, nil, secret, []byte(fmt.Sprint(old)))
			check(openErr)
			run(tx, "UPDATE teams SET secret=? WHERE id=?", box.Seal(nil, nil, plain, []byte(fmt.Sprint(next))), old)
		}
		var token []byte
		err = tx.QueryRow("SELECT token FROM invites WHERE team=?", old).Scan(&token)
		if err == nil && len(token) > 0 {
			plain, openErr := box.Open(nil, nil, token, []byte("invite:"+fmt.Sprint(old)))
			check(openErr)
			run(tx, "UPDATE invites SET token=? WHERE team=?", box.Seal(nil, nil, plain, []byte("invite:"+fmt.Sprint(next))), old)
		}
	}
	for old := range keys {
		var team int64
		var secret []byte
		err := tx.QueryRow("SELECT team,secret FROM keys WHERE id=?", old).Scan(&team, &secret)
		check(err)
		if len(secret) > 0 {
			plain, openErr := box.Open(nil, nil, secret, []byte("key:"+fmt.Sprint(team)))
			check(openErr)
			run(tx, "UPDATE keys SET secret=? WHERE id=?", box.Seal(nil, nil, plain, []byte("key:"+fmt.Sprint(teams[team]))), old)
		}
	}

	// Replace legacy "#<uid>" text in historical audit actions with names.
	// Replace longer IDs first so "#2" cannot rewrite part of "#23".
	oldUsers := make([]int64, 0, len(users))
	for old := range users {
		oldUsers = append(oldUsers, old)
	}
	sort.Slice(oldUsers, func(i, j int) bool { return oldUsers[i] > oldUsers[j] })
	for _, old := range oldUsers {
		var name string
		check(tx.QueryRow("SELECT name FROM users WHERE id=?", old).Scan(&name))
		tag := fmt.Sprintf("#%d", old)
		run(tx, "UPDATE audit SET action=replace(action,?,?) WHERE instr(action,?)>0", tag, name, tag)
	}

	for old, next := range users {
		run(tx, "UPDATE users SET id=? WHERE id=?", next, old)
		run(tx, "UPDATE sessions SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE members SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE applications SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE requests SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE keys SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE audit SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE notices SET uid=? WHERE uid=?", next, old)
		run(tx, "UPDATE rules SET uid=? WHERE uid=?", next, old)
	}
	for old, next := range teams {
		run(tx, "UPDATE teams SET id=?,owner=? WHERE id=?", next, users[ownerOf(tx, old)], old)
		run(tx, "UPDATE members SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE invites SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE applications SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE keys SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE requests SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE snapshots SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE audit SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE rules SET team=? WHERE team=?", next, old)
		run(tx, "UPDATE model_cache SET key=? WHERE key=?", next, old)
	}
	for old, next := range requests {
		run(tx, "UPDATE requests SET id=? WHERE id=?", next, old)
		run(tx, "UPDATE request_meta SET request=? WHERE request=?", next, old)
	}
	for old, next := range keys {
		run(tx, "UPDATE keys SET id=? WHERE id=?", next, old)
	}
	for old, next := range audits {
		run(tx, "UPDATE audit SET id=? WHERE id=?", next, old)
		run(tx, "UPDATE audit_info SET event=? WHERE event=?", next, old)
	}
	for old, next := range notices {
		run(tx, "UPDATE notices SET id=? WHERE id=?", next, old)
	}
	check(tx.Commit())
	if rows := query(db, "PRAGMA foreign_key_check"); len(rows) > 0 {
		panic(fmt.Sprintf("foreign key check failed after ID migration: %v", rows))
	}
}

func ownerOf(tx *sql.Tx, team int64) int64 {
	var owner int64
	check(tx.QueryRow("SELECT owner FROM teams WHERE id=?", team).Scan(&owner))
	return owner
}
