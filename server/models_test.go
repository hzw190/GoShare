package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModelsCatalog(t *testing.T) {
	a := fixture(t)
	enc := a.box.Seal(nil, nil, []byte("fake-model-secret"), []byte("1"))
	run(a.db, "UPDATE teams SET secret=? WHERE id=1", enc)
	var gotAuth, gotPath string
	calls := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		fmt.Fprint(w, `{"object":"list","data":[{"id":"z-model","name":"Z Model","family":"deepseek","owned_by":"opencode","go":{"monthly_usage":{"go":15}}},{"id":"a-model","owned_by":"anthropic","go":{"monthly_usage":{"go":20}}}]}`)
	}))
	defer fake.Close()
	a.base = fake.URL
	out := a.models(2, input{Team: 1})
	if gotAuth != "Bearer fake-model-secret" || gotPath != "/v1/models" || calls != 1 {
		t.Fatalf("upstream request %s %s calls=%d", gotAuth, gotPath, calls)
	}
	models := out["models"].([]obj)
	if len(models) != 2 || models[0]["id"] != "a-model" || models[0]["name"] != "a-model" ||
		models[1]["id"] != "z-model" || models[1]["name"] != "Z Model" || models[1]["family"] != "deepseek" {
		t.Fatalf("models %v", models)
	}
	// A second call is served from the cache without touching upstream.
	a.models(2, input{Team: 1})
	if calls != 1 {
		t.Fatalf("cache miss, calls=%d", calls)
	}
	// Expiring the cache triggers one periodic refresh.
	run(a.db, "UPDATE model_cache SET updated_at=updated_at-? WHERE key=1", modelsTTL+1)
	a.models(2, input{Team: 1})
	if calls != 2 {
		t.Fatalf("cache did not refresh, calls=%d", calls)
	}
	expectAPI(t, 403, func() { a.models(3, input{Team: 1}) })
	// Unbound teams and previews share the public catalog cache.
	run(a.db, "INSERT INTO teams(id,name,owner,seats) VALUES(2,'Unbound',1,2)")
	run(a.db, "INSERT INTO members VALUES(2,1,1)")
	gotAuth = "unset"
	if len(a.models(1, input{Team: 2})["models"].([]obj)) != 2 || gotAuth != "" || calls != 3 {
		t.Fatalf("unbound team should fetch public catalog, auth=%q calls=%d", gotAuth, calls)
	}
	gotAuth = "unset"
	if len(a.models(0, input{})["models"].([]obj)) != 2 || gotAuth != "unset" || calls != 3 {
		t.Fatalf("preview should reuse public catalog cache, auth=%q calls=%d", gotAuth, calls)
	}
}
