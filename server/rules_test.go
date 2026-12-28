package server

import (
	"strings"
	"testing"
)

func expectAPI(t *testing.T, status int, f func()) {
	t.Helper()
	defer func() {
		p, ok := recover().(apiError)
		if !ok || p.status != status {
			t.Fatalf("got %v want HTTP %d", p, status)
		}
	}()
	f()
}

func TestRulesAndEnforcement(t *testing.T) {
	a := fixture(t)
	run(a.db, "INSERT INTO requests(team,uid,at,model,code,state) VALUES(1,1,?,'alpha',200,'ok')", now())

	// Team default: only alpha is allowed. Whitespace and duplicates are normalised.
	a.mutate(1, input{Team: 1, ID: 0, Models: []string{"alpha", " alpha ", ""}}, "rule")
	state := a.state(1, 1)
	rules := state["rules"].([]obj)
	if len(rules) != 1 || rules[0]["uid"] != int64(0) {
		t.Fatalf("rules %v", rules)
	}
	if models := rules[0]["models"].([]string); len(models) != 1 || models[0] != "alpha" {
		t.Fatalf("models %v", models)
	}
	if models := state["availableModels"].([]string); len(models) != 1 || models[0] != "alpha" {
		t.Fatalf("available models %v", models)
	}
	if !modelAllowed(a.db, 1, 2, "alpha") || modelAllowed(a.db, 1, 2, "beta") {
		t.Fatal("team default not enforced")
	}

	// A member rule overrides the team default for that member only.
	a.mutate(1, input{Team: 1, ID: 2, Models: []string{"beta"}}, "rule")
	if !modelAllowed(a.db, 1, 2, "beta") || modelAllowed(a.db, 1, 2, "alpha") {
		t.Fatal("member rule did not override default")
	}
	if !modelAllowed(a.db, 1, 1, "alpha") || modelAllowed(a.db, 1, 1, "beta") {
		t.Fatal("member rule leaked to owner")
	}
	if len(a.state(1, 1)["rules"].([]obj)) != 2 {
		t.Fatal("missing member rule in state")
	}

	// The gateway refuses disallowed models before reserving a request row.
	enc := []byte("test")
	run(a.db, "UPDATE teams SET secret=? WHERE id=1", enc)
	run(a.db, "INSERT INTO keys(team,uid,label,prefix,hash,at) VALUES(1,1,'k','gs_','hash1',?),(1,2,'k','gs_','hash2',?)", now(), now())
	a.reserve(1, 1, "hash1", enc, "alpha")
	run(a.db, "DELETE FROM requests")
	expectAPI(t, 403, func() { a.reserve(1, 1, "hash1", enc, "beta") })
	a.reserve(1, 2, "hash2", enc, "beta")
	run(a.db, "DELETE FROM requests")
	expectAPI(t, 403, func() { a.reserve(1, 2, "hash2", enc, "alpha") })

	// Deleting a member rule falls back to the team default.
	a.mutate(1, input{Team: 1, ID: 2}, "rule")
	if !modelAllowed(a.db, 1, 2, "alpha") || modelAllowed(a.db, 1, 2, "beta") {
		t.Fatal("fallback to team default failed")
	}
	// Deleting the default restores unrestricted access.
	a.mutate(1, input{Team: 1, ID: 0}, "rule")
	if !modelAllowed(a.db, 1, 2, "gamma") {
		t.Fatal("unrestricted access not restored")
	}

	// Only the owner can edit rules; targets and model IDs are validated.
	expectAPI(t, 403, func() {
		a.mutate(2, input{Team: 1, ID: 0, Models: []string{"alpha"}}, "rule")
	})
	expectAPI(t, 404, func() {
		a.mutate(1, input{Team: 1, ID: 99, Models: []string{"alpha"}}, "rule")
	})
	expectAPI(t, 400, func() {
		a.mutate(1, input{Team: 1, ID: 0, Models: []string{"bad\nmodel"}}, "rule")
	})

	// Audit records describe the change without leaking anything sensitive.
	events := a.logs(1, input{Team: 1, Action: "audit", Outcome: "update", Name: "模型规则"})["rows"].([]obj)
	if len(events) == 0 || !strings.Contains(events[0]["action"].(string), "模型规则") {
		t.Fatalf("missing rule audit %v", events)
	}
}
