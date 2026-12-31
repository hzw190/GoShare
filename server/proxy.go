package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

var paths = map[string]string{
	"/v1/chat/completions": "/openai/v1/chat/completions",
	"/v1/responses":        "/openai/v1/responses",
	"/v1/messages":         "/anthropic/v1/messages",
	"/v1/models":           "/v1/models",
}

type receipt struct {
	started                                     time.Time
	externalCache                               bool
	TTFT, Input, Output, Reasoning, Read, Write *int64
	Stop                                        string
	Tokens, Allowance, Price, Charge            int64
	Source, State                               string
	ResponseID                                  string
}
type tokenDetails struct {
	Reasoning *int64 `json:"reasoning_tokens"`
	Cached    *int64 `json:"cached_tokens"`
}
type usage struct {
	PromptDetails     tokenDetails `json:"prompt_tokens_details"`
	CompletionDetails tokenDetails `json:"completion_tokens_details"`
	InputDetails      tokenDetails `json:"input_tokens_details"`
	OutputDetails     tokenDetails `json:"output_tokens_details"`
	CacheRead         *int64       `json:"cache_read_input_tokens"`
	CacheWrite        *int64       `json:"cache_creation_input_tokens"`
	Prompt            int64        `json:"prompt_tokens"`
	Completion        int64        `json:"completion_tokens"`
	Input             int64        `json:"input_tokens"`
	Output            int64        `json:"output_tokens"`
	Cost              float64
	OpenCode          struct {
		Source    string  `json:"billing_source"`
		List      float64 `json:"list_cost"`
		Allowance *float64
		Tokens    struct {
			Input, Output int64
			Read          int64 `json:"cache_read"`
			W5            int64 `json:"cache_write_5m"`
			W1            int64 `json:"cache_write_1h"`
		}
	}
}

func number(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
func nano(d float64) int64 { return int64(math.Round(max(d, 0) * scale)) }

// OpenCode reports opencode.allowance on a scale where the Go plan's full
// monthly allowance is 60 allowance dollars for its $10 subscription. Divide by
// 6 so GoShare stores consumption in subscription-price dollars used by local
// budgets and member percentages (the official console value is ×6 of this).
const allowanceDivisor = 6.0

func (v *receipt) parse(b []byte) {
	var event struct {
		ID      string
		Type    string
		Delta   json.RawMessage
		Stop    string `json:"stop_reason"`
		Choices []struct {
			Finish string `json:"finish_reason"`
			Delta  struct {
				Content, Reasoning string
				Thinking           string            `json:"reasoning_content"`
				Tools              []json.RawMessage `json:"tool_calls"`
			}
		}
		Usage    *usage
		Response struct {
			ID    string
			Usage *usage
		}
		Message struct{ Usage *usage }
	}
	if json.Unmarshal(b, &event) != nil {
		return
	}
	if event.Response.ID != "" {
		v.ResponseID = event.Response.ID
	} else if event.ID != "" {
		v.ResponseID = event.ID
	}
	hasToken := false
	stop := event.Stop
	for _, c := range event.Choices {
		if c.Finish != "" {
			stop = c.Finish
		}
		d := c.Delta
		hasToken = hasToken || d.Content != "" || d.Reasoning != "" || d.Thinking != "" || len(d.Tools) > 0
	}
	switch event.Type {
	case "response.output_text.delta", "response.function_call_arguments.delta", "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
		hasToken = len(event.Delta) > 2
	case "content_block_delta", "message_delta":
		var delta struct {
			Text, Thinking string
			Args           string `json:"partial_json"`
			Stop           string `json:"stop_reason"`
		}
		if json.Unmarshal(event.Delta, &delta) == nil {
			hasToken = delta.Text != "" || delta.Thinking != "" || delta.Args != ""
			if delta.Stop != "" {
				stop = delta.Stop
			}
		}
	case "response.completed":
		stop = "completed"
	}
	// Only persist predefined reasons, never arbitrary text from a response.
	switch stop {
	case "stop", "length", "tool_calls", "content_filter", "function_call", "stop_sequence", "max_tokens", "end_turn", "tool_use", "pause_turn", "refusal", "completed":
		v.Stop = stop
	}
	if hasToken && v.TTFT == nil && !v.started.IsZero() {
		ms := time.Since(v.started).Milliseconds()
		v.TTFT = &ms
	}
	for _, s := range []*usage{event.Message.Usage, event.Usage, event.Response.Usage} {
		if s == nil {
			continue
		}
		oc := s.OpenCode
		tok := oc.Tokens
		n := tok.Input + tok.Output + tok.Read + tok.W5 + tok.W1
		if n == 0 {
			input, output := max(s.Prompt, s.Input), max(s.Completion, s.Output)
			if input > 0 {
				v.Input = &input
			}
			if output > 0 {
				v.Output = &output
			}
			for _, r := range []*int64{s.CacheRead, s.InputDetails.Cached, s.PromptDetails.Cached} {
				if r != nil {
					v.Read = r
				}
			}
			if s.CacheWrite != nil {
				v.Write = s.CacheWrite
			}
			// OpenAI includes cached tokens in prompt_tokens. Anthropic reports them separately.
			n = number(v.Input) + number(v.Output)
			if s.CacheRead != nil || s.CacheWrite != nil {
				v.externalCache = true
			}
			if v.externalCache {
				n += number(v.Read) + number(v.Write)
			}
		} else {
			v.externalCache = true
			v.Input, v.Output, v.Read = &tok.Input, &tok.Output, &tok.Read
			write := tok.W5 + tok.W1
			v.Write = &write
		}
		for _, r := range []*int64{s.OutputDetails.Reasoning, s.CompletionDetails.Reasoning} {
			if r != nil {
				v.Reasoning = r
			}
		}
		v.Tokens = max(n, v.Tokens)
		v.Price = max(nano(oc.List), v.Price)
		v.Charge = max(nano(s.Cost), v.Charge)
		switch oc.Source {
		case "go", "go-plus", "go-teams", "balance", "free":
			v.Source = oc.Source
		}
		if oc.Allowance != nil {
			v.Allowance = max(v.Allowance, nano(*oc.Allowance/allowanceDivisor))
			v.State = "ok"
		} else if oc.Source == "free" || oc.Source == "balance" || planFromSource(oc.Source) != "" {
			v.State = "ok"
		}
	}
}

// Inspect complete SSE lines while forwarding bytes immediately. Oversized
// events pass through without unbounded buffering or writing prompts to disk.
func (v *receipt) forward(w http.ResponseWriter, r io.Reader, stream bool) error {
	const maxFrame = 4 << 20
	if !stream {
		var buf bytes.Buffer
		part := io.TeeReader(io.LimitReader(r, maxFrame+1), &buf)
		_, err := io.Copy(w, io.MultiReader(part, r))
		if err == nil && buf.Len() <= maxFrame {
			v.parse(buf.Bytes())
		}
		return err
	}
	reader := bufio.NewReaderSize(r, 32<<10)
	var line []byte
	skip := false
	for {
		b, err := reader.ReadSlice('\n')
		if len(b) > 0 {
			if !skip && len(line)+len(b) <= maxFrame {
				line = append(line, b...)
			} else {
				skip = true
			}
			if err != bufio.ErrBufferFull {
				if !skip && bytes.HasPrefix(line, []byte("data:")) && (v.TTFT == nil || bytes.Contains(line, []byte("usage")) || bytes.Contains(line, []byte("finish_reason")) || bytes.Contains(line, []byte("stop_reason"))) {
					v.parse(bytes.TrimSpace(line[5:]))
				}
				line = line[:0]
				skip = false
			}
			if _, e := w.Write(b); e != nil {
				return e
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil && err != bufio.ErrBufferFull {
			return err
		}
	}
}

var billingHeader = regexp.MustCompile(`(?i)^x-anthropic-billing-header:[^\n\r]*(?:\r?\n)?`)

type requestSessionMeta struct {
	System, User, Tools, Body, BodySource, Previous string
}

func stripBilling(v any) any {
	switch x := v.(type) {
	case string:
		return billingHeader.ReplaceAllString(x, "")
	case []any:
		for i := range x {
			x[i] = stripBilling(x[i])
		}
		return x
	case map[string]any:
		for k, val := range x {
			x[k] = stripBilling(val)
		}
		return x
	default:
		return v
	}
}

func normalizeContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return string(raw)
	}
	b, err := json.Marshal(stripBilling(v))
	if err != nil {
		return string(raw)
	}
	return string(b)
}

func parseSessionMeta(payload []byte) requestSessionMeta {
	var out requestSessionMeta
	if len(payload) == 0 {
		return out
	}
	var body struct {
		PromptCacheKey     string          `json:"prompt_cache_key"`
		SessionID          string          `json:"session_id"`
		ConversationID     string          `json:"conversation_id"`
		PreviousResponseID string          `json:"previous_response_id"`
		System             json.RawMessage `json:"system"`
		Messages           []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
		Input          json.RawMessage `json:"input"`
		Metadata       json.RawMessage `json:"metadata"`
		ClientMetadata json.RawMessage `json:"client_metadata"`
		Tools          []struct {
			Name     string `json:"name"`
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		} `json:"tools"`
	}
	if json.Unmarshal(payload, &body) != nil {
		return out
	}
	out.Previous = strings.TrimSpace(body.PreviousResponseID)
	for _, item := range []struct{ field, value string }{
		{"body:session_id", body.SessionID},
		{"body:conversation_id", body.ConversationID},
	} {
		if v := strings.TrimSpace(item.value); v != "" {
			out.Body, out.BodySource = v, item.field
			break
		}
	}
	if out.Body == "" && len(body.Metadata) > 0 {
		var m struct {
			SessionID  string          `json:"session_id"`
			SessionID2 string          `json:"sessionId"`
			UserID     json.RawMessage `json:"user_id"`
		}
		if json.Unmarshal(body.Metadata, &m) == nil {
			for _, item := range []struct{ field, value string }{
				{"body:metadata.session_id", m.SessionID},
				{"body:metadata.sessionId", m.SessionID2},
			} {
				if v := strings.TrimSpace(item.value); v != "" {
					out.Body, out.BodySource = v, item.field
					break
				}
			}
			if out.Body == "" && len(m.UserID) > 0 {
				var uid string
				if json.Unmarshal(m.UserID, &uid) == nil {
					var u struct {
						SessionID  string `json:"session_id"`
						SessionID2 string `json:"sessionId"`
					}
					if json.Unmarshal([]byte(uid), &u) == nil {
						for _, item := range []struct{ field, value string }{
							{"body:metadata.user_id.session_id", u.SessionID},
							{"body:metadata.user_id.sessionId", u.SessionID2},
						} {
							if v := strings.TrimSpace(item.value); v != "" {
								out.Body, out.BodySource = v, item.field
								break
							}
						}
					}
				}
			}
		}
	}
	if out.Body == "" && len(body.ClientMetadata) > 0 {
		var cm struct {
			Turn string `json:"x-codex-turn-metadata"`
		}
		if json.Unmarshal(body.ClientMetadata, &cm) == nil && cm.Turn != "" {
			var tm struct {
				SessionID string `json:"session_id"`
			}
			if json.Unmarshal([]byte(cm.Turn), &tm) == nil {
				if v := strings.TrimSpace(tm.SessionID); v != "" {
					out.Body, out.BodySource = v, "body:client_metadata.x-codex-turn-metadata"
				}
			}
		}
	}
	if out.Body == "" {
		if v := strings.TrimSpace(body.PromptCacheKey); v != "" {
			out.Body, out.BodySource = v, "body:prompt_cache_key"
		}
	}
	if len(body.System) > 0 {
		out.System = normalizeContent(body.System)
	}
	for _, m := range body.Messages {
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role == "system" || role == "developer" {
			if out.System == "" {
				out.System = normalizeContent(m.Content)
			}
			continue
		}
		if out.User == "" && role == "user" {
			out.User = normalizeContent(m.Content)
		}
	}
	if len(body.Input) > 0 && out.User == "" {
		var text string
		if json.Unmarshal(body.Input, &text) == nil {
			if strings.TrimSpace(text) != "" {
				out.User = normalizeContent(body.Input)
			}
		} else {
			var items []struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			}
			if json.Unmarshal(body.Input, &items) == nil {
				for _, it := range items {
					role := strings.ToLower(strings.TrimSpace(it.Role))
					if out.User == "" && role == "user" {
						out.User = normalizeContent(it.Content)
					}
					if out.System == "" && (role == "system" || role == "developer") {
						out.System = normalizeContent(it.Content)
					}
				}
				if out.User == "" && len(items) > 0 {
					out.User = normalizeContent(items[0].Content)
				}
			} else {
				out.User = normalizeContent(body.Input)
			}
		}
	}
	if len(body.Tools) > 0 {
		names := make([]string, 0, len(body.Tools))
		for _, t := range body.Tools {
			n := strings.TrimSpace(t.Name)
			if n == "" {
				n = strings.TrimSpace(t.Function.Name)
			}
			if n != "" {
				names = append(names, n)
			}
		}
		sort.Strings(names)
		out.Tools = strings.Join(names, ",")
	}
	return out
}

func conversationAnchor(meta requestSessionMeta) string {
	parts := []string{}
	if meta.System != "" {
		parts = append(parts, "sys:"+hash(meta.System))
	}
	if meta.User != "" {
		parts = append(parts, "user0:"+hash(meta.User))
	}
	if meta.Tools != "" {
		parts = append(parts, "tools:"+hash(meta.Tools))
	}
	return strings.Join(parts, "|")
}

func sessionHeader(r *http.Request) (string, string) {
	for _, h := range []string{
		"x-opencode-session", "x-session-affinity", "x-claude-code-session-id",
		"x-codex-session-id", "x-litellm-session-id", "x-bf-session-id",
		"x-omniroute-session-id", "x-session-id", "session-id", "session_id",
		"thread-id", "conversation_id", "x-conversation-id", "x-thread-id",
	} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" && valid(v, 256) {
			return v, "header:" + h
		}
	}
	if v := strings.TrimSpace(r.Header.Get("x-opencode-session-id")); v != "" && valid(v, 256) {
		for _, p := range []string{"x-opencode-parent-session-id", "x-parent-session-id"} {
			if parent := strings.TrimSpace(r.Header.Get(p)); parent != "" && valid(parent, 256) {
				return parent, "header:" + p
			}
		}
		return v, "header:x-opencode-session-id"
	}
	var generic []string
	for k := range r.Header {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-") && strings.HasSuffix(lk, "-session-id") {
			generic = append(generic, k)
		}
	}
	sort.Strings(generic)
	for _, k := range generic {
		if v := strings.TrimSpace(r.Header.Get(k)); v != "" && valid(v, 256) {
			return v, "header:" + strings.ToLower(k)
		}
	}
	return "", ""
}
func (a *app) rememberResponse(id, session string) {
	if id == "" || session == "" {
		return
	}
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	if len(a.respSessions) > 4096 {
		for k, v := range a.respSessions {
			if now()-v.at > 24*3600 {
				delete(a.respSessions, k)
			}
		}
	}
	a.respSessions[id] = respSession{session, now()}
}

func (a *app) responseSession(id string) string {
	if id == "" {
		return ""
	}
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	v, ok := a.respSessions[id]
	if !ok || now()-v.at > 24*3600 {
		delete(a.respSessions, id)
		return ""
	}
	v.at = now()
	a.respSessions[id] = v
	return v.session
}

func (a *app) proxy(w http.ResponseWriter, r *http.Request) {
	path, ok := paths[r.URL.Path]
	models := path == "/v1/models"
	require(ok && ((models && r.Method == "GET") || (!models && r.Method == "POST")), 404, "不支持的 Go 端点")
	key, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if key == "" {
		key = r.Header.Get("x-api-key")
	}
	require(strings.HasPrefix(key, "gs_"), 401, "需要个人密钥")
	var t, u, synced, disabled int64
	var enc []byte
	var raw string
	digest := hash(key)
	e := a.db.QueryRow("SELECT k.team,k.uid,t.secret,t.meters,t.synced,k.disabled FROM keys k JOIN teams t ON t.id=k.team JOIN members m ON m.team=k.team AND m.uid=k.uid WHERE k.hash=?", digest).Scan(&t, &u, &enc, &raw, &synced, &disabled)
	require(e == nil, 401, "密钥无效或已删除")
	require(disabled == 0, 401, "密钥已禁用")
	a.allow(fmt.Sprintf("key%d/%d", t, u), 120)
	secret := a.decrypt(t, enc)
	var payload []byte
	var model string
	var id int64
	if !models {
		require(r.Header.Get("Content-Encoding") == "" || r.Header.Get("Content-Encoding") == "identity", 415, "请设置 encoding 为 none 并使用 JSON 请求")
		payload, e = io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
		require(e == nil, 413, "请求体读取失败或超过 16 MiB")
		var body struct {
			Model  string
			Stream bool
		}
		require(json.Unmarshal(payload, &body) == nil && valid(body.Model, 180), 400, "缺少有效的 model")
		model = body.Model
		if body.Stream && path == "/openai/v1/chat/completions" {
			var fields map[string]json.RawMessage
			check(json.Unmarshal(payload, &fields))
			opts := map[string]any{}
			_ = json.Unmarshal(fields["stream_options"], &opts)
			if opts == nil {
				opts = map[string]any{}
			}
			opts["include_usage"] = true
			fields["stream_options"], e = json.Marshal(opts)
			check(e)
			payload, e = json.Marshal(fields)
			check(e)
		}
		var m meters
		check(json.Unmarshal([]byte(raw), &m))
		stale := now()-synced >= 120 || len(m) < 3
		for _, x := range m {
			if x.Reset.Unix() <= now() {
				stale = true
			}
		}
		if stale {
			a.refresh(t, u, enc, secret, false)
		}
		id = a.reserve(t, u, digest, enc, model)
	}
	start := time.Now()
	result := receipt{State: "unknown", started: start}
	var streaming *bool
	code := 502
	meta := parseSessionMeta(payload)
	session, sessionHint := sessionHeader(r)
	sessionSource := ""
	if session != "" {
		sessionSource = "header"
	}
	if session == "" && meta.Body != "" {
		session = "goshare-body-" + hash(key + "|" + model + "|" + meta.Body)[:24]
		sessionSource = "body"
		sessionHint = meta.BodySource
	}
	if session == "" && meta.Previous != "" {
		if mapped := a.responseSession(meta.Previous); mapped != "" {
			session = mapped
			sessionSource = "chain"
			sessionHint = "chain:previous_response_id"
		}
	}
	if session == "" {
		if anchor := conversationAnchor(meta); anchor != "" {
			session = "goshare-conv-" + hash(key + "|" + model + "|" + anchor)[:24]
			sessionSource = "derived"
			sessionHint = "derived:system+user+tools"
		} else {
			session = "goshare-rand-" + shortID()
			sessionSource = "random"
			sessionHint = "random"
		}
	}
	require(valid(session, 256), 400, "会话标识无效")
	if !models {
		defer func() {
			_, err := a.db.Exec(`UPDATE requests SET code=?,ms=?,tokens=?,allowance=?,price=?,charge=?,source=?,state=? WHERE id=?`, code, time.Since(start).Milliseconds(), result.Tokens, result.Allowance, result.Price, result.Charge, result.Source, result.State, id)
			if err != nil {
				log.Printf("settlement failed for request %d: %v", id, err)
				return
			}
			// Extra telemetry must never make a successful settlement roll back.
			_, err = a.db.Exec(`INSERT INTO request_meta(request,endpoint,stream,ttft,stop,input,output,reasoning,cache_read,cache_write,session_source,session_key,session_hint) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, id, r.URL.Path, streaming, result.TTFT, result.Stop, result.Input, result.Output, result.Reasoning, result.Read, result.Write, sessionSource, hash(session)[:16], sessionHint)
			if err != nil {
				log.Printf("metadata unavailable for request %d: %v", id, err)
			}
			if p := planFromSource(result.Source); p != "" {
				_, _ = a.db.Exec("UPDATE teams SET plan=? WHERE id=? AND plan<>?", p, t, p)
			}
		}()
	}
	req, e := http.NewRequestWithContext(r.Context(), r.Method, a.base+path, bytes.NewReader(payload))
	check(e)
	req.Header.Set("Authorization", "Bearer "+secret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Opencode-Session", session)
	req.Header.Set("User-Agent", "GoShare/0.2")
	for _, k := range []string{"Accept", "Anthropic-Version", "Anthropic-Beta", "OpenAI-Beta"} {
		if x := r.Header.Get(k); x != "" {
			req.Header.Set(k, x)
		}
	}
	resp, e := a.client.Do(req)
	require(e == nil, 502, "连接 Go 上游失败")
	defer resp.Body.Close()
	code = resp.StatusCode
	if x := resp.Header.Get("Retry-After"); x != "" {
		w.Header().Set("Retry-After", x)
	}
	if code < 200 || code > 299 {
		if code == 429 || code == 401 || code == 403 {
			_, _ = a.db.Exec("UPDATE teams SET synced=0 WHERE id=? AND secret=?", t, enc)
		}
		if code < 500 {
			result.State = "failed"
		}
		if code < 400 {
			code = 502
		}
		require(false, code, fmt.Sprintf("OpenCode Go 请求失败（%d），请检查模型、额度与订阅状态", code))
	}
	if models {
		allowed := allowedModels(a.db, t, u)
		if len(allowed) > 0 {
			body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			check(err)
			var data map[string]any
			if json.Unmarshal(body, &data) == nil {
				set := map[string]bool{}
				for _, m := range allowed {
					set[strings.ToLower(strings.TrimSpace(m))] = true
				}
				for _, field := range []string{"data", "models"} {
					if arr, ok := data[field].([]any); ok {
						filtered := make([]any, 0, len(arr))
						for _, item := range arr {
							obj, ok := item.(map[string]any)
							if !ok {
								continue
							}
							id, _ := obj["id"].(string)
							if id == "" {
								id, _ = obj["model"].(string)
							}
							if set[strings.ToLower(id)] {
								filtered = append(filtered, item)
							}
						}
						data[field] = filtered
						break
					}
				}
				if out, err := json.Marshal(data); err == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(code)
					_, _ = w.Write(out)
					return
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.Copy(w, resp.Body)
		return
	}
	stream := strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream")
	streaming = &stream
	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Accel-Buffering", "no")
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(code)
	if err := result.forward(w, resp.Body, stream); err != nil {
		result.State = "unknown"
		code = 499
	}
	if result.ResponseID != "" {
		a.rememberResponse(result.ResponseID, session)
	}
}
func (a *app) reserve(t, u int64, key string, enc []byte, model string) int64 {
	tx, e := a.db.Begin()
	check(e)
	defer tx.Rollback()
	var raw string
	e = tx.QueryRow("SELECT meters FROM teams JOIN keys ON team=teams.id WHERE teams.id=? AND teams.secret=? AND keys.uid=? AND hash=? AND keys.disabled=0", t, enc, u, key).Scan(&raw)
	require(e == nil, 403, "订阅或密钥已变动")
	var m meters
	check(json.Unmarshal([]byte(raw), &m))
	require(modelAllowed(tx, t, u, model), 403, "该模型不在当前可用规则中")
	validateBudget(tx, t, u, m)
	id := newID()
	run(tx, "INSERT INTO requests(id,team,uid,at,model) VALUES(?,?,?,?,?)", id, t, u, now(), model)
	check(tx.Commit())
	return id
}
