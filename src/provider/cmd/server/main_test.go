package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	newRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != "ok\n" {
		t.Fatalf("expected body %q, got %q", "ok\n", got)
	}
}

func startAdminAuth(t *testing.T) {
	t.Helper()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/qtcloud-auth/userinfo" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(identity.User{Sub: "admin-sub", Username: "admin", Role: "admin"})
	}))
	t.Cleanup(up.Close)
	t.Setenv("QTCLOUD_LEARN_API_BASE_URL", up.URL)
}

// TestRouter_PublicReads 读接口公开；旧 Completion / Schedule / Task 接口已下线。
func TestRouter_PublicReads(t *testing.T) {
	mux := newRouter()
	for _, path := range []string{"/learners", "/artifacts", "/classes"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200; body=%s", path, rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("GET %s Content-Type = %q", path, ct)
		}
	}
	for _, path := range []string{"/completions", "/schedules", "/tasks"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404（旧接口已下线）", path, rec.Code)
		}
	}
}

// TestRouter_WriteAuth 学习者与作品写接口需管理员身份。
func TestRouter_WriteAuth(t *testing.T) {
	startAdminAuth(t)
	mux := newRouter()

	learnerBody := `{"id":"learner-1","name":"张三"}`
	req := httptest.NewRequest(http.MethodPost, "/learners", strings.NewReader(learnerBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /learners without token = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/learners", strings.NewReader(learnerBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /learners with admin = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	artifactBody := `{"id":"artifact-1","learner_id":"learner-1","class_id":"class-1","class_name":"AI编程班","title":"作品一","note":"说明","state":"已完成","url":"https://example.com/1"}`
	// 作品创建会校验引用对象存在，先建班级
	classBody := `{"id":"class-1","course":"demo","name":"首期","status":"recruiting"}`
	req = httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(classBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /classes with admin = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/artifacts", strings.NewReader(artifactBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /artifacts with admin = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/artifacts", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("GET /artifacts = %s, err=%v", rec.Body.String(), err)
	}
}

// TestRouter_ProgressRoutes 课时进度路由已注册：缺 token 回 401（而非 404），两种方法都挂上。
func TestRouter_ProgressRoutes(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		req := httptest.NewRequest(method, "/enrollments/demo-1:lea-1/progress", strings.NewReader(`{"lessonSlug":"lesson-1"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		newRouter().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s /enrollments/{id}/progress = %d, want 401; body=%s", method, rec.Code, rec.Body.String())
		}
	}
}

// TestRouter_NoVersionPrefix API 禁止 /api、/v1 一类前缀：带前缀的路径一律不路由（404）。
func TestRouter_NoVersionPrefix(t *testing.T) {
	for _, path := range []string{"/api/v1/learners", "/api/v1/artifacts", "/api/learners", "/v1/learners"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		newRouter().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404（带版本前缀的路径不得注册）", path, rec.Code)
		}
	}
}

// TestRouter_PatchAlias PATCH 与 PUT 同样注册为局部更新入口。
func TestRouter_PatchAlias(t *testing.T) {
	mux := newRouter()
	for _, path := range []string{"/classes/x", "/learners/x", "/artifacts/x"} {
		req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("PATCH %s = %d, want 401; body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

// TestRouter_ClassRoutes 班级路由：读公开，写需管理员身份。
func TestRouter_ClassRoutes(t *testing.T) {
	startAdminAuth(t)
	mux := newRouter()
	req := httptest.NewRequest(http.MethodGet, "/classes", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /classes = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	body := `{"id":"demo-1","course":"demo","name":"首期","status":"recruiting"}`
	req = httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /classes without token = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /classes with admin = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
}

// TestRouter_AssignmentFlow 作业循环端到端（admin 放行班级授权）：
// 建班 → 布置 → 名单核对 → 登记提交 → 列表；未登录写回 401。
func TestRouter_AssignmentFlow(t *testing.T) {
	startAdminAuth(t)
	mux := newRouter()
	auth := func(req *http.Request) { req.Header.Set("Authorization", "Bearer admin-token") }

	// 未登录布置作业 → 401（路由已注册，不是 404）。
	req := httptest.NewRequest(http.MethodPost, "/classes/c1/assignments",
		strings.NewReader(`{"title":"第1次作业"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST assignment without token = %d, want 401", rec.Code)
	}

	// 建班。
	req = httptest.NewRequest(http.MethodPost, "/classes",
		strings.NewReader(`{"id":"c1","course":"production-internship","name":"生产实习班","status":"running"}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create class = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	// 布置作业。
	req = httptest.NewRequest(http.MethodPost, "/classes/c1/assignments",
		strings.NewReader(`{"title":"第1周 · Issue","brief":"五件齐全","due_at":"2026-12-31"}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create assignment = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var asg map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &asg); err != nil {
		t.Fatal(err)
	}
	asgID, _ := asg["id"].(string)
	if asgID == "" {
		t.Fatalf("assignment id missing: %s", rec.Body.String())
	}

	// 旧粘贴核对端点已下线（认证后请求也 404）。
	req = httptest.NewRequest(http.MethodPost, "/classes/c1/assignments/reconcile", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("old paste reconcile = %d, want 404", rec.Code)
	}

	// 原生学籍核对：初始无学籍/提交 -> 200 空汇总。
	req = httptest.NewRequest(http.MethodGet, "/assignments/"+asgID+"/reconcile", nil)
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("native reconcile = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var summary map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary["total_roster"].(float64) != 0 || summary["outside_roster"].(float64) != 0 {
		t.Fatalf("native reconcile empty summary wrong: %s", rec.Body.String())
	}

	// 学前准备：建学习者 l2 并加入 c1 学籍（管理员补录只限本班学籍）。
	req = httptest.NewRequest(http.MethodPost, "/learners",
		strings.NewReader(`{"id":"l2","name":"李四"}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create learner l2 = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/admin/enrollments",
		strings.NewReader(`{"class_id":"c1","learner_id":"l2","username":"lisi"}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("enroll l2 = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	// 管理员补录提交（admin 代学籍内 l2）。
	req = httptest.NewRequest(http.MethodPost, "/admin/assignments/"+asgID+"/submissions",
		strings.NewReader(`{"learner_id":"l2","url":"https://x/l2"}`))
	req.Header.Set("Content-Type", "application/json")
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin backfill = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); !strings.Contains(got, `"source":"admin"`) {
		t.Fatalf("admin backfill source missing: %s", got)
	}

	// 核对：名单 1 人、已交 1、名单外 0。
	req = httptest.NewRequest(http.MethodGet, "/assignments/"+asgID+"/reconcile", nil)
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("native reconcile after submission = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var afterSummary map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &afterSummary); err != nil {
		t.Fatal(err)
	}
	if afterSummary["total_roster"].(float64) != 1 || afterSummary["outside_roster"].(float64) != 0 ||
		afterSummary["submitted"].(float64) != 1 {
		t.Fatalf("native reconcile summary wrong: %s", rec.Body.String())
	}

	// 列出提交。
	req = httptest.NewRequest(http.MethodGet, "/assignments/"+asgID+"/submissions", nil)
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list submissions = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var subs []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &subs); err != nil || len(subs) != 1 {
		t.Fatalf("submissions = %s err=%v", rec.Body.String(), err)
	}

	// 学员本人提交列表路由存在（admin 的 sub 未绑定 learner，返回空数组 200）。
	req = httptest.NewRequest(http.MethodGet, "/me/submissions", nil)
	auth(req)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /me/submissions = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}
