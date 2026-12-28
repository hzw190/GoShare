package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func probeFixture(t *testing.T, extra http.HandlerFunc) *app {
	t.Helper()
	a := fixture(t)
	run(a.db, "UPDATE teams SET budget=0 WHERE id=1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/usage" {
			n := time.Now().UTC()
			json.NewEncoder(w).Encode(obj{"usage": meters{
				"monthly": {"ok", 10, n.AddDate(0, 0, 10)},
				"weekly":  {"ok", 4, n.Add(3 * 24 * time.Hour)},
				"rolling": {"ok", 0, n.Add(4 * time.Hour)},
			}})
			return
		}
		if extra != nil {
			extra(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	a.base = srv.URL
	return a
}

func TestBindProbesGoPlusFromBillingSource(t *testing.T) {
	a := probeFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"probe-model","type":"chat","cost":{"text":{"input":{"price":0.1},"output":{"price":0.2}}},"go":{"limited_regions":false}}]}`)
		case "/openai/v1/chat/completions":
			if r.Header.Get("Authorization") != "Bearer new-secret" {
				t.Error("probe used wrong key")
			}
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["model"] != "probe-model" || body["max_tokens"] != 1.0 || body["stream"] != false {
				t.Errorf("unexpected probe body %v", body)
			}
			fmt.Fprint(w, `{"usage":{"prompt_tokens":1,"completion_tokens":1,"cost":0,"opencode":{"billing_source":"go-plus","list_cost":0.001,"allowance":0.0001}}}`)
		default:
			t.Errorf("unexpected probe route %s", r.URL.Path)
		}
	})
	out := a.syncUpstream(1, input{Team: 1, Secret: "new-secret"}, "bind")
	if out["plan"] != "go-plus" {
		t.Fatalf("plan %v", out["plan"])
	}
	var plan string
	var budget int64
	check(a.db.QueryRow("SELECT plan,budget FROM teams WHERE id=1").Scan(&plan, &budget))
	if plan != "go-plus" || budget != 40*scale {
		t.Fatalf("plan=%q budget=%d", plan, budget)
	}
}

func TestBindProbesGoPlusFromRefusalAndKeepsBudget(t *testing.T) {
	a := probeFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"probe-model","type":"chat","cost":{"text":{"input":{"price":0.1},"output":{"price":0.2}}},"go":{"limited_regions":false}}]}`)
		case "/openai/v1/chat/completions":
			w.WriteHeader(429)
			fmt.Fprint(w, `{"error":{"type":"permission_error","message":"limit"},"metadata":{"workspace":"wrk_test","limitName":"weekly","product":"go-plus","resetsAt":"2026-12-28T00:00:00.000Z"}}`)
		default:
			t.Errorf("unexpected probe route %s", r.URL.Path)
		}
	})
	run(a.db, "UPDATE teams SET budget=? WHERE id=1", 5*scale)
	out := a.syncUpstream(1, input{Team: 1, Secret: "new-secret"}, "bind")
	if out["plan"] != "go-plus" {
		t.Fatalf("plan %v", out["plan"])
	}
	var plan string
	var budget int64
	check(a.db.QueryRow("SELECT plan,budget FROM teams WHERE id=1").Scan(&plan, &budget))
	if plan != "go-plus" || budget != 5*scale {
		t.Fatalf("plan=%q budget=%d", plan, budget)
	}
}

func TestReceiptAcceptsGoPlusSource(t *testing.T) {
	var r receipt
	r.parse([]byte(`{"usage":{"prompt_tokens":2,"completion_tokens":1,"cost":0,"opencode":{"billing_source":"go-plus","list_cost":0.001,"allowance":0.0002}}}`))
	if r.Source != "go-plus" || r.State != "ok" {
		t.Fatalf("source=%q state=%q", r.Source, r.State)
	}
}
