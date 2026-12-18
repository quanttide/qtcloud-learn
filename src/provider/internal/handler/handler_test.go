package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// setupMux 创建注册了 Learner / Artifact 路由的 mux，用于 handler 测试。
func setupMux(t *testing.T) *http.ServeMux {
	t.Helper()
	auth := newTestAuth(t)
	learnerStore := store.NewLearnerStore()
	artifactStore := store.NewLearnArtifactStore()

	learnerh := NewLearnerHandler(learnerStore, auth)
	artifacth := NewArtifactHandler(artifactStore, auth)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /learners", learnerh.List)
	mux.HandleFunc("POST /learners", learnerh.Create)
	mux.HandleFunc("GET /learners/{id}", learnerh.Get)
	mux.HandleFunc("PUT /learners/{id}", learnerh.Update)
	mux.HandleFunc("DELETE /learners/{id}", learnerh.Delete)
	mux.HandleFunc("GET /artifacts", artifacth.List)
	mux.HandleFunc("POST /artifacts", artifacth.Create)
	mux.HandleFunc("GET /artifacts/{id}", artifacth.Get)
	mux.HandleFunc("PUT /artifacts/{id}", artifacth.Update)
	mux.HandleFunc("DELETE /artifacts/{id}", artifacth.Delete)
	return mux
}

func request(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return authRequest(t, mux, method, path, "", body)
}

func adminRequest(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return authRequest(t, mux, method, path, "admin-token", body)
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Errorf("status = %d, want %d; body = %s", w.Code, want, w.Body.String())
	}
}

func assertJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v; body=%s", err, w.Body.String())
	}
	return data
}

func assertJSONArray(t *testing.T, w *httptest.ResponseRecorder) []any {
	t.Helper()
	var data []any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON array: %v; body=%s", err, w.Body.String())
	}
	return data
}

// --- Learner ---

func TestLearnerHandler_ReadWrite(t *testing.T) {
	mux := setupMux(t)

	w := request(t, mux, "GET", "/learners", "")
	assertStatus(t, w, 200)
	assertJSONArray(t, w)

	body := `{"id":"learner-1","name":"张三","badge":"1 个游戏","note":"课堂作品示例","user_id":"user-123"}`
	assertStatus(t, request(t, mux, "POST", "/learners", body), 401)
	assertStatus(t, authRequest(t, mux, "POST", "/learners", "user-token", body), 403)

	w = adminRequest(t, mux, "POST", "/learners", body)
	assertStatus(t, w, 201)
	l := assertJSON(t, w)
	if l["id"] != "learner-1" || l["name"] != "张三" || l["badge"] != "1 个游戏" || l["note"] != "课堂作品示例" {
		t.Fatalf("Create = %v", l)
	}
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", body), 409)
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", `{invalid`), 400)

	w = request(t, mux, "GET", "/learners/learner-1", "")
	assertStatus(t, w, 200)
	assertStatus(t, request(t, mux, "GET", "/learners/nonexistent", ""), 404)

	assertStatus(t, authRequest(t, mux, "PUT", "/learners/learner-1", "user-token", `{"name":"x"}`), 403)
	w = adminRequest(t, mux, "PUT", "/learners/learner-1", `{"name":"张三丰"}`)
	assertStatus(t, w, 200)
	l = assertJSON(t, w)
	if l["name"] != "张三丰" || l["user_id"] != "user-123" || l["note"] != "课堂作品示例" {
		t.Fatalf("Update = %v", l)
	}
	assertStatus(t, adminRequest(t, mux, "PUT", "/learners/nonexistent", `{"name":"x"}`), 404)

	assertStatus(t, request(t, mux, "DELETE", "/learners/learner-1", ""), 401)
	assertStatus(t, adminRequest(t, mux, "DELETE", "/learners/learner-1", ""), 204)
	assertStatus(t, adminRequest(t, mux, "DELETE", "/learners/nonexistent", ""), 404)
}

// --- LearnArtifact ---

const artifactBody = `{
  "id": "artifact-1",
  "learner_id": "learner-1",
  "class_id": "ai-programming-1",
  "class_name": "AI编程班",
  "title": "滁州夜市 · 串串摊（复刻版）",
  "note": "照官方版复刻上线。",
  "state": "已完成",
  "url": "https://example.com/works/chuanchuan",
  "action": "打开作品 →"
}`

func TestArtifactHandler_CRUDAndFilters(t *testing.T) {
	mux := setupMux(t)

	w := request(t, mux, "GET", "/artifacts", "")
	assertStatus(t, w, 200)
	assertJSONArray(t, w)

	assertStatus(t, request(t, mux, "POST", "/artifacts", artifactBody), 401)
	assertStatus(t, authRequest(t, mux, "POST", "/artifacts", "user-token", artifactBody), 403)

	w = adminRequest(t, mux, "POST", "/artifacts", artifactBody)
	assertStatus(t, w, 201)
	a := assertJSON(t, w)
	if a["id"] != "artifact-1" || a["class_name"] != "AI编程班" || a["state"] != "已完成" {
		t.Fatalf("Create = %v", a)
	}
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", artifactBody), 409)
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", `{"id":"bad"}`), 400)

	second := strings.Replace(artifactBody, `"id": "artifact-1"`, `"id": "artifact-2"`, 1)
	second = strings.Replace(second, `"Ai编程班"`, `"Ai编程班"`, 1)
	second = strings.Replace(second, `"AI编程班"`, `"AI创意班"`, 1)
	second = strings.Replace(second, `"learner-1"`, `"learner-2"`, 1)
	second = strings.Replace(second, `"ai-programming-1"`, `"ai-creative-1"`, 1)
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", second), 201)

	w = request(t, mux, "GET", "/artifacts", "")
	assertStatus(t, w, 200)
	if rows := assertJSONArray(t, w); len(rows) != 2 {
		t.Fatalf("GET /artifacts = %v", rows)
	}
	w = request(t, mux, "GET", "/artifacts?learner_id=learner-1", "")
	if rows := assertJSONArray(t, w); len(rows) != 1 || rows[0].(map[string]any)["id"] != "artifact-1" {
		t.Fatalf("filter learner = %v", rows)
	}
	w = request(t, mux, "GET", "/artifacts?class_id=ai-creative-1", "")
	if rows := assertJSONArray(t, w); len(rows) != 1 || rows[0].(map[string]any)["id"] != "artifact-2" {
		t.Fatalf("filter class = %v", rows)
	}
	w = request(t, mux, "GET", "/artifacts?class_name=AI%E7%BC%96%E7%A8%8B%E7%8F%AD", "")
	if rows := assertJSONArray(t, w); len(rows) != 1 || rows[0].(map[string]any)["id"] != "artifact-1" {
		t.Fatalf("filter class_name = %v", rows)
	}

	assertStatus(t, request(t, mux, "GET", "/artifacts/artifact-1", ""), 200)
	assertStatus(t, request(t, mux, "GET", "/artifacts/missing", ""), 404)

	assertStatus(t, authRequest(t, mux, "PUT", "/artifacts/artifact-1", "user-token", `{"state":"进行中"}`), 403)
	w = adminRequest(t, mux, "PUT", "/artifacts/artifact-1", `{"state":"进行中"}`)
	assertStatus(t, w, 200)
	a = assertJSON(t, w)
	if a["state"] != "进行中" || a["title"] != "滁州夜市 · 串串摊（复刻版）" {
		t.Fatalf("Update = %v", a)
	}
	assertStatus(t, adminRequest(t, mux, "PUT", fmt.Sprintf("/artifacts/%s", "missing"), `{"state":"进行中"}`), 404)

	assertStatus(t, request(t, mux, "DELETE", "/artifacts/artifact-1", ""), 401)
	assertStatus(t, adminRequest(t, mux, "DELETE", "/artifacts/artifact-1", ""), 204)
	assertStatus(t, adminRequest(t, mux, "DELETE", "/artifacts/missing", ""), 404)
}
