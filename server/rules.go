package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ruleList returns stored rules with decoded model lists. uid 0 is the team
// default; other uids are member overrides.
func ruleList(q store, t int64) []obj {
	rows := query(q, "SELECT uid,models,updated_at FROM rules WHERE team=? ORDER BY CASE WHEN uid=0 THEN 0 ELSE 1 END, updated_at, uid", t)
	out := []obj{}
	for _, row := range rows {
		var models []string
		check(json.Unmarshal([]byte(row["models"].(string)), &models))
		out = append(out, obj{"uid": row["uid"], "models": models, "updated_at": row["updated_at"]})
	}
	return out
}

// allowedModels returns nil when the member has no rule and the team default
// is unrestricted. Member rules take precedence over the team default.
func allowedModels(q store, t, u int64) []string {
	var raw string
	err := q.QueryRow("SELECT models FROM rules WHERE team=? AND uid=?", t, u).Scan(&raw)
	if err == sql.ErrNoRows {
		err = q.QueryRow("SELECT models FROM rules WHERE team=? AND uid=0", t).Scan(&raw)
	}
	if err == sql.ErrNoRows {
		return nil
	}
	check(err)
	var models []string
	check(json.Unmarshal([]byte(raw), &models))
	return models
}

func knownModels(q store, t int64) []string {
	rows := query(q, "SELECT DISTINCT model FROM requests WHERE team=? AND model!='' ORDER BY model", t)
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if model, ok := row["model"].(string); ok && model != "" {
			out = append(out, model)
		}
	}
	return out
}

func modelAllowed(q store, t, u int64, model string) bool {
	models := allowedModels(q, t, u)
	if len(models) == 0 {
		return true
	}
	for _, m := range models {
		if m == model {
			return true
		}
	}
	return false
}

// applyRule normalises an allowed-model rule and records an audit entry. An
// empty model list removes the rule, restoring unrestricted access.
func applyRule(q store, t, actor, target int64, raw []string) {
	seen := map[string]bool{}
	models := []string{}
	for _, model := range raw {
		model = strings.TrimSpace(model)
		if model == "" || seen[model] {
			continue
		}
		require(valid(model, 180), 400, "模型 ID 无效")
		seen[model] = true
		models = append(models, model)
		require(len(models) <= 200, 400, "规则包含的模型过多")
	}
	resource := "团队默认"
	if target > 0 {
		resource = userName(q, target)
	}
	var prev string
	err := q.QueryRow("SELECT models FROM rules WHERE team=? AND uid=?", t, target).Scan(&prev)
	exists := err == nil
	if err != nil && err != sql.ErrNoRows {
		check(err)
	}
	if len(models) == 0 {
		if !exists {
			return
		}
		run(q, "DELETE FROM rules WHERE team=? AND uid=?", t, target)
		logChange(q, t, actor, "删除了模型规则", "remove", resource, "模型规则", "恢复全部模型")
		return
	}
	b, err := json.Marshal(models)
	check(err)
	run(q, "INSERT OR REPLACE INTO rules(team,uid,models,updated_at) VALUES(?,?,?,?)", t, target, string(b), now())
	action := "更新了模型规则"
	if !exists {
		action = "添加了模型规则"
	}
	list := strings.Join(models, "、")
	if r := []rune(list); len(r) > 100 {
		list = string(r[:100]) + "…"
	}
	logChange(q, t, actor, action, "update", resource, "模型规则", fmt.Sprintf("允许 %d 个模型：%s", len(models), list))
}
