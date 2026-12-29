package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// seedPortfolioFixtures 建两个学员/班级与三件作品（分布在两个班），供列表测试。
func seedPortfolioFixtures(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	createLearner(t, mux, "learner-01-lijiehan")
	createLearner(t, mux, "learner-02-liuyueyun")
	createClass(t, mux, "ai-programming-1")
	createClass(t, mux, "ai-creative-1")

	arts := []string{
		`{"id":"art-1","learner_id":"learner-01-lijiehan","class_id":"ai-programming-1","class_name":"AI编程班","title":"连连看","note":"内部备注1","state":"已完成","url":"u1","slug":"lianliankan-onet","content_kind":"html","hosted_url":"/content/1","proposal_ref":"quanttide-class/r1","check_detail":"secret"}`,
		`{"id":"art-2","learner_id":"learner-02-liuyueyun","class_id":"ai-programming-1","class_name":"AI编程班","title":"展示而非告知","note":"内部备注2","state":"已完成","url":"u2","slug":"show-not-tell","content_kind":"image"}`,
		`{"id":"art-3","learner_id":"learner-01-lijiehan","class_id":"ai-creative-1","class_name":"AI创意班","title":"创意作品","note":"内部备注3","state":"进行中","url":"u3","slug":"creative-one"}`,
	}
	for _, b := range arts {
		if w := adminRequest(t, mux, http.MethodPost, "/artifacts", b); w.Code != http.StatusCreated {
			t.Fatalf("seed artifact: %d %s", w.Code, w.Body.String())
		}
	}
}

func TestListPortfolios_BasicProjectionAndLearnerIdentity(t *testing.T) {
	mux := setupMux(t)
	seedPortfolioFixtures(t, mux)

	w := request(t, mux, http.MethodGet, "/portfolios", "")
	assertStatus(t, w, http.StatusOK)
	if got := w.Header().Get("Vary"); got != "Authorization" {
		t.Fatalf("Vary = %q", got)
	}
	rows := assertJSONArray(t, w)
	if len(rows) != 3 {
		t.Fatalf("GET /portfolios len = %d, want 3: %s", len(rows), w.Body.String())
	}

	bySlug := map[string]map[string]any{}
	for _, r := range rows {
		m := r.(map[string]any)
		bySlug[m["slug"].(string)] = m
	}
	first := bySlug["lianliankan-onet"]
	if first["learner_slug"] != "lijiehan" {
		t.Errorf("learner_slug = %v, want lijiehan", first["learner_slug"])
	}
	if first["learner_name"] == "" {
		t.Errorf("learner_name empty: %v", first)
	}
	if first["class_name"] != "AI编程班" {
		t.Errorf("class_name = %v", first["class_name"])
	}
	for _, hidden := range []string{"note", "proposal_ref", "check_detail", "artifact_refs", "source_url", "publish_ref"} {
		if _, leaked := first[hidden]; leaked {
			t.Errorf("public portfolio leaked %s: %v", hidden, first)
		}
	}
}

func TestListPortfolios_Filters(t *testing.T) {
	mux := setupMux(t)
	seedPortfolioFixtures(t, mux)

	// class_id 过滤：ai-programming-1 有 2 件。
	w := request(t, mux, http.MethodGet, "/portfolios?class_id=ai-programming-1", "")
	if rows := assertJSONArray(t, w); len(rows) != 2 {
		t.Fatalf("class filter len = %d, want 2", len(rows))
	}

	// learner_slug 过滤：lijiehan 有 2 件。
	w = request(t, mux, http.MethodGet, "/portfolios?learner_slug=lijiehan", "")
	rows := assertJSONArray(t, w)
	if len(rows) != 2 {
		t.Fatalf("learner_slug filter len = %d, want 2", len(rows))
	}
	for _, r := range rows {
		if r.(map[string]any)["learner_slug"] != "lijiehan" {
			t.Fatalf("row not of lijiehan: %v", r)
		}
	}

	// 不存在的 learner_slug：空数组（不 404）。
	w = request(t, mux, http.MethodGet, "/portfolios?learner_slug=nobody", "")
	assertStatus(t, w, http.StatusOK)
	if rows := assertJSONArray(t, w); len(rows) != 0 {
		t.Fatalf("unknown learner filter len = %d, want 0", len(rows))
	}

	// limit=1：只返回 1 条。
	w = request(t, mux, http.MethodGet, "/portfolios?limit=1", "")
	if rows := assertJSONArray(t, w); len(rows) != 1 {
		t.Fatalf("limit len = %d, want 1", len(rows))
	}

	// 非法 limit：400 invalid_query。
	assertError(t, request(t, mux, http.MethodGet, "/portfolios?limit=0", ""), http.StatusBadRequest, "invalid_query")
	assertError(t, request(t, mux, http.MethodGet, "/portfolios?limit=abc", ""), http.StatusBadRequest, "invalid_query")
}

func TestPortfolioDetail_IncludesLearnerIdentity(t *testing.T) {
	mux := setupMux(t)
	seedPortfolioFixtures(t, mux)

	w := request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/lianliankan-onet", "")
	assertStatus(t, w, http.StatusOK)
	got := assertJSON(t, w)
	if got["learner_slug"] != "lijiehan" || got["learner_name"] == "" {
		t.Fatalf("portfolio detail missing learner identity: %v", got)
	}
}

func TestCORS_PreflightAndHeaders(t *testing.T) {
	h := CORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// OPTIONS 预检直接 204，带 CORS 头。
	req := httptest.NewRequest(http.MethodOptions, "/portfolios", nil)
	req.Header.Set("Origin", "https://lite.qtclass.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS = %d, want 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("ACAO = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if allowMethods := rec.Header().Get("Access-Control-Allow-Methods"); allowMethods == "" {
		t.Fatal("missing Allow-Methods")
	} else {
		for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete} {
			if !strings.Contains(allowMethods, m) {
				t.Fatalf("Allow-Methods %q should contain %s", allowMethods, m)
			}
		}
	}
	if headers := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(headers, "Authorization") {
		t.Fatalf("Allow-Headers %q should contain Authorization", headers)
	}

	// 普通 GET 透传到下一个 handler 并补头。
	req = httptest.NewRequest(http.MethodGet, "/portfolios", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("GET missing ACAO")
	}
}

func TestCORS_DoesNotBypassAdminAuth(t *testing.T) {
	// CORS 只是外层包装；/admin 路由未带 token 时仍由 handler 返回 401/403。
	mux := setupMux(t)
	seedPortfolioFixtures(t, mux)
	req := httptest.NewRequest(http.MethodPost, "/admin/artifacts/check-links", strings.NewReader(""))
	rec := httptest.NewRecorder()
	CORS(mux).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized && rec.Code != http.StatusForbidden {
		t.Fatalf("admin route via CORS without token = %d, want 401/403", rec.Code)
	}
}
