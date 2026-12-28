package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fixture(t testing.TB) *app {
	a := newApp(t.TempDir())
	t.Cleanup(func() { a.db.Close() })
	run(a.db, "INSERT INTO users VALUES(1,'one@test.invalid','Owner',x'00'),(2,'two@test.invalid','Mate',x'00')")
	run(a.db, "INSERT INTO teams(id,name,owner,seats,budget) VALUES(1,'Team',1,3,?)", 10*scale)
	run(a.db, "INSERT INTO members VALUES(1,1,1),(1,2,1)")
	return a
}

func TestQuotaWindows(t *testing.T) {
	a := fixture(t)
	n := time.Now().UTC()
	m := meters{"monthly": {"ok", 10, n.AddDate(0, 0, 2)}, "weekly": {"ok", 5, n.Add(24 * time.Hour)}, "rolling": {"ok", 12, n.Add(time.Hour)}}
	validate := func(tx *sql.Tx, u int64) (reason string) {
		defer func() {
			if e := recover(); e != nil {
				p := e.(apiError)
				if p.status != 429 {
					t.Fatal(p)
				}
				reason = p.msg
			}
		}()
		validateBudget(tx, 1, u, m)
		return ""
	}
	for _, tc := range []struct {
		name string
		cost int64
		age  time.Duration
	}{{"5 小时", scale, 0}, {"每周", 3 * scale, 10 * time.Hour}, {"月度", 5 * scale, 9 * 24 * time.Hour}} {
		t.Run(tc.name, func(t *testing.T) {
			tx, e := a.db.Begin()
			check(e)
			defer tx.Rollback()
			run(tx, "INSERT INTO requests(team,uid,at,model,allowance,state) VALUES(1,2,?,'test',?,'ok')", n.Add(-tc.age).Unix(), tc.cost)
			if s := validate(tx, 2); !strings.Contains(s, tc.name) {
				t.Fatal(s)
			}
			if s := validate(tx, 1); s != "" {
				t.Fatal("budget leaked between members")
			}
		})
	}
	tx, e := a.db.Begin()
	check(e)
	defer tx.Rollback()
	m["monthly"] = meter{"rate-limited", 100, n.AddDate(0, 0, 2)}
	if s := validate(tx, 1); !strings.Contains(s, "Go") {
		t.Fatal("official limit ignored")
	}
}
func TestOriginAndSession(t *testing.T) {
	a := fixture(t)
	h := a.handler(nil)
	for _, c := range []struct {
		method, path string
		want         int
	}{{"POST", "/api/state", 403}, {"POST", "/v1/anything", 404}, {"GET", "/v1/models", 401}, {"POST", "/api/key", 401}} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader("{}"))
		r.Header.Set("X-GoShare", "1")
		if c.path == "/api/state" {
			r.Header.Set("Origin", "https://unrelated.test")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Fatalf("%s got %d want %d", c.path, w.Code, c.want)
		}
	}
}
func TestReservation(t *testing.T) {
	a := fixture(t)
	enc := []byte("test")
	run(a.db, "UPDATE teams SET secret=? WHERE id=1", enc)
	run(a.db, "INSERT INTO keys(team,uid,label,prefix,hash,at) VALUES(1,1,'k','gs_','hash',?)", now())
	first := a.reserve(1, 1, "hash", enc, "example")
	second := a.reserve(1, 1, "hash", enc, "example")
	if first == second {
		t.Fatal("concurrent reservations should create separate requests")
	}
	if count(a.db, "SELECT count(*) FROM requests WHERE team=1 AND uid=1 AND state='running'") != 2 {
		t.Fatal("concurrent reservations were not persisted")
	}
}
func BenchmarkConsole(b *testing.B) {
	a := fixture(b)
	run(a.db, `WITH RECURSIVE seq(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM seq WHERE i<10000)
 INSERT INTO requests(team,uid,at,model,allowance,tokens,state) SELECT 1,1+i%2,?, 'test',8000000,2500,'ok' FROM seq`, now())
	b.ResetTimer()
	for b.Loop() {
		var out bytes.Buffer
		check(json.NewEncoder(&out).Encode(a.state(1, 1)))
	}
}
