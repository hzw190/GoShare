package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

func (a *app) readUsage(secret string) meters {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	r, e := http.NewRequestWithContext(ctx, "GET", a.base+"/v1/usage", nil)
	check(e)
	r.Header.Set("Authorization", "Bearer "+secret)
	resp, e := a.client.Do(r)
	require(e == nil, 502, "无法连接 OpenCode Go")
	defer resp.Body.Close()
	require(resp.StatusCode == 200, 502, fmt.Sprintf("官方额度查询失败（HTTP %d），请检查 Go / Go Plus 密钥和订阅", resp.StatusCode))
	var data struct{ Usage meters }
	require(json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&data) == nil, 502, "无法读取官方额度")
	for _, key := range []string{"rolling", "weekly", "monthly"} {
		m := data.Usage[key]
		require((m.Status == "ok" || m.Status == "rate-limited") && !m.Reset.IsZero() && m.Percent >= 0 && m.Percent <= 100, 502, "官方额度信息不完整")
	}
	return data.Usage
}
func (a *app) refresh(t, u int64, old []byte, secret string, bind bool) (meters, string) {
	start := now()
	m := a.readUsage(secret)
	plan := ""
	if bind {
		plan = a.probePlan(secret)
	}
	b, e := json.Marshal(m)
	check(e)
	tx, e := a.db.Begin()
	check(e)
	defer tx.Rollback()
	if bind {
		require(owner(tx, t, u), 403, "限车主操作")
		enc := a.box.Seal(nil, nil, []byte(secret), []byte(fmt.Sprint(t)))
		run(tx, "UPDATE teams SET secret=?,synced=?,meters=? WHERE id=?", enc, start, string(b), t)
		if plan != "" {
			run(tx, "UPDATE teams SET plan=? WHERE id=?", plan, t)
		}
		if budget, ok := planBudgets[plan]; ok && budget > 0 {
			run(tx, "UPDATE teams SET budget=? WHERE id=? AND budget=0", budget, t)
		}
		run(tx, "DELETE FROM snapshots WHERE team=?", t)
		audit(tx, t, u, "绑定了 Go 订阅")
	} else {
		r := run(tx, "UPDATE teams SET synced=?,meters=? WHERE id=? AND secret=? AND synced<=?", start, string(b), t, old, start)
		n, _ := r.RowsAffected()
		require(n == 1, 409, "订阅状态发生变化，请重试")
	}
	run(tx, "INSERT OR REPLACE INTO snapshots VALUES(?,?,?,?)", t, start, m["monthly"].Percent, m["monthly"].Reset.Unix())
	check(tx.Commit())
	return m, plan
}
func (a *app) decrypt(t int64, enc []byte) string {
	require(len(enc) > 0, 409, "车主尚未绑定 OpenCode Go / Go Plus")
	b, err := a.box.Open(nil, nil, enc, []byte(fmt.Sprint(t)))
	require(err == nil, 500, "上游密钥解密失败，请检查主密钥")
	return string(b)
}
func (a *app) syncUpstream(u int64, in input, op string) obj {
	t := in.Team
	require(owner(a.db, t, u), 403, "限车主操作")
	a.allow(fmt.Sprint("sync", u), 8)
	plan := ""
	if op == "bind" {
		require(valid(in.Secret, 512), 400, "请输入 Go / Go Plus API 密钥")
		_, plan = a.refresh(t, u, nil, in.Secret, true)
	} else {
		var enc []byte
		check(a.db.QueryRow("SELECT secret FROM teams WHERE id=?", t).Scan(&enc))
		secret := a.decrypt(t, enc)
		a.refresh(t, u, enc, secret, false)
		var current string
		if e := a.db.QueryRow("SELECT plan FROM teams WHERE id=?", t).Scan(&current); e == nil && current == "" {
			if p := a.probePlan(secret); p != "" {
				plan = p
				run(a.db, "UPDATE teams SET plan=? WHERE id=? AND plan=''", p, t)
				if budget, ok := planBudgets[p]; ok && budget > 0 {
					run(a.db, "UPDATE teams SET budget=? WHERE id=? AND budget=0", budget, t)
				}
			}
		}
	}
	return obj{"ok": true, "plan": plan}
}

var planBudgets = map[string]int64{
	"go":       10 * scale,
	"go-plus":  40 * scale,
	"go-teams": 20 * scale,
}

// detectMissingPlans identifies teams bound before plan detection existed, or
// whose earlier probe could not determine the plan.
func (a *app) detectMissingPlans() {
	rows, e := a.db.Query("SELECT id, secret FROM teams WHERE secret IS NOT NULL AND plan=''")
	if e != nil {
		return
	}
	type pending struct {
		id  int64
		enc []byte
	}
	var list []pending
	for rows.Next() {
		var p pending
		if rows.Scan(&p.id, &p.enc) == nil && len(p.enc) > 0 {
			list = append(list, p)
		}
	}
	rows.Close()
	for _, p := range list {
		raw, err := a.box.Open(nil, nil, p.enc, []byte(fmt.Sprint(p.id)))
		if err != nil {
			continue
		}
		plan := a.probePlan(string(raw))
		if plan == "" {
			continue
		}
		_, _ = a.db.Exec("UPDATE teams SET plan=? WHERE id=? AND plan='' AND secret=?", plan, p.id, p.enc)
		if budget, ok := planBudgets[plan]; ok && budget > 0 {
			_, _ = a.db.Exec("UPDATE teams SET budget=? WHERE id=? AND budget=0", budget, p.id)
		}
	}
}

func planFromSource(source string) string {
	switch source {
	case "go", "go-plus", "go-teams":
		return source
	}
	return ""
}

type probeModel struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Cost   struct {
		Text struct {
			Input struct {
				Price float64 `json:"price"`
			} `json:"input"`
			Output struct {
				Price float64 `json:"price"`
			} `json:"output"`
		} `json:"text"`
	} `json:"cost"`
	Go struct {
		Limited bool `json:"limited_regions"`
	} `json:"go"`
}

var probeFallbacks = []string{"glm-5.3-flash", "mimo-v2.6-flash", "hy4-flash"}

// probeCandidates returns the cheapest non-limited chat models so the plan
// probe stays a tiny request and avoids models blocked by region settings.
func (a *app) probeCandidates(secret string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	r, e := http.NewRequestWithContext(ctx, "GET", a.base+"/v1/models", nil)
	if e != nil {
		return nil
	}
	if secret != "" {
		r.Header.Set("Authorization", "Bearer "+secret)
	}
	r.Header.Set("User-Agent", "GoShare/0.2")
	resp, e := a.client.Do(r)
	if e != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil
	}
	var data struct {
		Data   []probeModel `json:"data"`
		Models []probeModel `json:"models"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&data) != nil {
		return nil
	}
	items := data.Data
	if len(items) == 0 {
		items = data.Models
	}
	type candidate struct {
		id    string
		price float64
	}
	var list []candidate
	seen := map[string]bool{}
	for _, m := range items {
		if m.ID == "" || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		if m.Type != "" && m.Type != "chat" {
			continue
		}
		if m.Status == "deprecated" || m.Go.Limited {
			continue
		}
		in, out := m.Cost.Text.Input.Price, m.Cost.Text.Output.Price
		if in+out <= 0 {
			continue
		}
		list = append(list, candidate{m.ID, in + out})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].price < list[j].price })
	out := []string{}
	for _, c := range list {
		out = append(out, c.id)
		if len(out) == 3 {
			break
		}
	}
	return out
}

// probePlan sends one minimal inference request and reads the plan from either
// usage.opencode.billing_source (go / go-plus) or a refusal's metadata.product.
func (a *app) probePlan(secret string) string {
	models := a.probeCandidates(secret)
	if len(models) == 0 {
		models = probeFallbacks
	}
	for _, model := range models {
		body, _ := json.Marshal(obj{
			"model":      model,
			"messages":   []obj{{"role": "user", "content": "hi"}},
			"max_tokens": 1,
			"stream":     false,
		})
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		r, e := http.NewRequestWithContext(ctx, "POST", a.base+"/openai/v1/chat/completions", bytes.NewReader(body))
		if e != nil {
			cancel()
			continue
		}
		r.Header.Set("Authorization", "Bearer "+secret)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("User-Agent", "GoShare/0.2")
		r.Header.Set("x-opencode-session", "goshare-bind-probe-"+shortID())
		resp, e := a.client.Do(r)
		if e != nil {
			cancel()
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		cancel()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var res struct {
				Usage struct {
					OpenCode struct {
						BillingSource string `json:"billing_source"`
					} `json:"opencode"`
				} `json:"usage"`
			}
			if json.Unmarshal(raw, &res) == nil {
				if p := planFromSource(res.Usage.OpenCode.BillingSource); p != "" {
					return p
				}
			}
			return ""
		}
		var env struct {
			Metadata struct {
				Product string `json:"product"`
			} `json:"metadata"`
		}
		if json.Unmarshal(raw, &env) == nil {
			if p := planFromSource(env.Metadata.Product); p != "" {
				return p
			}
		}
	}
	return ""
}
func validateBudget(tx *sql.Tx, t, u int64, m meters) {
	for _, x := range m {
		require(x.Status == "ok" && x.Percent < 100, 429, "Go 订阅额度已用尽，请等待重置")
	}
	var budget, weight, total int64
	var mode string
	check(tx.QueryRow("SELECT mode,budget FROM teams WHERE id=?", t).Scan(&mode, &budget))
	if budget == 0 || mode == "free" {
		return
	}
	if mode == "custom" {
		weight = count(tx, "SELECT weight FROM members WHERE team=? AND uid=?", t, u)
		total = count(tx, "SELECT sum(weight) FROM members WHERE team=?", t)
	} else {
		weight = 1
		total = count(tx, "SELECT count(*) FROM members WHERE team=?", t)
	}
	month, week, rolling := windows(m)
	share := budget * weight / total
	for _, v := range []struct {
		start, cap int64
		label      string
	}{{month, share, "月度"}, {week, share / 2, "每周"}, {rolling, share / 5, "5 小时"}} {
		used := count(tx, "SELECT coalesce(sum(allowance),0) FROM requests WHERE team=? AND uid=? AND at>=?", t, u, v.start)
		require(used < v.cap, 429, "个人"+v.label+"预算已耗尽")
	}
}
