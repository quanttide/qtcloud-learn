package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type giteaControl struct {
	started chan struct{}
	release chan struct{}
	block   atomic.Bool
	once    sync.Once
}

// fakeGitea 用 httptest 模拟 Gitea 只读接口：文件树 + raw 文件。
func fakeGitea(t *testing.T) *giteaControl {
	t.Helper()
	ctl := &giteaControl{started: make(chan struct{}, 1), release: make(chan struct{})}
	repos := map[string]map[string]string{
		"r-full": {
			"index.html":      `<script type="module" src="./engine.mjs"></script><img src="assets/logo.png">`,
			"engine.mjs":      `import './feedback.mjs'; import { d } from './decor.mjs'; fetch('data.json')`,
			"feedback.mjs":    `export const x = 1`,
			"decor.mjs":       `export const d = 1`,
			"data.json":       `{}`,
			"assets/logo.png": "png",
		},
		"r-missing": {
			"index.html": `<script type="module" src="./engine.mjs"></script>`,
			"engine.mjs": `import './feedback.mjs'; import './decor.mjs';`,
		},
		"r-noentry": {
			"engine.mjs": `export const x = 1`,
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ctl.block.Load() {
			select {
			case ctl.started <- struct{}{}:
			default:
			}
			<-ctl.release
		}
		if r.URL.Path == "" {
			http.NotFound(w, r)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, "/api/v1/repos/quanttide-class/")
		if rest == r.URL.Path {
			http.NotFound(w, r)
			return
		}
		parts := strings.SplitN(rest, "/", 2)
		repo, tail := parts[0], ""
		if len(parts) == 2 {
			tail = parts[1]
		}
		if strings.HasPrefix(tail, "git/trees/") {
			if repo == "r-broken" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte("boom"))
				return
			}
			files, ok := repos[repo]
			if !ok {
				http.NotFound(w, r)
				return
			}
			var entries []string
			for p := range files {
				entries = append(entries, fmt.Sprintf(`{"path":%q,"type":"blob"}`, p))
			}
			_, _ = w.Write([]byte(`{"tree":[` + strings.Join(entries, ",") + `]}`))
			return
		}
		if strings.HasPrefix(tail, "raw/") {
			files, ok := repos[repo]
			if !ok {
				http.NotFound(w, r)
				return
			}
			content, ok := files[strings.TrimPrefix(tail, "raw/")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(content))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(func() {
		ctl.once.Do(func() { close(ctl.release) })
		srv.Close()
	})
	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_ORG", "quanttide-class")
	return ctl
}

func TestArtifactHandler_CheckContent(t *testing.T) {
	env := newTestEnv(t)
	mux := env.mux
	ctl := fakeGitea(t)
	createLearner(t, mux, "l-1")
	createClass(t, mux, "c-1")

	create := func(id, ref, extra string) {
		t.Helper()
		refField := ""
		if ref != "" {
			refField = fmt.Sprintf(`,"proposal_ref":%q`, ref)
		}
		body := fmt.Sprintf(`{"id":%q,"learner_id":"l-1","class_id":"c-1","title":"作品 %s","note":"说明","state":"已完成","url":"https://example.com/%s","content_kind":"html"%s%s}`,
			id, id, id, refField, extra)
		assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)
	}
	create("a-full", "quanttide-class/r-full", "")
	create("a-missing", "quanttide-class/r-missing", "")
	create("a-noentry", "quanttide-class/r-noentry", "")
	create("a-broken", "quanttide-class/r-broken", "")
	create("a-nolink", "", "")

	assertError(t, request(t, mux, http.MethodPost, "/admin/artifacts/check-content", ""), http.StatusUnauthorized, "authorization_required")
	assertError(t, authRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", "user-token", ""), http.StatusForbidden, "admin_required")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", `{invalid`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", `{"ids":["nope"]}`), http.StatusNotFound, "artifact_not_found")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", `{"ids":[""]}`), http.StatusBadRequest, "id_required")

	w := adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", "")
	assertStatus(t, w, http.StatusOK)
	resp := assertJSON(t, w)
	if int(resp["total"].(float64)) != 5 || int(resp["ok"].(float64)) != 1 ||
		int(resp["missing_dependency"].(float64)) != 1 || int(resp["missing_entry"].(float64)) != 1 ||
		int(resp["unreadable"].(float64)) != 1 || int(resp["skipped"].(float64)) != 1 {
		t.Fatalf("check-content counts = %v", resp)
	}
	items, _ := resp["items"].([]any)
	byID := map[string]map[string]any{}
	for _, raw := range items {
		it := raw.(map[string]any)
		byID[it["id"].(string)] = it
	}
	missingItem, ok := byID["a-missing"]
	if !ok || missingItem["status"] != "missing_dependency" {
		t.Fatalf("a-missing item = %v", byID["a-missing"])
	}
	missingList := fmt.Sprint(missingItem["missing"])
	if !strings.Contains(missingList, "feedback.mjs") || !strings.Contains(missingList, "decor.mjs") {
		t.Fatalf("a-missing missing = %v", missingList)
	}
	if it := byID["a-noentry"]; it == nil || it["status"] != "missing_entry" {
		t.Fatalf("a-noentry item = %v", it)
	}
	if it := byID["a-broken"]; it == nil || it["status"] != "unreadable" {
		t.Fatalf("a-broken item = %v", it)
	}

	checkAdmin := func(id string) map[string]any {
		t.Helper()
		w := adminRequest(t, mux, http.MethodGet, "/artifacts/"+id, "")
		assertStatus(t, w, http.StatusOK)
		return assertJSON(t, w)
	}
	if got := checkAdmin("a-full")["content_check"]; got != "ok" {
		t.Fatalf("a-full content_check = %v", got)
	}
	got := checkAdmin("a-missing")["content_check"]
	if got == nil || !strings.Contains(got.(string), "missing_dependency") || !strings.Contains(got.(string), "feedback.mjs") {
		t.Fatalf("a-missing content_check = %v", got)
	}
	if got := checkAdmin("a-nolink")["content_check"]; got != "skipped" {
		t.Fatalf("a-nolink content_check = %v", got)
	}
	// 匿名公开投影不出现 content_check。
	pub := request(t, mux, http.MethodGet, "/artifacts/a-missing", "")
	assertStatus(t, pub, http.StatusOK)
	if _, leaked := assertJSON(t, pub)["content_check"]; leaked {
		t.Fatal("public projection leaked content_check")
	}

	// 指定 ids 只巡检选中作品。
	w = adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", `{"ids":["a-full"]}`)
	assertStatus(t, w, http.StatusOK)
	filtered := assertJSON(t, w)
	if int(filtered["total"].(float64)) != 1 || int(filtered["ok"].(float64)) != 1 {
		t.Fatalf("filtered counts = %v", filtered)
	}
	if got := checkAdmin("a-missing")["content_check"]; !strings.Contains(got.(string), "missing_dependency") {
		t.Fatalf("unselected artifact was overwritten: %v", got)
	}

	// 进程内防重入：第一轮进行中时第二轮 409。
	hook := ctl
	hook.block.Store(true)
	done := make(chan int, 1)
	go func() {
		r := httptest.NewRequest(http.MethodPost, "/admin/artifacts/check-content", strings.NewReader(`{"ids":["a-full"]}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer admin-token")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		done <- rec.Code
	}()
	select {
	case <-hook.started:
	case <-time.After(3 * time.Second):
		t.Fatal("first check-content did not reach gitea")
	}
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-content", `{"ids":["a-full"]}`), http.StatusConflict, "check_content_in_progress")
	hook.once.Do(func() { close(hook.release) })
	<-done
	hook.block.Store(false)
}
