package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

func member(q store, t, u int64) bool {
	return count(q, "SELECT count(*) FROM members WHERE team=? AND uid=?", t, u) == 1
}
func owner(q store, t, u int64) bool {
	return count(q, "SELECT count(*) FROM teams WHERE id=? AND owner=?", t, u) == 1
}
func (a *app) mutate(u int64, in input, op string) obj {
	tx, e := a.db.Begin()
	check(e)
	defer tx.Rollback()
	t := in.Team
	out := obj{"ok": true}
	switch op {
	case "create":
		require(valid(in.Name, 32), 400, "填写车队名称")
		require(count(tx, "SELECT count(*) FROM teams WHERE owner=?", u) < 20, 409, "创建的车队已达上限")
		t = newID()
		run(tx, "INSERT INTO teams(id,name,owner,seats) VALUES(?,?,?,?)", t, in.Name, u, 6)
		run(tx, "INSERT INTO members(team,uid) VALUES(?,?)", t, u)
		logChange(tx, t, u, "创建了车队", "create", in.Name, "车队", "成员数量不限")
		out["team"] = t
	case "preview", "apply":
		var name string
		err := tx.QueryRow("SELECT t.id,t.name FROM invites i JOIN teams t ON t.id=i.team WHERE i.hash=? AND i.expires>?", hash(in.Invite), now()).Scan(&t, &name)
		require(err == nil, 404, "邀请无效或已过期")
		require(!member(tx, t, u), 409, "你已经在这个车队中")
		n := count(tx, "SELECT count(*) FROM members WHERE team=?", t)
		out = obj{"name": name, "count": n}
		if op == "apply" {
			require(count(tx, "SELECT count(*) FROM applications WHERE team=? AND uid=?", t, u) == 0, 409, "已申请，请等待审核")
			run(tx, "INSERT INTO applications VALUES(?,?,?)", t, u, now())
			audit(tx, t, u, "申请加入车队")
		}
	case "key", "revoke", "disableKey", "enableKey":
		require(member(tx, t, u), 403, "没有车队访问权限")
		switch op {
		case "key":
			require(valid(in.Name, 32), 400, "请输入密钥名称")
			require(count(tx, "SELECT count(*) FROM keys WHERE team=? AND uid=?", t, u) < 10, 409, "每人最多 10 个密钥")
			k := "gs_" + token()
			enc := a.box.Seal(nil, nil, []byte(k), []byte("key:"+fmt.Sprint(t)))
			run(tx, "INSERT INTO keys(id,team,uid,label,prefix,hash,at,secret) VALUES(?,?,?,?,?,?,?,?)", newID(), t, u, in.Name, k[:16], hash(k), now(), enc)
			audit(tx, t, u, "创建了个人密钥")
			out["secret"] = k
		case "revoke":
			r := run(tx, "DELETE FROM keys WHERE team=? AND uid=? AND id=?", t, u, in.ID)
			n, _ := r.RowsAffected()
			require(n == 1, 404, "密钥不存在")
			audit(tx, t, u, "删除了个人密钥")
		case "disableKey", "enableKey":
			disabled := int64(0)
			msg := "恢复了个人密钥"
			if op == "disableKey" {
				disabled = 1
				msg = "禁用了个人密钥"
			}
			r := run(tx, "UPDATE keys SET disabled=? WHERE team=? AND uid=? AND id=?", disabled, t, u, in.ID)
			n, _ := r.RowsAffected()
			require(n == 1, 404, "密钥不存在")
			audit(tx, t, u, msg)
			out["disabled"] = disabled
		}
	case "leave", "remove":
		target := in.ID
		if op == "leave" {
			target = u
		} else {
			require(owner(tx, t, u), 403, "限车主操作")
		}
		require(!owner(tx, t, target) && member(tx, t, target), 403, "无法移除此成员")
		run(tx, "DELETE FROM keys WHERE team=? AND uid=?", t, target)
		run(tx, "DELETE FROM rules WHERE team=? AND uid=?", t, target)
		run(tx, "DELETE FROM members WHERE team=? AND uid=?", t, target)
		logChange(tx, t, u, fmt.Sprintf("成员 %s 已离队，个人密钥已撤销", userName(tx, target)), "remove", userName(tx, target), "成员", "已离队，个人密钥已撤销")
	default:
		require(owner(tx, t, u), 403, "限车主操作")
		switch op {
		case "invite":
			s := token()
			enc := a.box.Seal(nil, nil, []byte(s), []byte("invite:"+fmt.Sprint(t)))
			run(tx, "INSERT OR REPLACE INTO invites(team,hash,expires,token) VALUES(?,?,?,?)", t, hash(s), now()+7*86400, enc)
			audit(tx, t, u, "生成了 7 天有效的邀请链接")
			out["invite"] = s
		case "cancelInvite":
			run(tx, "DELETE FROM invites WHERE team=?", t)
			audit(tx, t, u, "撤销了邀请链接")
		case "approve", "reject":
			require(count(tx, "SELECT count(*) FROM applications WHERE team=? AND uid=?", t, in.ID) == 1, 404, "申请已处理")
			if op == "approve" {
				run(tx, "INSERT INTO members(team,uid) VALUES(?,?)", t, in.ID)
				logChange(tx, t, u, fmt.Sprintf("同意 %s 加入", userName(tx, in.ID)), "create", userName(tx, in.ID), "成员", "角色 · 成员")
			} else {
				logChange(tx, t, u, fmt.Sprintf("拒绝了 %s 的申请", userName(tx, in.ID)), "remove", userName(tx, in.ID), "加入申请", "申请已拒绝")
			}
			run(tx, "DELETE FROM applications WHERE team=? AND uid=?", t, in.ID)
		case "policy":
			prev := query(tx, "SELECT mode,budget FROM teams WHERE id=?", t)[0]
			require(in.Budget >= 0 && in.Budget <= 1000000*scale && (in.Mode == "free" || in.Mode == "custom" || in.Mode == "equal"), 400, "预算或分配模式无效")
			if in.Mode == "custom" {
				require(int64(len(in.Weights)) == count(tx, "SELECT count(*) FROM members WHERE team=?", t), 409, "成员列表有变动，请刷新")
				for id, w := range in.Weights {
					require(w >= 1 && w <= 10000 && member(tx, t, id), 400, "每人权重为 1 至 10000 的整数")
					run(tx, "UPDATE members SET weight=? WHERE team=? AND uid=?", w, t, id)
				}
			}
			run(tx, "UPDATE teams SET mode=?,budget=? WHERE id=?", in.Mode, in.Budget, t)
			modeNames := map[string]string{"equal": "平均分配", "free": "自由使用", "custom": "自定义权重"}
			diff := fmt.Sprintf("%s · $%g → %s · $%g", modeNames[prev["mode"].(string)], float64(prev["budget"].(int64))/scale, modeNames[in.Mode], float64(in.Budget)/scale)
			logChange(tx, t, u, "更新了成员分配和本地预算", "update", "额度分配", "车队规则", diff)
		case "unbind":
			run(tx, "UPDATE teams SET secret=NULL,synced=0,meters='{}' WHERE id=?", t)
			run(tx, "DELETE FROM snapshots WHERE team=?", t)
			run(tx, "DELETE FROM model_cache WHERE key=?", t)
			audit(tx, t, u, "断开了 Go 订阅")
		case "dissolve":
			var name string
			err := tx.QueryRow("SELECT name FROM teams WHERE id=?", t).Scan(&name)
			require(err == nil, 404, "车队不存在")
			for _, m := range query(tx, "SELECT uid FROM members WHERE team=? AND uid<>?", t, u) {
				uid := m["uid"].(int64)
				run(tx, "INSERT INTO notices(id,uid,kind,title,body,at) VALUES(?,?,?,?,?,?)", newID(), uid, "team_dissolved", "车队已解散", fmt.Sprintf("车主已解散车队「%s」，你已不再是该车队成员。", name), now())
			}
			run(tx, "DELETE FROM request_meta WHERE request IN (SELECT id FROM requests WHERE team=?)", t)
			run(tx, "DELETE FROM requests WHERE team=?", t)
			run(tx, "DELETE FROM audit_info WHERE event IN (SELECT id FROM audit WHERE team=?)", t)
			run(tx, "DELETE FROM audit WHERE team=?", t)
			run(tx, "DELETE FROM snapshots WHERE team=?", t)
			run(tx, "DELETE FROM keys WHERE team=?", t)
			run(tx, "DELETE FROM rules WHERE team=?", t)
			run(tx, "DELETE FROM applications WHERE team=?", t)
			run(tx, "DELETE FROM invites WHERE team=?", t)
			run(tx, "DELETE FROM members WHERE team=?", t)
			run(tx, "DELETE FROM model_cache WHERE key=?", t)
			run(tx, "DELETE FROM teams WHERE id=?", t)
		case "rule":
			require(in.ID >= 0, 400, "规则对象无效")
			if in.ID > 0 {
				require(member(tx, t, in.ID), 404, "成员不存在")
			}
			applyRule(tx, t, u, in.ID, in.Models)
		default:
			require(false, 404, "未知操作")
		}
	}
	check(tx.Commit())
	return out
}

const scale = 1_000_000_000

type meter struct {
	Status  string    `json:"status"`
	Percent float64   `json:"percent"`
	Reset   time.Time `json:"resetsAt"`
}
type meters map[string]meter

func priorMonth(t time.Time) time.Time {
	last := time.Date(t.Year(), t.Month(), 0, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
	return last.AddDate(0, 0, min(last.Day(), t.Day())-last.Day())
}
func windows(m meters) (int64, int64, int64) {
	n := time.Now().UTC()
	start := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.UTC)
	week := time.Date(n.Year(), n.Month(), n.Day()-(int(n.Weekday())+6)%7, 0, 0, 0, 0, time.UTC)
	roll := n.Add(-5 * time.Hour)
	if x := m["monthly"].Reset.UTC(); x.After(n) {
		start = priorMonth(x)
	} else if !x.IsZero() && x.After(start.AddDate(0, -1, 0)) {
		start = x
	}
	if x := m["weekly"].Reset.UTC(); x.After(n) {
		week = x.AddDate(0, 0, -7)
	}
	if x := m["rolling"].Reset.UTC(); x.After(n) {
		roll = x.Add(-5 * time.Hour)
	}
	return start.Unix(), week.Unix(), roll.Unix()
}
func (a *app) state(u, t int64) obj { return a.localState(u, t, 0) }
func (a *app) localState(u, t, offset int64) obj {
	require(offset >= -14*3600 && offset <= 14*3600, 400, "时区参数无效")
	tx, e := a.db.Begin()
	check(e)
	defer tx.Rollback()
	teams := query(tx, "SELECT id,name,owner FROM teams JOIN members ON team=id WHERE uid=? ORDER BY name COLLATE NOCASE, id", u)
	out := obj{"user": query(tx, "SELECT id,email,name FROM users WHERE id=?", u)[0], "teams": teams,
		"pending": query(tx, "SELECT name,at FROM teams JOIN applications ON id=team WHERE uid=?", u),
		"notices": query(tx, "SELECT id,kind,title,body,at FROM notices WHERE uid=? AND seen=0 ORDER BY at, id", u)}
	if len(teams) == 0 {
		return out
	}
	if t == 0 {
		t = teams[0]["id"].(int64)
	}
	require(member(tx, t, u), 403, "无权访问这个车队")
	team := query(tx, "SELECT id,name,owner,mode,budget,secret IS NOT NULL AS bound,synced,meters,plan FROM teams WHERE id=?", t)[0]
	var m meters
	check(json.Unmarshal([]byte(team["meters"].(string)), &m))
	team["meters"] = m
	month, week, roll := windows(m)
	team["start"] = month
	out["team"] = team
	isOwner := owner(tx, t, u)
	if isOwner {
		out["applications"] = query(tx, "SELECT u.id,u.name,a.at FROM applications a JOIN users u ON u.id=a.uid WHERE a.team=?", t)
		var inviteExpires int64
		var inviteToken []byte
		e := tx.QueryRow("SELECT expires,token FROM invites WHERE team=?", t).Scan(&inviteExpires, &inviteToken)
		if e != nil && e != sql.ErrNoRows {
			check(e)
		}
		out["expires"] = inviteExpires
		if inviteExpires > now() && len(inviteToken) > 0 {
			if raw, err := a.box.Open(nil, nil, inviteToken, []byte("invite:"+fmt.Sprint(t))); err == nil {
				out["invite"] = string(raw)
			}
		}
	}
	out["members"] = query(tx, `SELECT u.id,u.name,b.weight, coalesce(s.used,0) used,coalesce(s.week,0) week,coalesce(s.rolling,0) rolling,coalesce(s.calls,0) calls,coalesce(s.tokens,0) tokens
 FROM members b JOIN users u ON u.id=b.uid
 LEFT JOIN (SELECT uid,sum(iif(at>=?,allowance,0)) used,sum(iif(at>=?,allowance,0)) week,sum(iif(at>=?,allowance,0)) rolling,
 sum(at>=?) calls,sum(iif(at>=?,tokens,0)) tokens FROM requests WHERE team=? AND at>=? GROUP BY uid) s ON s.uid=b.uid
 WHERE b.team=? ORDER BY u.id=? DESC,u.name COLLATE NOCASE,u.id`, month, week, roll, month, month, t, min(month, week, roll), t, team["owner"])
	out["models"] = query(tx, `SELECT model,count(*) calls,sum(tokens) tokens,sum(allowance) used FROM requests WHERE team=? AND at>=? GROUP BY model ORDER BY calls DESC`, t, month)
	out["summary"] = query(tx, `SELECT count(*) calls,coalesce(sum(tokens),0) tokens,coalesce(sum(allowance),0) used,coalesce(sum(charge),0) charge,coalesce(sum(state='unknown'),0) uncertain FROM requests WHERE team=? AND at>=?`, t, month)[0]
	out["history"] = query(tx, `SELECT max(at) at, max(monthly) monthly FROM snapshots WHERE team=? AND at>=? AND reset=? GROUP BY (at+?)/86400 ORDER BY at`, t, month, m["monthly"].Reset.Unix(), offset)
	out["requests"] = query(tx, requestColumns+" WHERE r.team=? AND (? OR r.uid=?) ORDER BY r.at DESC, r.id DESC LIMIT 40", t, isOwner, u)
	out["dailyCalls"] = query(tx, "SELECT min(at) at,count(*) calls FROM requests WHERE team=? AND at>=? GROUP BY (at+?)/86400 ORDER BY at", t, month, offset)
	out["memberDaily"] = query(tx, `SELECT r.uid, ((r.at+?)/86400)*86400-? at, coalesce(sum(r.allowance),0) allowance
	 FROM requests r JOIN members m ON m.team=r.team AND m.uid=r.uid
	 WHERE r.team=? AND r.at>=? GROUP BY r.uid, at ORDER BY at, r.uid`, offset, offset, t, month)
	out["keys"] = query(tx, "SELECT id,label,prefix,at,secret IS NOT NULL AS copyable,disabled FROM keys WHERE team=? AND uid=? ORDER BY at DESC, id DESC", t, u)
	out["audit"] = query(tx, auditColumns+" WHERE a.team=? ORDER BY a.at DESC, a.id DESC LIMIT 80", t)
	out["auditDays"] = query(tx, "SELECT min(at) at,count(*) calls FROM audit WHERE team=? AND at>=? GROUP BY (at+?)/86400", t, now()-8*86400, offset)
	out["rules"] = ruleList(tx, t)
	out["availableModels"] = knownModels(tx, t)
	return out
}
