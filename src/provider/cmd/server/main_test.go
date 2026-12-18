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

// TestRouter_SpecRoutes 冒烟测试：对齐 spec 的资源路由已注册并可创建/读取。
func TestRouter_SpecRoutes(t *testing.T) {
	mux := newRouter()

	cases := []struct {
		name string
		path string
		body string
	}{
		{"learners", "/learners", `{"user_id":"user-123","schedule_id":"schedule-agent-engineer"}`},
		{"tasks", "/tasks", `{"id":"task-data-second-brain","title":"熟悉数据工程第二大脑","description":"完成一条改进建议。"}`},
		{"schedules", "/schedules", `{"id":"schedule-agent-engineer","title":"智能体工程师训练营","tasks":[{"id":"task-data-second-brain","title":"熟悉数据工程第二大脑","description":"完成一条改进建议。"}]}`},
		{"completions", "/completions", `{"learner_id":"lea-1","task_id":"task-data-second-brain"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// GET 列表应返回 200
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200; body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// POST 创建应返回 201
			req = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec = httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("POST %s = %d, want 201; body=%s", tc.path, rec.Code, rec.Body.String())
			}
		})
	}
}

// TestRouter_ReservedArtifacts 预留接口：产出物读取已挂载，数据源未接回空列表。
func TestRouter_ReservedArtifacts(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/artifacts", nil)
	rec := httptest.NewRecorder()

	newRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /artifacts = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Fatalf("body = %q, want []（数据源未接）", got)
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

// TestRouter_ClassRoutes 班级路由：读公开，写需管理员身份。
func TestRouter_ClassRoutes(t *testing.T) {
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

	mux := newRouter()
	req := httptest.NewRequest(http.MethodGet, "/classes", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /classes = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(`{"id":"demo-1","course":"demo","name":"首期","status":"recruiting"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /classes without token = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(`{"id":"demo-1","course":"demo","name":"首期","status":"recruiting"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer admin-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /classes with admin = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
}
