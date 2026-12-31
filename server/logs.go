package server

import "strings"

const logRetentionSeconds = int64(30 * 86400)

var httpStatusFilters = map[int64]bool{200: true, 400: true, 402: true, 429: true, 500: true, 502: true}

// pruneLogs enforces the 30-day retention window for request and audit logs.
func pruneLogs(q store) {
	cutoff := now() - logRetentionSeconds
	run(q, "DELETE FROM requests WHERE at < ?", cutoff)
	run(q, "DELETE FROM audit WHERE at < ?", cutoff)
}

const requestColumns = `SELECT r.id,u.name,r.uid,r.model,r.at,r.ms,r.code,r.tokens,r.allowance,r.price,r.charge,r.source,r.state,
 m.endpoint,m.stream,m.ttft,m.stop,m.input,m.output,m.reasoning,m.cache_read AS cacheRead,m.cache_write AS cacheWrite
 FROM requests r JOIN users u ON u.id=r.uid LEFT JOIN request_meta m ON m.request=r.id`
const auditColumns = `SELECT a.id,u.name,a.uid,a.at,a.action,i.operation,i.kind,i.resource,i.changes
 FROM audit a JOIN users u ON u.id=a.uid LEFT JOIN audit_info i ON i.event=a.id`

func userName(q store, u int64) string {
	return query(q, "SELECT name FROM users WHERE id=?", u)[0]["name"].(string)
}
func logChange(q store, t, u int64, msg, op, res, kind, changes string) {
	id := newID()
	run(q, "INSERT INTO audit(id,team,uid,action,at) VALUES(?,?,?,?,?)", id, t, u, msg, now())
	if op == "" {
		switch msg {
		case "创建了个人密钥":
			op, res, kind, changes = "create", userName(q, u), "API 密钥", "创建了个人密钥"
		case "撤销了个人密钥":
			op, res, kind, changes = "remove", userName(q, u), "API 密钥", "个人密钥已失效"
		case "删除了个人密钥":
			op, res, kind, changes = "remove", userName(q, u), "API 密钥", "已删除"
		case "禁用了个人密钥":
			op, res, kind, changes = "update", userName(q, u), "API 密钥", "已禁用"
		case "恢复了个人密钥":
			op, res, kind, changes = "update", userName(q, u), "API 密钥", "已恢复"
		case "申请加入车队":
			op, res, kind, changes = "create", userName(q, u), "加入申请", "等待审核"
		case "绑定了 Go 订阅":
			op, res, kind, changes = "update", "Go 订阅", "订阅", "绑定了上游密钥"
		case "断开了 Go 订阅":
			op, res, kind, changes = "remove", "Go 订阅", "订阅", "已解除绑定"
		case "生成了 7 天有效的邀请链接":
			op, res, kind, changes = "create", "邀请链接", "车队", "有效期 · 7 天"
		case "撤销了邀请链接":
			op, res, kind, changes = "remove", "邀请链接", "车队", "链接已失效"
		default:
			op, res, kind, changes = "update", "车队", "配置", msg
		}
	}
	run(q, "INSERT INTO audit_info VALUES(?,?,?,?,?)", id, op, res, kind, changes)
}

// Use the same access boundary for browsing, exporting and chart aggregation.
// A cursor is the last visible ID. New arrivals cannot shift existing pages.
func (a *app) logs(u int64, in input) obj {
	tx, err := a.db.Begin()
	check(err)
	defer tx.Rollback()
	t := in.Team
	require(member(tx, t, u), 403, "无权访问这个车队")
	require(in.From >= 0 && in.Offset >= -14*3600 && in.Offset <= 14*3600 && len(in.Name) <= 400 && len(in.Model) <= 180, 400, "筛选参数无效")
	isAudit := in.Action == "audit"
	key := "r"
	if isAudit {
		key = "a"
	}
	where := " WHERE " + key + ".team=? AND " + key + ".at>=?"
	args := []any{t, in.From}
	add := func(cond string, value any) { where += " AND " + cond; args = append(args, value) }
	if !isAudit && !owner(tx, t, u) {
		add("r.uid=?", u)
	} else if in.Person > 0 {
		add(key+".uid=?", in.Person)
	}
	if in.Before > 0 {
		table := "requests"
		if isAudit {
			table = "audit"
		}
		cursor := query(tx, "SELECT at FROM "+table+" WHERE id=?", in.Before)
		if len(cursor) == 0 {
			where += " AND 0"
		} else {
			at := cursor[0]["at"].(int64)
			where += " AND (" + key + ".at<? OR (" + key + ".at=? AND " + key + ".id<?))"
			args = append(args, at, at, in.Before)
		}
	}
	if isAudit {
		if in.Name != "" {
			add("instr(lower(u.name||' '||a.action||' '||coalesce(i.kind,'')||' '||coalesce(i.resource,'')||' '||coalesce(i.changes,'')),?)>0", strings.ToLower(in.Name))
		}
		if in.Outcome != "" {
			add(`coalesce(i.operation,case when a.action like '%撤销了%' or a.action like '%离队%' or a.action like '拒绝%' or a.action like '断开%' then 'remove' when a.action like '创建%' or a.action like '生成%' or a.action like '申请%' or a.action like '同意%' then 'create' else 'update' end)=?`, in.Outcome)
		}
		return pageLogs(tx, auditColumns+where+" ORDER BY a.at DESC, a.id DESC", args)
	}
	if in.Action == "errors" {
		require(in.From >= now()-32*86400, 400, "统计区间过长")
		return obj{"buckets": query(tx, `SELECT ((r.at+?)/86400)*86400-? at,r.code,count(*) calls FROM requests r`+where+" AND r.state!='running' GROUP BY 1,2 ORDER BY 1,2", append([]any{in.Offset, in.Offset}, args...)...)}
	}
	require(in.Action == "requests", 400, "未知日志类型")
	if in.Code > 0 {
		require(httpStatusFilters[in.Code], 400, "状态码筛选无效")
		add("r.code=?", in.Code)
	}
	if in.Model != "" {
		add("r.model=?", in.Model)
	}
	if in.ID > 0 {
		add("r.id=?", in.ID)
	}
	if in.Protocol != "" {
		add("m.endpoint=?", in.Protocol)
	}
	if in.Name != "" {
		add("instr(lower(u.name||' '||r.model||' '||r.code||' '||r.id),?)>0", strings.ToLower(in.Name))
	}
	switch in.Outcome {
	case "":
	case "success":
		where += " AND r.code BETWEEN 200 AND 299"
	case "failed":
		where += " AND (r.code>=500 OR r.code=0 AND r.state!='running')"
	case "rejected":
		where += " AND r.code BETWEEN 400 AND 498"
	case "cancelled":
		where += " AND r.code=499"
	default:
		require(false, 400, "请求状态筛选无效")
	}
	out := pageLogs(tx, requestColumns+where+" ORDER BY r.at DESC, r.id DESC", args)
	scope := " WHERE r.team=? AND r.model!=''"
	modelArgs := []any{t}
	if !owner(tx, t, u) {
		scope += " AND r.uid=?"
		modelArgs = append(modelArgs, u)
	}
	modelRows := query(tx, "SELECT DISTINCT r.model FROM requests r"+scope+" ORDER BY r.model", modelArgs...)
	models := make([]string, 0, len(modelRows))
	for _, row := range modelRows {
		if model, ok := row["model"].(string); ok && model != "" {
			models = append(models, model)
		}
	}
	out["models"] = models
	return out
}
func pageLogs(q store, sql string, args []any) obj {
	rows := query(q, sql+" LIMIT 251", args...)
	return obj{"rows": rows[:min(len(rows), 250)], "more": len(rows) > 250}
}
