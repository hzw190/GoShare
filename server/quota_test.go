package server

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMeterDetailMonthly(t *testing.T) {
	a := fixture(t)
	n := time.Now().UTC()
	m := meters{
		"rolling": {"ok", 1, n.Add(time.Hour)},
		"weekly":  {"ok", 1, n.Add(72 * time.Hour)},
		"monthly": {"ok", 1, n.Add(120 * time.Hour)},
	}
	raw, _ := json.Marshal(m)
	run(a.db, "UPDATE teams SET plan='go', budget=?, meters=? WHERE id=1", 10*scale, string(raw))
	catalog := `[{"id":"deepseek-v4.1-flash","name":"DeepSeek V4.1 Flash 1214","type":"chat","go":{"monthly_usage":{"go":100,"go-plus":200,"go-teams":105}}}]`
	run(a.db, "INSERT OR REPLACE INTO model_cache(key,models,updated_at) VALUES(0,?,?)", catalog, now())
	// $20.30 fee on the $100 Go limit => 2.03 subscription-scale allowance.
	run(a.db, "INSERT INTO requests(team,uid,at,model,code,price,allowance,state) VALUES(1,1,?,'deepseek-v4.1-flash',200,?,?,'ok')",
		now()-10, int64(20.30*scale), int64(2.03*scale))
	out := a.meterDetail(1, input{Team: 1, Window: "monthly"})
	rows := out["rows"].([]obj)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	row := rows[0]
	total := out["total"].(obj)
	// Personal share is 50% of $10 = $5; 2.03/5 = 40.6%.
	if row["requests"].(int64) != 1 || row["cost"].(int64) != int64(20.30*scale) ||
		row["allowance"].(int64) != int64(2.03*scale) || row["tenths"].(int64) != 400 {
		t.Fatalf("row=%v", row)
	}
	if total["allowance"].(int64) != int64(2.03*scale) || total["tenths"].(int64) != 400 {
		t.Fatalf("total=%v", total)
	}
}
