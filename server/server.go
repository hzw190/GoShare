package server

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type obj = map[string]any
type apiError struct {
	status int
	msg    string
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, status int, msg string) {
	if !ok {
		panic(apiError{status, msg})
	}
}
func now() int64               { return time.Now().Unix() }
func token() string            { return base64.RawURLEncoding.EncodeToString(randomBytes(32)) }
func shortID() string          { return hex.EncodeToString(randomBytes(12)) }
func randomBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func hash(v string) string     { b := sha256.Sum256([]byte(v)); return hex.EncodeToString(b[:]) }
func valid(v string, n int) bool {
	return len(strings.TrimSpace(v)) > 0 && utf8.RuneCountInString(v) <= n && !strings.ContainsAny(v, "\n\r\t")
}

type store interface {
	Exec(string, ...any) (sql.Result, error)
	QueryRow(string, ...any) *sql.Row
	Query(string, ...any) (*sql.Rows, error)
}

func run(q store, stmt string, args ...any) sql.Result {
	r, e := q.Exec(stmt, args...)
	check(e)
	return r
}
func newID() int64 {
	const span = int64(900000000000)
	n, err := rand.Int(rand.Reader, big.NewInt(span))
	check(err)
	return idMin + n.Int64()
}
func count(q store, stmt string, args ...any) int64 {
	var n int64
	check(q.QueryRow(stmt, args...).Scan(&n))
	return n
}
func query(q store, stmt string, args ...any) []obj {
	rows, err := q.Query(stmt, args...)
	check(err)
	defer rows.Close()
	cols, err := rows.Columns()
	check(err)
	out := []obj{}
	for rows.Next() {
		v := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range ptr {
			ptr[i] = &v[i]
		}
		check(rows.Scan(ptr...))
		m := obj{}
		for i, name := range cols {
			m[name] = v[i]
		}
		out = append(out, m)
	}
	check(rows.Err())
	return out
}
func audit(q store, tid, uid int64, msg string) {
	logChange(q, tid, uid, msg, "", "", "", "")
}

type throttle struct {
	until int64
	n     int
}
type respSession struct {
	session string
	at      int64
}

type app struct {
	db           *sql.DB
	box          cipher.AEAD
	client       *http.Client
	base         string
	mu           sync.Mutex
	limits       map[string]throttle
	sessMu       sync.Mutex
	respSessions map[string]respSession
	secure       bool
}

func newApp(dir string) *app {
	check(os.MkdirAll(dir, 0700))
	keyfile := filepath.Join(dir, "master.key")
	key, e := os.ReadFile(keyfile)
	if errors.Is(e, os.ErrNotExist) {
		if _, err := os.Stat(filepath.Join(dir, "goshare.db")); err == nil {
			panic("数据库已存在，请还原 master.key")
		}
		key = randomBytes(32)
		f, err := os.OpenFile(keyfile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		check(err)
		_, err = f.Write(key)
		check(err)
		check(f.Close())
	} else {
		check(e)
	}
	block, e := aes.NewCipher(key)
	check(e)
	box, e := cipher.NewGCMWithRandomNonce(block)
	check(e)
	db, e := sql.Open("sqlite", filepath.Join(dir, "goshare.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	check(e)
	db.SetMaxOpenConns(1)
	migrate(db, box)
	pruneLogs(db)
	return &app{db: db, box: box, client: &http.Client{Timeout: 15 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, base: "https://opencode.ai/inference/go", limits: map[string]throttle{}, respSessions: map[string]respSession{}, secure: os.Getenv("GOSHARE_SECURE") == "1"}
}
func (a *app) allow(k string, max int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.limits) > 2048 {
		for key, b := range a.limits {
			if b.until < now() {
				delete(a.limits, key)
			}
		}
	}
	b := a.limits[k]
	if b.until <= now() {
		b = throttle{now() + 60, 0}
	}
	b.n++
	a.limits[k] = b
	require(b.n <= max, 429, "操作频繁，请稍后重试")
}
func respond(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func (a *app) handler(ui fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", a.api)
	mux.HandleFunc("/v1/", a.proxy)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { check(a.db.Ping()); respond(w, 200, obj{"ok": true}) })
	if ui != nil {
		mux.Handle("/", http.FileServerFS(ui))
	}
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		defer func() {
			if v := recover(); v != nil {
				p, ok := v.(apiError)
				if !ok {
					log.Printf("server error %T: %v", v, v)
					p = apiError{500, "服务暂时不可用"}
				}
				if strings.HasPrefix(r.URL.Path, "/v1/") {
					respond(w, p.status, obj{"error": obj{"message": p.msg, "type": "gateway_error"}})
				} else {
					respond(w, p.status, obj{"error": p.msg})
				}
			}
		}()
		protected.ServeHTTP(w, r)
	})
}
func (a *app) cookie(w http.ResponseWriter, s string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "gs", Value: s, Path: "/", MaxAge: age, Secure: a.secure, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

type input struct {
	Email, Password, Name, Invite, Action, Mode, Secret string
	Current, Next                                       string
	Team, ID, Budget                                    int64
	Weights                                             map[int64]int64
	From, Before, Person, Offset, Code, Range           int64
	Outcome, Protocol, Model, Window                    string
	Models                                              []string
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
			return real
		}
		if fwd := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); fwd != "" {
			return fwd
		}
	}
	return host
}

func (a *app) api(w http.ResponseWriter, r *http.Request) {
	op := strings.TrimPrefix(r.URL.Path, "/api/")
	ip := clientIP(r)
	var in input
	require(r.Method == "POST", 405, "仅支持 POST")
	require(r.Header.Get("X-GoShare") == "1", 403, "缺少客户端请求头")
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	require(dec.Decode(&in) == nil, 400, "请求格式无效")
	in.Name = strings.TrimSpace(in.Name)
	session, _ := r.Cookie("gs")
	sid := ""
	if session != nil {
		sid = hash(session.Value)
	}
	var uid int64
	e := a.db.QueryRow("SELECT uid FROM sessions WHERE hash=? AND expires>?", sid, now()).Scan(&uid)
	if e != nil && e != sql.ErrNoRows {
		check(e)
	}
	var out any = obj{"ok": true}
	switch op {
	case "register", "login":
		a.allow("login"+ip, 25)
		in.Email = strings.ToLower(strings.TrimSpace(in.Email))
		addr, err := mail.ParseAddress(in.Email)
		require(err == nil && addr.Address == in.Email && len(in.Email) <= 254, 400, "请填写正确的邮箱")
		require(len(in.Password) >= 10 && len(in.Password) <= 72, 400, "密码需为 10 至 72 字节")
		if op == "register" {
			require(valid(in.Name, 24), 400, "请填写昵称（最多 24 个字符）")
			pw, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
			check(err)
			uid = newID()
			res := run(a.db, "INSERT OR IGNORE INTO users(id,email,name,password) VALUES(?,?,?,?)", uid, in.Email, in.Name, pw)
			n, err := res.RowsAffected()
			check(err)
			require(n == 1, 409, "邮箱已注册，请直接登录")
		} else {
			var pw []byte
			err := a.db.QueryRow("SELECT id,password FROM users WHERE email=?", in.Email).Scan(&uid, &pw)
			require(err == nil && bcrypt.CompareHashAndPassword(pw, []byte(in.Password)) == nil, 401, "邮箱或密码错误")
		}
		s := token()
		const age = 7 * 86400
		run(a.db, "DELETE FROM sessions WHERE expires<=? OR hash=?", now(), sid)
		run(a.db, "INSERT INTO sessions VALUES(?,?,?)", hash(s), uid, now()+age)
		a.cookie(w, s, age)
	case "logout":
		run(a.db, "DELETE FROM sessions WHERE hash=?", sid)
		a.cookie(w, "", -1)
	case "logs":
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("logs", uid), 180)
		out = a.logs(uid, in)
	case "usage":
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("usage", uid), 120)
		out = a.usage(uid, in)
	case "meterDetail":
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("meterDetail", uid), 180)
		out = a.meterDetail(uid, in)
	case "models":
		a.allow(fmt.Sprint("models", uid, ip), 60)
		out = a.models(uid, in)
	case "keySecret":
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("op", uid), 60)
		var team int64
		var enc []byte
		err := a.db.QueryRow("SELECT team,secret FROM keys WHERE id=? AND uid=?", in.ID, uid).Scan(&team, &enc)
		require(err == nil, 404, "密钥不存在")
		if len(enc) == 0 {
			k := "gs_" + token()
			enc = a.box.Seal(nil, nil, []byte(k), []byte("key:"+fmt.Sprint(team)))
			run(a.db, "UPDATE keys SET prefix=?,hash=?,secret=? WHERE id=? AND uid=?", k[:16], hash(k), enc, in.ID, uid)
			audit(a.db, team, uid, "重新生成了旧版个人密钥")
			out = obj{"secret": k, "rotated": true}
		} else {
			raw, err := a.box.Open(nil, nil, enc, []byte("key:"+fmt.Sprint(team)))
			check(err)
			out = obj{"secret": string(raw)}
		}
	case "password":
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("password", uid), 20)
		out = a.changePassword(uid, sid, in)
	case "notice":
		require(uid > 0, 401, "请先登录")
		r := run(a.db, "UPDATE notices SET seen=1 WHERE id=? AND uid=?", in.ID, uid)
		n, err := r.RowsAffected()
		check(err)
		require(n == 1, 404, "通知不存在")
		out = obj{"ok": true}
	case "state":
		if uid == 0 {
			out = obj{"user": nil}
		} else {
			a.allow(fmt.Sprint("state", uid), 90)
			out = a.localState(uid, in.Team, in.Offset)
		}
	default:
		require(uid > 0, 401, "请先登录")
		a.allow(fmt.Sprint("op", uid), 60)
		if op == "bind" || op == "sync" {
			out = a.syncUpstream(uid, in, op)
		} else {
			out = a.mutate(uid, in, op)
		}
	}
	respond(w, 200, out)
}

func (a *app) changePassword(u int64, sid string, in input) obj {
	require(len(in.Current) > 0 && len(in.Current) <= 72, 400, "请输入当前密码")
	require(len(in.Next) >= 10 && len(in.Next) <= 72, 400, "新密码需为 10 至 72 字节")
	var pw []byte
	check(a.db.QueryRow("SELECT password FROM users WHERE id=?", u).Scan(&pw))
	require(bcrypt.CompareHashAndPassword(pw, []byte(in.Current)) == nil, 401, "当前密码错误")
	next, err := bcrypt.GenerateFromPassword([]byte(in.Next), bcrypt.DefaultCost)
	check(err)
	run(a.db, "UPDATE users SET password=? WHERE id=?", next, u)
	run(a.db, "DELETE FROM sessions WHERE uid=? AND hash<>?", u, sid)
	return obj{"ok": true}
}

// Run serves the console and API using the configured address and data directory.
func Run(ui fs.FS) {
	dir := os.Getenv("GOSHARE_DATA")
	if dir == "" {
		exe, e := os.Executable()
		check(e)
		dir = filepath.Join(filepath.Dir(exe), "data")
	}
	addr := os.Getenv("GOSHARE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	listener, err := net.Listen("tcp", addr)
	check(err)
	a := newApp(dir)
	defer a.db.Close()
	go a.detectMissingPlans()
	go func() {
		for range time.Tick(time.Hour) {
			pruneLogs(a.db)
		}
	}()
	s := &http.Server{Addr: addr, Handler: a.handler(ui), ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 90 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 32768}
	log.Printf("GoShare http://%s  data=%s", listener.Addr(), dir)
	log.Fatal(s.Serve(listener))
}
