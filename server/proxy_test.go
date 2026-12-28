package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCompatSessionAndModelRules(t *testing.T) {
	t.Setenv("GOSHARE_SECURE", "0")
	dir := t.TempDir()
	a := newApp(dir)
	defer a.db.Close()
	n := time.Now().UTC()
	m := meters{"rolling": {"ok", 0, n.Add(time.Hour)}, "weekly": {"ok", 0, n.Add(24 * time.Hour)}, "monthly": {"ok", 0, n.Add(48 * time.Hour)}}
	raw, _ := json.Marshal(m)
	enc := a.box.Seal(nil, nil, []byte("upstream-key"), []byte("1"))
	run(a.db, "INSERT INTO users VALUES(1,'u@test.invalid','U',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,secret,synced,meters) VALUES(1,'T',1,3,?,?,?)", enc, now(), string(raw))
	run(a.db, "INSERT INTO members VALUES(1,1,1)")
	key := "gs_compat_test_key"
	run(a.db, "INSERT INTO keys(team,uid,label,prefix,hash,at) VALUES(1,1,'k','gs_compat',?,?)", hash(key), now())
	run(a.db, "INSERT INTO rules(team,uid,models,updated_at) VALUES(1,0,?,?)", `["deepseek-v4.1-flash"]`, now())

	var mu sync.Mutex
	sessions := []string{}
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sessions = append(sessions, r.Header.Get("X-Opencode-Session"))
		mu.Unlock()
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"object":"list","data":[{"id":"deepseek-v4.1-flash"},{"id":"glm-5.3"}]}`)
		case "/openai/v1/chat/completions":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"usage":{"prompt_tokens":2,"completion_tokens":3,"opencode":{"billing_source":"go","allowance":0.001}}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer fake.Close()
	a.base = fake.URL
	srv := httptest.NewServer(a.handler(nil))
	defer srv.Close()

	call := func(method, path, body, session string) (int, string) {
		r, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		if session != "" {
			r.Header.Set("X-Opencode-Session", session)
		}
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	status, body := call("GET", "/v1/models", "", "")
	if status != 200 || !strings.Contains(body, "deepseek-v4.1-flash") || strings.Contains(body, "glm-5.3") {
		t.Fatalf("models not filtered: %d %s", status, body)
	}
	// No x-opencode-session: same conversation keeps one stable session.
	for i := 0; i < 2; i++ {
		status, body = call("POST", "/v1/chat/completions", `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"first turn"}]}`, "")
		if status != 200 {
			t.Fatalf("missing session rejected: %d %s", status, body)
		}
	}
	// A different conversation gets a different derived session.
	status, body = call("POST", "/v1/chat/completions", `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"another chat"}]}`, "")
	if status != 200 {
		t.Fatalf("second conversation failed: %d %s", status, body)
	}
	// Explicit session header is forwarded unchanged.
	status, body = call("POST", "/v1/chat/completions", `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"first turn"}]}`, "conv-abc")
	if status != 200 {
		t.Fatalf("explicit session failed: %d %s", status, body)
	}
	// Model outside the rule is rejected.
	status, body = call("POST", "/v1/chat/completions", `{"model":"glm-5.3","messages":[]}`, "conv-abc")
	if status != 403 || !strings.Contains(body, "不在当前可用规则") {
		t.Fatalf("disallowed model not rejected: %d %s", status, body)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(sessions) < 5 {
		t.Fatalf("expected upstream calls, got %v", sessions)
	}
	if sessions[1] == "" || sessions[2] == "" || sessions[1] != sessions[2] {
		t.Fatalf("same conversation should keep one stable session: %v", sessions)
	}
	if sessions[3] == "" || sessions[3] == sessions[1] {
		t.Fatalf("different conversations should get different sessions: %v", sessions)
	}
	if sessions[4] != "conv-abc" {
		t.Fatalf("explicit session not forwarded: %v", sessions)
	}
}

func TestSessionResolutionHelpers(t *testing.T) {
	r := httptest.NewRequest("POST", "/v1/messages", nil)
	r.Header.Set("X-Claude-Code-Session-Id", "claude-session-1")
	if got, _ := sessionHeader(r); got != "claude-session-1" {
		t.Fatalf("claude header not recognized: %q", got)
	}
	r = httptest.NewRequest("POST", "/v1/messages", nil)
	r.Header.Set("x-opencode-session-id", "child")
	r.Header.Set("x-opencode-parent-session-id", "parent")
	if got, _ := sessionHeader(r); got != "parent" {
		t.Fatalf("parent affinity not preferred: %q", got)
	}
	r = httptest.NewRequest("POST", "/v1/messages", nil)
	r.Header.Set("x-some-vendor-session-id", "vendor-1")
	if got, _ := sessionHeader(r); got != "vendor-1" {
		t.Fatalf("vendor session header not recognized: %q", got)
	}

	meta := parseSessionMeta([]byte(`{"session_id":"body-sess","system":"x-anthropic-billing-header: v1\nstable system","messages":[{"role":"user","content":"hello"}],"tools":[{"type":"function","function":{"name":"b"}},{"type":"function","function":{"name":"a"}}]}`))
	if meta.Body != "body-sess" || meta.Tools != "a,b" || meta.User == "" || meta.System == "" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	meta2 := parseSessionMeta([]byte(`{"system":"stable system","messages":[{"role":"user","content":"hello"}],"tools":[{"type":"function","function":{"name":"b"}},{"type":"function","function":{"name":"a"}}]}`))
	if conversationAnchor(meta) != conversationAnchor(meta2) {
		t.Fatalf("billing line should not change fingerprint")
	}
	meta3 := parseSessionMeta([]byte(`{"system":"stable system","messages":[{"role":"user","content":"hello"}],"tools":[{"type":"function","function":{"name":"c"}}]}`))
	if conversationAnchor(meta) == conversationAnchor(meta3) {
		t.Fatalf("tool changes should change fingerprint")
	}
	meta4 := parseSessionMeta([]byte(`{"metadata":{"user_id":"{\"session_id\":\"meta-sess\"}"},"prompt_cache_key":"cache-key"}`))
	if meta4.Body != "meta-sess" || meta4.BodySource != "body:metadata.user_id.session_id" {
		t.Fatalf("metadata session should win over prompt_cache_key: %+v", meta4)
	}
	meta5 := parseSessionMeta([]byte(`{"prompt_cache_key":"cache-key"}`))
	if meta5.Body != "cache-key" || meta5.BodySource != "body:prompt_cache_key" {
		t.Fatalf("prompt_cache_key fallback failed: %+v", meta5)
	}
	meta6 := parseSessionMeta([]byte(`{"client_metadata":{"x-codex-turn-metadata":"{\"session_id\":\"codex-sess\"}"}}`))
	if meta6.Body != "codex-sess" {
		t.Fatalf("codex client metadata not parsed: %+v", meta6)
	}
}

func TestResponsesSessionChain(t *testing.T) {
	t.Setenv("GOSHARE_SECURE", "0")
	dir := t.TempDir()
	a := newApp(dir)
	defer a.db.Close()
	n := time.Now().UTC()
	m := meters{"rolling": {"ok", 0, n.Add(time.Hour)}, "weekly": {"ok", 0, n.Add(24 * time.Hour)}, "monthly": {"ok", 0, n.Add(48 * time.Hour)}}
	raw, _ := json.Marshal(m)
	enc := a.box.Seal(nil, nil, []byte("upstream-key"), []byte("1"))
	run(a.db, "INSERT INTO users VALUES(1,'u@test.invalid','U',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,secret,synced,meters) VALUES(1,'T',1,3,?,?,?)", enc, now(), string(raw))
	run(a.db, "INSERT INTO members VALUES(1,1,1)")
	key := "gs_chain_test_key"
	run(a.db, "INSERT INTO keys(team,uid,label,prefix,hash,at) VALUES(1,1,'k','gs_chain',?,?)", hash(key), now())
	var mu sync.Mutex
	sessions := []string{}
	count := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sessions = append(sessions, r.Header.Get("X-Opencode-Session"))
		count++
		id := count
		mu.Unlock()
		if r.URL.Path != "/openai/v1/responses" {
			t.Errorf("unexpected path %s", r.URL.Path)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(obj{"id": "resp_" + string(rune('0'+id)), "usage": obj{"prompt_tokens": 2, "completion_tokens": 3, "opencode": obj{"billing_source": "go", "allowance": 0.001}}})
	}))
	defer fake.Close()
	a.base = fake.URL
	srv := httptest.NewServer(a.handler(nil))
	defer srv.Close()
	call := func(body string) {
		r, _ := http.NewRequest("POST", srv.URL+"/v1/responses", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("responses failed: %d", resp.StatusCode)
		}
	}
	call(`{"model":"m","input":"first"}`)
	call(`{"model":"m","previous_response_id":"resp_1","input":"second"}`)
	call(`{"model":"m","previous_response_id":"resp_2","input":"third"}`)
	mu.Lock()
	if len(sessions) != 3 || sessions[0] == "" || sessions[0] != sessions[1] || sessions[1] != sessions[2] {
		t.Fatalf("responses chain did not keep one session: %v", sessions)
	}
	mu.Unlock()
	rows := query(a.db, "SELECT session_source FROM request_meta")
	counts := map[any]int{}
	for _, row := range rows {
		counts[row["session_source"]]++
	}
	if len(rows) != 3 || counts["derived"] != 1 || counts["chain"] != 2 {
		t.Fatalf("unexpected session sources: %v", rows)
	}
}
