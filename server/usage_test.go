package server

import (
	"testing"
	"time"
)

func TestUsageRangeAggregates(t *testing.T) {
	a := fixture(t)
	n := now()
	// Owner's successful request.
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,code,tokens,allowance,state) VALUES(1,1,1,?,'alpha',200,100,?,'ok')", n-3600, scale)
	run(a.db, "INSERT INTO request_meta(request,endpoint,stream,ttft,stop,input,output,reasoning,cache_read,cache_write) VALUES(1,'/v1/chat/completions',1,120,'stop',60,40,3,10,5)")
	// Member's successful request and one rejected request.
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,code,tokens,allowance,state) VALUES(2,1,2,?,'beta',200,200,?,'ok')", n-7200, 2*scale)
	run(a.db, "INSERT INTO request_meta(request,endpoint,stream,ttft,stop,input,output,reasoning,cache_read,cache_write) VALUES(2,'/v1/responses',1,80,'completed',120,80,0,0,0)")
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,code,state) VALUES(3,1,2,?,'alpha',429,'failed')", n-10800)
	// Outside the 7-day window.
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,code,tokens,allowance,state) VALUES(4,1,1,?,'alpha',200,999,?, 'ok')", n-20*86400, 9*scale)

	got := a.usage(1, input{Team: 1, Range: 7, Offset: 28800})
	summary := got["summary"].(obj)
	if summary["calls"] != int64(3) || summary["tokens"] != int64(300) || summary["allowance"] != int64(3*scale) ||
		summary["input"] != int64(180) || summary["output"] != int64(120) || summary["cacheRead"] != int64(10) || summary["cacheWrite"] != int64(5) {
		t.Fatalf("summary %v", summary)
	}
	models := got["models"].([]obj)
	if len(models) != 2 || models[0]["model"] != "alpha" || models[0]["calls"] != int64(2) || models[0]["allowance"] != int64(scale) {
		t.Fatalf("models %v", models)
	}
	if models[1]["model"] != "beta" || models[1]["allowance"] != int64(2*scale) || models[1]["input"] != int64(120) {
		t.Fatalf("model detail %v", models[1])
	}
	members := got["members"].([]obj)
	if len(members) != 2 || members[0]["id"] != int64(1) || members[1]["id"] != int64(2) {
		t.Fatalf("member order %v", members)
	}
	if members[0]["calls"] != int64(1) || members[1]["calls"] != int64(2) || members[1]["allowance"] != int64(2*scale) || members[1]["weight"] != int64(1) {
		t.Fatalf("member totals %v", members)
	}
	series := got["series"].([]obj)
	if len(series) == 0 || (series[0]["at"].(int64)+28800)%86400 != 0 {
		t.Fatalf("daily bucket alignment %v", series)
	}
	if len(got["requests"].([]obj)) != 3 {
		t.Fatalf("owner should see all team requests: %v", got["requests"])
	}

	// Members get the shared aggregates but only their own request metadata.
	member := a.usage(2, input{Team: 1, Range: 7, Offset: 28800})
	if member["summary"].(obj)["allowance"] != int64(3*scale) {
		t.Fatal("member lost shared summary")
	}
	rows := member["requests"].([]obj)
	if len(rows) != 2 || rows[0]["uid"] != int64(2) || rows[1]["uid"] != int64(2) {
		t.Fatalf("member request isolation %v", rows)
	}
	if member["owner"] != false {
		t.Fatal("member marked as owner")
	}

	// A wider range includes the old request.
	month := a.usage(1, input{Team: 1, Range: 30, Offset: 28800})
	if month["summary"].(obj)["allowance"] != int64(12*scale) || month["summary"].(obj)["calls"] != int64(4) {
		t.Fatalf("30 day range %v", month["summary"])
	}

	// Today is bucketed by hour.
	today := a.usage(1, input{Team: 1, Range: 1, Offset: 28800})
	if today["bucket"] != int64(3600) {
		t.Fatalf("hourly bucket %v", today["bucket"])
	}
	for _, row := range today["series"].([]obj) {
		if (row["at"].(int64)+28800)%3600 != 0 {
			t.Fatalf("hourly bucket alignment %v", row)
		}
	}
}

func TestUsageValidation(t *testing.T) {
	a := fixture(t)
	run(a.db, "INSERT INTO users VALUES(3,'three@test.invalid','Other',x'00')")
	expect := func(status int, f func()) {
		t.Helper()
		defer func() {
			p, ok := recover().(apiError)
			if !ok || p.status != status {
				t.Fatalf("got %v want %d", p, status)
			}
		}()
		f()
	}
	expect(400, func() { a.usage(1, input{Team: 1, Range: 0}) })
	expect(400, func() { a.usage(1, input{Team: 1, Range: 31}) })
	expect(400, func() { a.usage(1, input{Team: 1, Range: 7, Offset: 15 * 3600}) })
	expect(403, func() { a.usage(3, input{Team: 1, Range: 7}) })
	// The clock helper is shared with the rest of the app.
	if time.Now().Unix()-now() > 2 {
		t.Fatal("clock moved unexpectedly")
	}
}
