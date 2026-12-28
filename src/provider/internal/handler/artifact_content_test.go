package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestArtifactContent_ProxyFromGitea(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token test-token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/api/v1/repos/quanttide-class/demo-repo/raw/index.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>demo</html>"))
		case "/api/v1/repos/quanttide-class/demo-repo/raw/assets/logo.svg":
			_, _ = w.Write([]byte("<svg/>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_ORG", "quanttide-class")

	env := newTestEnv(t)
	mux := env.mux
	createLearner(t, mux, "learner-01-lijiehan")
	createClass(t, mux, "c-1")
	body := fmt.Sprintf(`{"id":"learner-01-lijiehan-06","learner_id":"learner-01-lijiehan","class_id":"c-1","title":"连连看","note":"说明","state":"已完成","url":"https://example.com/old","slug":"demo-work","proposal_ref":"quanttide-class/demo-repo","content_kind":"html","entry_path":"index.html"}`)
	assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)

	// 入口与子资源均按请求从 Gitea 读取并带正确 Content-Type。
	w := request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/demo-work/content/index.html", "")
	assertStatus(t, w, http.StatusOK)
	if !strings.Contains(w.Body.String(), "<html>demo</html>") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content response = %q ct=%q", w.Body.String(), w.Header().Get("Content-Type"))
	}
	if got := w.Header().Get("Content-Disposition"); got != "inline" {
		t.Fatalf("content-disposition = %q want inline", got)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("access-control-allow-origin = %q want *", got)
	}
	w = request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/demo-work/content/assets/logo.svg", "")
	assertStatus(t, w, http.StatusOK)
	if w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("svg content-type = %q", w.Header().Get("Content-Type"))
	}

	// 元文件、缺失文件返回 404 content_not_found。
	assertError(t, request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/demo-work/content/README.md", ""), http.StatusNotFound, "content_not_found")
	assertError(t, request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/demo-work/content/missing.js", ""), http.StatusNotFound, "content_not_found")
}

func TestArtifactContent_UnconfiguredAndInvalidKind(t *testing.T) {
	env := newTestEnv(t)
	mux := env.mux
	createLearner(t, mux, "learner-01-lijiehan")
	createClass(t, mux, "c-1")
	bad := `{"id":"learner-01-lijiehan-06","learner_id":"learner-01-lijiehan","class_id":"c-1","title":"x","note":"x","state":"x","url":"https://example.com","content_kind":"bad"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/artifacts", bad), http.StatusBadRequest, "invalid_content_kind")
	t.Setenv("GITEA_API_BASE", "")
	t.Setenv("GITEA_TOKEN", "")
	okBody := `{"id":"learner-01-lijiehan-06","learner_id":"learner-01-lijiehan","class_id":"c-1","title":"x","note":"x","state":"x","url":"https://example.com","slug":"demo-work","proposal_ref":"quanttide-class/demo-repo"}`
	assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", okBody), http.StatusCreated)
	assertError(t, request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/demo-work/content/index.html", ""), http.StatusServiceUnavailable, "gitea_not_configured")
}
