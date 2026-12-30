package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

const modelsTTL = int64(6 * 3600)

// readModels reads the official Go inference model catalog. The endpoint is
// documented as an OpenAI-style list under /v1/models; a few deployments may
// use a "models" array, so both shapes are accepted.
func (a *app) readModels(secret string) []obj {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	r, e := http.NewRequestWithContext(ctx, "GET", a.base+"/v1/models", nil)
	check(e)
	if secret != "" {
		r.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, e := a.client.Do(r)
	require(e == nil, 502, "无法连接 OpenCode Go")
	defer resp.Body.Close()
	require(resp.StatusCode == 200, 502, fmt.Sprintf("官方模型列表查询失败（HTTP %d），请检查 Go / Go Plus 密钥和订阅", resp.StatusCode))
	var payload struct {
		Data   []map[string]any `json:"data"`
		Models []map[string]any `json:"models"`
	}
	require(json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload) == nil, 502, "无法读取官方模型列表")
	items := payload.Data
	if len(items) == 0 {
		items = payload.Models
	}
	seen := map[string]bool{}
	out := []obj{}
	for _, item := range items {
		id, _ := item["id"].(string)
		if id == "" {
			id, _ = item["model"].(string)
		}
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		m := obj{"id": id}
		name, _ := item["name"].(string)
		if name == "" {
			name = id
		}
		m["name"] = name
		for _, k := range []string{"family", "owned_by", "type", "canonical_id", "provider", "release_date"} {
			if v, ok := item[k].(string); ok && v != "" {
				m[k] = v
			}
		}
		if v, ok := item["created"].(float64); ok {
			m["created"] = v
		}
		for _, k := range []string{"go", "cost"} {
			if v, ok := item[k].(map[string]any); ok {
				m[k] = v
			}
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		return fmt.Sprint(out[i]["id"]) < fmt.Sprint(out[j]["id"])
	})
	return out
}

func (a *app) tryReadModels(secret string) (models []obj, failure any) {
	defer func() {
		if r := recover(); r != nil {
			failure = r
		}
	}()
	return a.readModels(secret), nil
}

// loadModels returns a cached catalog for the configured TTL. If the upstream
// refresh fails, a stale cached copy is still preferred over an error.
func (a *app) loadModels(key int64, secret string) []obj {
	var raw string
	var at int64
	e := a.db.QueryRow("SELECT models,updated_at FROM model_cache WHERE key=?", key).Scan(&raw, &at)
	var cached []obj
	hasCache := e == nil && json.Unmarshal([]byte(raw), &cached) == nil
	hasQuota := false
	for _, m := range cached {
		if _, ok := m["go"]; ok {
			hasQuota = true
			break
		}
	}
	if hasCache && hasQuota && now()-at < modelsTTL {
		return cached
	}
	models, failure := a.tryReadModels(secret)
	if failure != nil {
		if hasCache {
			return cached
		}
		panic(failure)
	}
	b, err := json.Marshal(models)
	check(err)
	run(a.db, "INSERT OR REPLACE INTO model_cache(key,models,updated_at) VALUES(?,?,?)", key, string(b), now())
	return models
}

func (a *app) models(u int64, in input) obj {
	var key int64
	var secret string
	if u > 0 && in.Team > 0 {
		t := in.Team
		require(member(a.db, t, u), 403, "无权访问这个车队")
		var enc []byte
		e := a.db.QueryRow("SELECT secret FROM teams WHERE id=?", t).Scan(&enc)
		check(e)
		if len(enc) > 0 {
			key = t
			secret = a.decrypt(t, enc)
		}
	}
	return obj{"models": a.loadModels(key, secret)}
}
