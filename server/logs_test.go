package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLogAccessAndPagination(t *testing.T) {
	a := fixture(t)
	run(a.db, `WITH RECURSIVE seq(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM seq WHERE i<526)
 INSERT INTO requests(team,uid,at,model,state,code) SELECT 1,1+i%2,?, 'test','ok',iif(i%2=1,200,429) FROM seq`, now())
	in := input{Team: 1, Action: "requests"}
	q := a.logs(1, in)
	page := q["rows"].([]obj)
	if len(page) != 250 || !q["more"].(bool) {
		t.Fatal("cursor page size")
	}
	in.Before = page[249]["id"].(int64)
	if a.logs(1, in)["rows"].([]obj)[0]["id"].(int64) != in.Before-1 {
		t.Fatal("bad next page")
	}
	in.Before = 0
	in.Person = 1
	in.ID = 526
	if len(a.logs(2, in)["rows"].([]obj)) > 0 {
		t.Fatal("cross-member detail")
	}
	if len(a.logs(1, in)["rows"].([]obj)) != 1 {
		t.Fatal("missing owner detail")
	}
	in.ID = 0
	in.Code = 429
	if len(a.logs(2, in)["rows"].([]obj)) > 0 {
		t.Fatal("cross-member code filter")
	}
	in.Action = "errors"
	in.From = now() - 86400
	in.Offset = 28800
	buckets := a.logs(2, in)["buckets"].([]obj)
	if len(buckets) != 1 || buckets[0]["calls"] != int64(263) || buckets[0]["code"] != int64(200) {
		t.Fatal(buckets)
	}
	if (buckets[0]["at"].(int64)+in.Offset)%86400 != 0 {
		t.Fatal("wrong local midnight")
	}
	in.Action = "requests"
	in.From = 0
	in.Code = 0
	if models := a.logs(1, in)["models"].([]string); len(models) != 1 || models[0] != "test" {
		t.Fatalf("distinct models %v", models)
	}
	expectAPI(t, 400, func() {
		bad := in
		bad.Code = 418
		a.logs(1, bad)
	})
	expectAPI(t, 400, func() {
		bad := in
		bad.Outcome = "unknown"
		a.logs(1, bad)
	})
}

func TestLogRetention(t *testing.T) {
	a := fixture(t)
	old := now() - 31*86400
	recent := now() - 86400
	run(a.db, "INSERT INTO requests(id,team,uid,at,model,state) VALUES(10,1,1,?,'old','ok'),(11,1,1,?,'new','ok')", old, recent)
	run(a.db, "INSERT INTO request_meta(request,endpoint,stream,ttft,stop,input,output,reasoning,cache_read,cache_write) VALUES(10,'/v1/messages',0,NULL,'',1,2,0,0,0),(11,'/v1/messages',0,NULL,'',1,2,0,0,0)")
	run(a.db, "INSERT INTO audit(id,team,uid,action,at) VALUES(10,1,1,'旧记录',?),(11,1,1,'新记录',?)", old, recent)
	run(a.db, "INSERT INTO audit_info VALUES(10,'update','x','x','x'),(11,'update','x','x','x')")
	pruneLogs(a.db)
	if count(a.db, "SELECT count(*) FROM requests WHERE id=10") != 0 || count(a.db, "SELECT count(*) FROM request_meta WHERE request=10") != 0 {
		t.Fatal("old request not pruned")
	}
	if count(a.db, "SELECT count(*) FROM audit WHERE id=10") != 0 || count(a.db, "SELECT count(*) FROM audit_info WHERE event=10") != 0 {
		t.Fatal("old audit not pruned")
	}
	if count(a.db, "SELECT count(*) FROM requests WHERE id=11") != 1 || count(a.db, "SELECT count(*) FROM audit WHERE id=11") != 1 {
		t.Fatal("recent logs removed")
	}
}
func TestStreamMetadata(t *testing.T) {
	for _, tc := range []struct {
		data, reason string
		tokens, read int64
	}{
		{`{"type":"message_start","message":{"usage":{"input_tokens":50,"cache_read_input_tokens":12}}}
{"type":"content_block_delta","delta":{"text":"hello"}}
{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":4}}`, "end_turn", 66, 12},
		{`{"type":"response.output_text.delta","delta":"hi"}
{"type":"response.completed","response":{"usage":{"input_tokens":40,"output_tokens":8,"input_tokens_details":{"cached_tokens":13},"output_tokens_details":{"reasoning_tokens":3}}}}`, "completed", 48, 13},
		{`{"choices":[{"delta":{"content":"hi"}}]}
{"choices":[{"finish_reason":"stop"}]}
{"usage":{"opencode":{"tokens":{"input":1,"output":5,"cache_read":30,"cache_write_5m":8}}}}`, "stop", 44, 30},
	} {
		r := receipt{started: time.Now()}
		raw := "data: " + strings.ReplaceAll(tc.data, "\n", "\n\ndata: ") + "\n\n"
		w := httptest.NewRecorder()
		if err := r.forward(w, strings.NewReader(raw), true); err != nil || w.Body.String() != raw || r.Stop != tc.reason || r.TTFT == nil || r.Tokens != tc.tokens || number(r.Read) != tc.read {
			t.Fatal(tc.reason, r, err)
		}
	}
}
