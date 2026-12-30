package server

import (
	"encoding/json"
	"math"
	"sort"
)

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case int32:
		return int64(x)
	}
	return 0
}

func (a *app) teamCatalog(t int64) []obj {
	var key int64
	var secret string
	var enc []byte
	if e := a.db.QueryRow("SELECT secret FROM teams WHERE id=?", t).Scan(&enc); e == nil && len(enc) > 0 {
		key = t
		secret = a.decrypt(t, enc)
	}
	return a.loadModels(key, secret)
}

// monthlyUsage builds a model-id -> monthly usage limit map for one plan from
// the official catalog's go.monthly_usage field.
func monthlyUsage(catalog []obj, plan string) map[string]float64 {
	out := map[string]float64{}
	for _, m := range catalog {
		id, _ := m["id"].(string)
		goObj, _ := m["go"].(map[string]any)
		if id == "" || goObj == nil {
			continue
		}
		usage, _ := goObj["monthly_usage"].(map[string]any)
		if usage == nil {
			continue
		}
		if v, ok := usage[plan].(float64); ok && v > 0 {
			out[id] = v
		}
	}
	return out
}

// allocate splits total across weights with largest-remainder rounding, mirroring
// the official console's wI() allocation helper.
func allocate(weights []float64, total int64) []int64 {
	out := make([]int64, len(weights))
	if total <= 0 || len(weights) == 0 {
		return out
	}
	var sum float64
	for _, w := range weights {
		if w > 0 {
			sum += w
		}
	}
	if sum <= 0 {
		return out
	}
	type rem struct {
		i int
		r float64
	}
	rems := make([]rem, 0, len(weights))
	var used int64
	for i, w := range weights {
		x := 0.0
		if w > 0 {
			x = w / sum * float64(total)
		}
		f := math.Floor(x)
		out[i] = int64(f)
		used += int64(f)
		if r := x - f; r > 0 {
			rems = append(rems, rem{i, r})
		}
	}
	sort.SliceStable(rems, func(i, j int) bool { return rems[i].r > rems[j].r })
	for k := int64(0); used+k < total && k < int64(len(rems)); k++ {
		out[rems[k].i]++
	}
	return out
}

// meterDetail returns per-model rows for one usage window of the current
// member, matching the official "每月详情 / 每周详情 / 5 小时窗口详情" dialog.
// Returned allowances use the official raw scale (opencode.allowance), i.e.
// six times GoShare's stored normalized allowance.
func (a *app) meterDetail(u int64, in input) obj {
	t := in.Team
	require(member(a.db, t, u), 403, "无权访问这个车队")
	win := in.Window
	require(win == "rolling" || win == "weekly" || win == "monthly", 400, "窗口无效")

	catalog := a.teamCatalog(t)
	tx, err := a.db.Begin()
	check(err)
	defer tx.Rollback()

	var mode, plan, rawMeters string
	var budget int64
	check(tx.QueryRow("SELECT mode,budget,plan,meters FROM teams WHERE id=?", t).Scan(&mode, &budget, &plan, &rawMeters))
	if plan == "" {
		plan = "go"
	}
	var ms meters
	check(json.Unmarshal([]byte(rawMeters), &ms))
	month, week, roll := windows(ms)
	start := month
	factor := 1.0
	switch win {
	case "weekly":
		start, factor = week, 0.5
	case "rolling":
		start, factor = roll, 0.2
	}

	var weight, total int64 = 1, 1
	if mode == "custom" {
		weight = count(tx, "SELECT weight FROM members WHERE team=? AND uid=?", t, u)
		total = count(tx, "SELECT coalesce(sum(weight),0) FROM members WHERE team=?", t)
	} else {
		total = count(tx, "SELECT count(*) FROM members WHERE team=?", t)
	}
	if total <= 0 {
		total = 1
	}
	var capNano int64
	if mode != "free" && budget > 0 {
		// Same subscription-price scale as stored budgets and allowances.
		capNano = int64(float64(budget) * float64(weight) / float64(total) * factor)
	}

	rows := query(tx, `SELECT r.model, count(*) requests, coalesce(sum(r.price),0) cost, coalesce(sum(r.allowance),0) allowance
	 FROM requests r WHERE r.team=? AND r.uid=? AND r.at>=? GROUP BY r.model`, t, u, start)
	limits := monthlyUsage(catalog, plan)
	planPrice := map[string]float64{"go": 10, "go-plus": 40, "go-teams": 20}[plan]
	if planPrice == 0 {
		planPrice = 10
	}

	type agg struct {
		model     string
		requests  int64
		cost      int64
		allowance int64
		weight    float64
	}
	list := make([]agg, 0, len(rows))
	var totalUsed int64
	for _, r := range rows {
		model, _ := r["model"].(string)
		cost := asInt64(r["cost"])
		allowance := asInt64(r["allowance"])
		totalUsed += allowance
		w := float64(0)
		if l := limits[model]; l > 0 {
			w = float64(cost) * planPrice / l
		}
		if w <= 0 {
			w = float64(allowance)
		}
		list = append(list, agg{model, asInt64(r["requests"]), cost, allowance, w})
	}

	weights := make([]float64, len(list))
	for i := range list {
		weights[i] = list[i].weight
	}
	var tenthsTotal int64
	if capNano > 0 {
		if totalUsed >= capNano {
			tenthsTotal = 1000
		} else {
			tenthsTotal = int64(math.Floor(float64(totalUsed)*100/float64(capNano))) * 10
		}
	}
	// Allocate in 0.001 USD units so sub-cent values (e.g. US$0.182) stay visible.
	usedUnits := (totalUsed + 500_000) / 1_000_000
	shares := allocate(weights, tenthsTotal)
	units := allocate(weights, usedUnits)

	out := make([]obj, 0, len(list))
	for i, r := range list {
		out = append(out, obj{
			"model":     r.model,
			"requests":  r.requests,
			"cost":      r.cost,
			"allowance": units[i] * 1_000_000,
			"tenths":    shares[i],
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a["tenths"].(int64) != b["tenths"].(int64) {
			return a["tenths"].(int64) > b["tenths"].(int64)
		}
		return a["cost"].(int64) > b["cost"].(int64)
	})
	return obj{
		"rows": out,
		"total": obj{
			"allowance": usedUnits * 1_000_000,
			"tenths":    tenthsTotal,
		},
	}
}
