package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type person struct {
	t      *testing.T
	url    string
	client *http.Client
}

func (p person) call(op string, in obj, want int) obj {
	p.t.Helper()
	if in == nil {
		in = obj{}
	}
	b, _ := json.Marshal(in)
	req, _ := http.NewRequest("POST", p.url+"/api/"+op, bytes.NewReader(b))
	req.Header.Set("X-GoShare", "1")
	r, err := p.client.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer r.Body.Close()
	var out obj
	if err = json.NewDecoder(r.Body).Decode(&out); err != nil || r.StatusCode != want {
		p.t.Fatalf("%s got %v %d %v want %d", op, out, r.StatusCode, err, want)
	}
	return out
}
func (p person) user(name string) person {
	jar, _ := cookiejar.New(nil)
	p.client = &http.Client{Jar: jar, Timeout: 5 * time.Second}
	p.call("register", obj{"email": name + "@example.test", "password": "test-local-2026", "name": name}, 200)
	return p
}
func (p person) send(key, path, body string, want int) string {
	p.t.Helper()
	r, _ := http.NewRequest("POST", p.url+"/v1/"+path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+key)
	r.Header.Set("X-Opencode-Session", "conversation-1")
	resp, e := p.client.Do(r)
	if e != nil {
		p.t.Fatal(e)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		p.t.Fatalf("proxy returned %d expected %d %s", resp.StatusCode, want, b)
	}
	return string(b)
}
func TestWorkflow(t *testing.T) {
	t.Setenv("GOSHARE_SECURE", "0")
	dir := t.TempDir()
	a := newApp(dir)
	defer a.db.Close()
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-official-secret" || r.Header.Get("Cookie") != "" {
			t.Error("incorrect credential isolation")
		}
		if r.URL.Path == "/v1/usage" {
			n := time.Now().UTC()
			reset := time.Date(n.Year(), n.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			json.NewEncoder(w).Encode(obj{"usage": meters{"monthly": {"ok", 22, reset}, "weekly": {"ok", 11, n.Add(3 * 24 * time.Hour)}, "rolling": {"ok", 8, n.Add(4 * time.Hour)}}})
			return
		}
		if r.URL.Path == "/v1/models" {
			fmt.Fprint(w, `{"data":[{"id":"probe-model","type":"chat","cost":{"text":{"input":{"price":0.1},"output":{"price":0.2}}},"go":{"limited_regions":false}}]}`)
			return
		}
		if r.URL.Path == "/openai/v1/chat/completions" && strings.HasPrefix(r.Header.Get("x-opencode-session"), "goshare-bind-probe-") {
			fmt.Fprint(w, `{"usage":{"prompt_tokens":1,"completion_tokens":1,"cost":0,"opencode":{"billing_source":"go","list_cost":0.001,"allowance":0.0001}}}`)
			return
		}
		if r.Header.Get("x-opencode-session") != "conversation-1" {
			t.Error("missing session")
		}
		body, _ := io.ReadAll(r.Body)
		usage := `{"prompt_tokens":55,"completion_tokens":45,"cost":0,"opencode":{"billing_source":"go","list_cost":0.04,"allowance":0.021}}`
		switch r.URL.Path {
		case "/openai/v1/chat/completions":
			if !bytes.Contains(body, []byte("include_usage")) {
				t.Error("missing usage option")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\ndata: {\"usage\":"+usage+"}\n\ndata: [DONE]\n\n")
		case "/openai/v1/responses":
			fmt.Fprint(w, `{"usage":`+usage+"}")
		case "/anthropic/v1/messages":
			fmt.Fprint(w, `{"text":"no final usage"}`)
		default:
			t.Error("bad route")
		}
	}))
	defer fake.Close()
	a.base = fake.URL
	srv := httptest.NewServer(a.handler(nil))
	defer srv.Close()
	root := person{t: t, url: srv.URL}
	alice := root.user("alice")
	bob := root.user("bob")
	carol := root.user("carol")
	dave := root.user("dave")
	tid := alice.call("create", obj{"name": "demo"}, 200)["team"]
	team := obj{"team": tid}
	alice.call("state", team, 200)
	bob.call("state", team, 200) // no memberships means no current team
	carol.call("create", obj{"name": "another"}, 200)
	carol.call("state", team, 403)
	carol.call("usage", obj{"team": tid, "range": 7}, 403)
	carol.call("key", obj{"team": tid, "name": "x"}, 403)
	old := alice.call("invite", team, 200)
	code := alice.call("invite", team, 200)
	bob.call("preview", old, 404)
	bob.call("preview", code, 200)
	bob.call("apply", code, 200)
	bob.call("apply", code, 409)
	carol.call("apply", code, 200)
	apps := alice.call("state", team, 200)["applications"].([]any)
	var bobID, carolID int64
	for _, x := range apps {
		app := x.(obj)
		if app["name"] == "bob" {
			bobID = int64(app["id"].(float64))
		} else if app["name"] == "carol" {
			carolID = int64(app["id"].(float64))
		}
	}
	if bobID == 0 || carolID == 0 {
		t.Fatalf("missing applications: %v", apps)
	}
	bob.call("approve", obj{"team": tid, "id": bobID}, 403)
	alice.call("approve", obj{"team": tid, "id": bobID}, 200)
	alice.call("approve", obj{"team": tid, "id": carolID}, 200)
	bob.call("bind", team, 403)
	alice.call("bind", obj{"team": tid, "secret": "fake-official-secret"}, 200)
	bound := alice.call("state", team, 200)["team"].(obj)
	if bound["plan"] != "go" || bound["budget"] != float64(10*scale) {
		t.Fatalf("plan detection or budget prefill failed: %v", bound)
	}
	alice.call("sync", team, 200)
	state := bob.call("state", team, 200)
	if len(state["members"].([]any)) != 3 || state["applications"] != nil || strings.Contains(fmt.Sprint(state), "fake-official-secret") {
		t.Fatal("membership isolation failed")
	}
	weights := obj{}
	for _, x := range state["members"].([]any) {
		weights[fmt.Sprint(int64(x.(obj)["id"].(float64)))] = 1
	}
	alice.call("policy", obj{"team": tid, "mode": "custom", "weights": weights, "budget": 30000000}, 200)
	k := bob.call("key", obj{"team": tid, "name": "dev"}, 200)["secret"].(string)
	bobKeys := bob.call("state", team, 200)["keys"].([]any)
	keyID := int64(bobKeys[0].(obj)["id"].(float64))
	body := `{"stream":true,"model":"test","input":"user-private-prompt"}`
	if !strings.Contains(bob.send(k, "chat/completions", body, 200), "[DONE]") {
		t.Fatal("stream truncated")
	}
	bob.send(k, "responses", body, 429)
	alice.call("policy", obj{"team": tid, "mode": "free"}, 200)
	bob.send(k, "responses", body, 200)
	bob.send(k, "messages", body, 200)
	state = alice.call("state", team, 200)
	if state["summary"].(map[string]any)["used"] != 7000000.0 || state["summary"].(map[string]any)["uncertain"] != 1.0 {
		t.Fatal(state)
	}
	usage := bob.call("usage", obj{"team": tid, "range": 7, "offset": 28800}, 200)
	if usage["summary"].(map[string]any)["calls"] != 3.0 || len(usage["requests"].([]any)) != 3 || usage["owner"] != false {
		t.Fatal(usage)
	}
	if strings.Contains(fmt.Sprint(state), k) || len(state["keys"].([]any)) > 0 {
		t.Fatal("key isolation failed")
	}
	dave.call("logs", obj{"team": tid, "action": "requests"}, 403)
	rows := alice.call("logs", obj{"team": tid, "action": "requests", "protocol": "/v1/chat/completions"}, 200)["rows"].([]any)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	logRow := rows[0].(obj)
	if logRow["input"] != 55.0 || logRow["output"] != 45.0 || logRow["stream"] != 1.0 || logRow["ttft"] == nil {
		t.Fatal(logRow)
	}
	if len(alice.call("logs", obj{"team": tid, "action": "audit", "name": "订阅"}, 200)["rows"].([]any)) == 0 {
		t.Fatal("audit search failed")
	}
	buckets := bob.call("logs", obj{"team": tid, "action": "errors", "from": now() - 86400, "offset": 28800}, 200)["buckets"].([]any)
	if len(buckets) == 0 {
		t.Fatal("missing daily totals")
	}
	bob.call("disableKey", obj{"team": tid, "id": keyID}, 200)
	if bob.call("state", team, 200)["keys"].([]any)[0].(obj)["disabled"] != 1.0 {
		t.Fatal("key was not disabled")
	}
	bob.send(k, "responses", body, 401)
	bob.call("enableKey", obj{"team": tid, "id": keyID}, 200)
	if bob.call("state", team, 200)["keys"].([]any)[0].(obj)["disabled"] != 0.0 {
		t.Fatal("key was not restored")
	}
	bob.send(k, "responses", body, 200)
	bob.call("revoke", obj{"team": tid, "id": keyID}, 200)
	bob.send(k, "responses", body, 401)
	k = bob.call("key", obj{"team": tid, "name": "dev2"}, 200)["secret"].(string)
	alice.call("remove", obj{"team": tid, "id": bobID}, 200)
	if count(a.db, "SELECT count(*) FROM keys WHERE team=? AND uid=?", int64(tid.(float64)), bobID) != 0 {
		t.Fatal("removed member keys were not deleted")
	}
	bob.send(k, "responses", body, 401)
	bob.call("logout", nil, 200)
	bob.call("key", team, 401)
	bob.call("login", obj{"email": "bob@example.test", "password": "test-local-2026"}, 200)
	srv.Close()
	a.db.Close()
	for _, file := range []string{"goshare.db", "goshare.db-wal"} {
		raw, _ := os.ReadFile(filepath.Join(dir, file))
		for _, x := range []string{"fake-official-secret", "user-private-prompt", k, "test-local-2026"} {
			if bytes.Contains(raw, []byte(x)) {
				t.Fatal("sensitive data stored")
			}
		}
	}
	b := newApp(dir)
	defer b.db.Close()
	if count(b.db, "SELECT count(*) FROM requests") != 4 {
		t.Fatal("persistence")
	}
	var cipher []byte
	teamID := int64(tid.(float64))
	check(b.db.QueryRow("SELECT secret FROM teams WHERE id=?", teamID).Scan(&cipher))
	if b.decrypt(teamID, cipher) != "fake-official-secret" {
		t.Fatal("key continuity")
	}
}
func TestStreamingUsage(t *testing.T) {
	for _, chunk := range []string{`{"type":"message_delta","usage":{"opencode":{"allowance":0.123}}}`, `{"type":"response.completed","response":{"usage":{"opencode":{"allowance":0.123}}}}`} {
		data := "data: " + chunk + "\r\n\r\ndata: " + chunk + "\n\n"
		v := receipt{}
		r := httptest.NewRecorder()
		if err := v.forward(r, strings.NewReader(data), true); err != nil || v.Allowance != 20500000 || r.Body.String() != data {
			t.Fatal(v)
		}
	}
}
func TestCycle(t *testing.T) {
	if priorMonth(time.Date(2024, 3, 31, 12, 0, 0, 0, time.UTC)).Day() != 29 {
		t.Fatal("month end")
	}
}
