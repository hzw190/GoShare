package server

// usage returns the range aggregates used by the usage console. Team totals,
// model totals and member totals are shared inside a team; request metadata
// stays owner-only, matching the request log access rules.
func (a *app) usage(u int64, in input) obj {
	tx, err := a.db.Begin()
	check(err)
	defer tx.Rollback()
	t := in.Team
	require(member(tx, t, u), 403, "无权访问这个车队")
	require(in.Range >= 1 && in.Range <= 30, 400, "时间范围无效")
	require(in.Offset >= -14*3600 && in.Offset <= 14*3600, 400, "时区参数无效")

	n := now()
	const day = int64(86400)
	from := ((n+in.Offset)/day)*day - in.Offset - (in.Range-1)*day
	to := n
	bucket := day
	if in.Range == 1 {
		bucket = 3600
	}
	where := " WHERE r.team=? AND r.at>=? AND r.at<=?"

	series := query(tx, `SELECT ((r.at+?)/?)*?-? at, count(*) calls,
	 coalesce(sum(r.tokens),0) tokens, coalesce(sum(r.allowance),0) allowance, coalesce(sum(r.charge),0) charge,
	 coalesce(sum(m.input),0) input, coalesce(sum(m.output),0) output, coalesce(sum(m.reasoning),0) reasoning,
	 coalesce(sum(m.cache_read),0) cacheRead, coalesce(sum(m.cache_write),0) cacheWrite
	 FROM requests r LEFT JOIN request_meta m ON m.request=r.id`+where+` GROUP BY 1 ORDER BY 1`,
		in.Offset, bucket, bucket, in.Offset, t, from, to)

	models := query(tx, `SELECT r.model, count(*) calls, coalesce(sum(r.tokens),0) tokens,
	 coalesce(sum(r.allowance),0) allowance, coalesce(sum(r.charge),0) charge, coalesce(sum(r.price),0) price,
	 coalesce(sum(m.input),0) input, coalesce(sum(m.output),0) output, coalesce(sum(m.reasoning),0) reasoning,
	 coalesce(sum(m.cache_read),0) cacheRead, coalesce(sum(m.cache_write),0) cacheWrite
	 FROM requests r LEFT JOIN request_meta m ON m.request=r.id`+where+`
	 GROUP BY r.model ORDER BY calls DESC, r.model`, t, from, to)

	var teamOwner int64
	check(tx.QueryRow("SELECT owner FROM teams WHERE id=?", t).Scan(&teamOwner))
	members := query(tx, `SELECT u.id, u.name, b.weight,
	 coalesce(s.calls,0) calls, coalesce(s.tokens,0) tokens, coalesce(s.allowance,0) allowance, coalesce(s.charge,0) charge,
	 coalesce(s.input,0) input, coalesce(s.output,0) output, coalesce(s.reasoning,0) reasoning,
	 coalesce(s.cacheRead,0) cacheRead, coalesce(s.cacheWrite,0) cacheWrite
	 FROM members b JOIN users u ON u.id=b.uid
	 LEFT JOIN (
	  SELECT r.uid, count(*) calls, coalesce(sum(r.tokens),0) tokens, coalesce(sum(r.allowance),0) allowance, coalesce(sum(r.charge),0) charge,
	   coalesce(sum(m.input),0) input, coalesce(sum(m.output),0) output, coalesce(sum(m.reasoning),0) reasoning,
	   coalesce(sum(m.cache_read),0) cacheRead, coalesce(sum(m.cache_write),0) cacheWrite
	  FROM requests r LEFT JOIN request_meta m ON m.request=r.id`+where+` GROUP BY r.uid
	 ) s ON s.uid=u.id
	 WHERE b.team=? ORDER BY u.id=? DESC, u.name COLLATE NOCASE, u.id`, t, from, to, t, teamOwner)

	summary := query(tx, `SELECT count(*) calls, coalesce(sum(r.tokens),0) tokens,
	 coalesce(sum(r.allowance),0) allowance, coalesce(sum(r.charge),0) charge, coalesce(sum(r.price),0) price,
	 coalesce(sum(m.input),0) input, coalesce(sum(m.output),0) output, coalesce(sum(m.reasoning),0) reasoning,
	 coalesce(sum(m.cache_read),0) cacheRead, coalesce(sum(m.cache_write),0) cacheWrite,
	 coalesce(sum(CASE WHEN r.state='unknown' THEN 1 ELSE 0 END),0) uncertain
	 FROM requests r LEFT JOIN request_meta m ON m.request=r.id`+where, t, from, to)[0]

	isOwner := owner(tx, t, u)
	reqSQL := requestColumns + where
	args := []any{t, from, to}
	if !isOwner {
		reqSQL += " AND r.uid=?"
		args = append(args, u)
	}
	reqSQL += " ORDER BY r.at DESC, r.id DESC LIMIT 10"
	requests := query(tx, reqSQL, args...)

	return obj{
		"from": from, "to": to, "bucket": bucket, "range": in.Range, "owner": isOwner,
		"series": series, "models": models, "members": members, "summary": summary, "requests": requests,
	}
}
