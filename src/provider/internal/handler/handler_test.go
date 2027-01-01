package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// testEnv 是带全部资源路由的测试环境，所有 handler 共用同一组仓储。
type testEnv struct {
	mux         *http.ServeMux
	classes     *store.ClassStore
	learners    *store.LearnerStore
	enrollments *store.EnrollmentStore
	artifacts   *store.LearnArtifactStore
	artifacth   *ArtifactHandler
}

// newTestEnv 创建注册了 Class / Enrollment / Learner / Artifact / Progress 路由的 mux。
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	auth := newTestAuth(t)
	classes := store.NewClassStore()
	learners := store.NewLearnerStore()
	enrollments := store.NewEnrollmentStore()
	artifacts := store.NewLearnArtifactStore()
	grantStore := store.NewGrantStore()

	classh := NewClassHandler(classes, enrollments, artifacts, auth)
	learnerh := NewLearnerHandler(learners, enrollments, artifacts, auth)
	artifacth := NewArtifactHandler(artifacts, learners, classes, grantStore, auth)
	enrollh := NewEnrollmentHandler(classes, learners, enrollments, grantStore, auth)
	granth := NewAdminGrantHandler(grantStore, classes, learners, auth)
	assignmentStore := store.NewAssignmentStore()
	submissionStore := store.NewSubmissionStore()
	examStore := store.NewExaminationStore()
	examSubmissionStore := store.NewExamSubmissionStore()
	graduationStore := store.NewGraduationStore()
	assignmenth := NewAssignmentHandler(
		assignmentStore, submissionStore, store.NewExceptionStore(),
		classes, learners, enrollments, grantStore, auth)
	examh := NewExamHandler(
		examStore, examSubmissionStore, store.NewExamGradeStore(), store.NewEntitlementStore(),
		assignmentStore, classes, learners, enrollments, grantStore, auth)
	progressh := NewProgressHandler(
		classes, enrollments, learners, assignmentStore, submissionStore,
		examStore, examSubmissionStore, grantStore, auth)
	graduationh := NewGraduationHandler(classes, learners, graduationStore, grantStore, auth)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /classes", classh.List)
	mux.HandleFunc("POST /classes", classh.Create)
	mux.HandleFunc("GET /classes/{id}", classh.Get)
	mux.HandleFunc("PUT /classes/{id}", classh.Update)
	mux.HandleFunc("PATCH /classes/{id}", classh.Update)
	mux.HandleFunc("DELETE /classes/{id}", classh.Delete)
	mux.HandleFunc("GET /classes/{id}/admins", granth.ListByClass)
	mux.HandleFunc("POST /classes/{id}/admins", granth.Create)
	mux.HandleFunc("POST /admins/{id}/revoke", granth.Revoke)
	mux.HandleFunc("GET /me/admin-classes", granth.Me)
	mux.HandleFunc("GET /classes/{id}/assignments", assignmenth.ListByClass)
	mux.HandleFunc("POST /classes/{id}/assignments", assignmenth.Create)
	mux.HandleFunc("GET /assignments/{id}", assignmenth.Get)
	mux.HandleFunc("PUT /assignments/{id}", assignmenth.Update)
	mux.HandleFunc("PATCH /assignments/{id}", assignmenth.Update)
	mux.HandleFunc("GET /assignments/{id}/submissions", assignmenth.ListSubmissions)
	mux.HandleFunc("POST /assignments/{id}/submissions", assignmenth.CreateSubmission)
	mux.HandleFunc("POST /admin/assignments/{id}/submissions", assignmenth.AdminCreateSubmission)
	mux.HandleFunc("GET /learners", learnerh.List)
	mux.HandleFunc("POST /learners", learnerh.Create)
	mux.HandleFunc("GET /learners/{id}", learnerh.Get)
	mux.HandleFunc("PUT /learners/{id}", learnerh.Update)
	mux.HandleFunc("PATCH /learners/{id}", learnerh.Update)
	mux.HandleFunc("DELETE /learners/{id}", learnerh.Delete)
	mux.HandleFunc("GET /learners/{learnerSlug}/portfolios/{workSlug}", artifacth.Portfolio)
	mux.HandleFunc("GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}", artifacth.Content)
	mux.HandleFunc("HEAD /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}", artifacth.Content)
	mux.HandleFunc("GET /portfolios", artifacth.ListPortfolios)
	mux.HandleFunc("GET /artifacts", artifacth.List)
	mux.HandleFunc("POST /artifacts", artifacth.Create)
	mux.HandleFunc("GET /artifacts/{id}", artifacth.Get)
	mux.HandleFunc("PUT /artifacts/{id}", artifacth.Update)
	mux.HandleFunc("PATCH /artifacts/{id}", artifacth.Update)
	mux.HandleFunc("DELETE /artifacts/{id}", artifacth.Delete)
	mux.HandleFunc("POST /admin/artifacts/{id}/archive", artifacth.Archive)
	mux.HandleFunc("POST /admin/artifacts/check-links", artifacth.CheckLinks)
	mux.HandleFunc("POST /admin/artifacts/check-content", artifacth.CheckContent)
	mux.HandleFunc("GET /admin/artifacts/health", artifacth.Health)
	mux.HandleFunc("GET /classes/{id}/enrollments", enrollh.ListByClass)
	mux.HandleFunc("POST /classes/{id}/enrollments", enrollh.SelfEnroll)
	mux.HandleFunc("GET /enrollments", enrollh.List)
	mux.HandleFunc("POST /admin/enrollments", enrollh.AdminImport)
	mux.HandleFunc("GET /classes/{id}/progress", progressh.ByClass)
	mux.HandleFunc("POST /classes/{id}/graduations", graduationh.Create)
	mux.HandleFunc("GET /classes/{id}/graduations", graduationh.List)
	mux.HandleFunc("POST /exams", examh.CreateExam)
	mux.HandleFunc("GET /exams", examh.ListExams)
	mux.HandleFunc("GET /exams/{id}", examh.GetExam)
	mux.HandleFunc("PUT /exams/{id}", examh.UpdateExam)
	mux.HandleFunc("PATCH /exams/{id}", examh.UpdateExam)
	mux.HandleFunc("GET /exams/{id}/submissions", examh.ListExamSubmissions)
	mux.HandleFunc("POST /exams/{id}/submissions", examh.CreateExamSubmission)
	mux.HandleFunc("GET /exams/{id}/grades", examh.ListExamGrades)
	mux.HandleFunc("POST /exams/{id}/grades", examh.CreateExamGrade)
	mux.HandleFunc("GET /learners/{learnerSlug}/entitlements", examh.ListLearnerEntitlements)
	mux.HandleFunc("GET /learners/{learnerSlug}/entitlements/history", examh.ListLearnerEntitlementHistory)
	mux.HandleFunc("GET /entitlements", examh.ListEntitlements)
	mux.HandleFunc("POST /entitlements/{id}/revoke", examh.RevokeEntitlement)
	return &testEnv{mux: mux, classes: classes, learners: learners, enrollments: enrollments, artifacts: artifacts, artifacth: artifacth}
}

// setupMux 保留原有入口，返回完整测试 mux。
func setupMux(t *testing.T) *http.ServeMux {
	t.Helper()
	return newTestEnv(t).mux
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

// assertError 校验统一错误体 {"error":{"code","message"}}：状态码、稳定错误码与非空 message，
// 并确认不再出现顶层 status。
func assertError(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantCode string) string {
	t.Helper()
	assertStatus(t, w, wantStatus)
	body := assertJSON(t, w)
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("error body = %s, want nested error object", w.Body.String())
	}
	if errObj["code"] != wantCode {
		t.Fatalf("error code = %v, want %q; body = %s", errObj["code"], wantCode, w.Body.String())
	}
	message, ok := errObj["message"].(string)
	if !ok || message == "" {
		t.Fatalf("error message missing: %s", w.Body.String())
	}
	if _, extra := body["status"]; extra {
		t.Fatalf("top-level status must be removed: %s", w.Body.String())
	}
	return message
}

func createLearner(t *testing.T, mux *http.ServeMux, id string) {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"name":"学员 %s"}`, id, id)
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", body), 201)
}

func createClass(t *testing.T, mux *http.ServeMux, id string) {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"name":"班级 %s","status":"recruiting"}`, id, id)
	assertStatus(t, adminRequest(t, mux, "POST", "/classes", body), 201)
}

// --- Learner ---

func TestLearnerHandler_ReadWrite(t *testing.T) {
	mux := setupMux(t)

	w := request(t, mux, "GET", "/learners", "")
	assertStatus(t, w, 200)
	assertJSONArray(t, w)

	body := `{"id":"learner-1","name":"张三","badge":"1 个游戏","bio":"2026 秋季班","note":"内部备注","user_id":"user-123"}`
	assertError(t, request(t, mux, "POST", "/learners", body), 401, "authorization_required")
	assertError(t, authRequest(t, mux, "POST", "/learners", "user-token", body), 403, "admin_required")

	w = adminRequest(t, mux, "POST", "/learners", body)
	assertStatus(t, w, 201)
	l := assertJSON(t, w)
	if l["id"] != "learner-1" || l["name"] != "张三" || l["badge"] != "1 个游戏" || l["bio"] != "2026 秋季班" || l["note"] != "内部备注" || l["user_id"] != "user-123" {
		t.Fatalf("Create = %v", l)
	}
	assertError(t, adminRequest(t, mux, "POST", "/learners", body), 409, "learner_already_exists")
	assertError(t, adminRequest(t, mux, "POST", "/learners", `{invalid`), 400, "invalid_body")

	// 匿名公开读按投影裁剪：不含 user_id 与内部备注 note，且声明 Vary。
	w = request(t, mux, "GET", "/learners/learner-1", "")
	assertStatus(t, w, 200)
	if got := w.Header().Get("Vary"); got != "Authorization" {
		t.Fatalf("Vary = %q, want Authorization", got)
	}
	pub := assertJSON(t, w)
	if pub["id"] != "learner-1" || pub["name"] != "张三" || pub["badge"] != "1 个游戏" || pub["bio"] != "2026 秋季班" {
		t.Fatalf("public projection = %v", pub)
	}
	for _, hidden := range []string{"user_id", "note"} {
		if _, leaked := pub[hidden]; leaked {
			t.Fatalf("public projection leaked %s: %v", hidden, pub)
		}
	}

	// 管理员读全量
	w = adminRequest(t, mux, "GET", "/learners/learner-1", "")
	assertStatus(t, w, 200)
	full := assertJSON(t, w)
	if full["user_id"] != "user-123" || full["note"] != "内部备注" {
		t.Fatalf("admin projection = %v", full)
	}

	assertError(t, request(t, mux, "GET", "/learners/nonexistent", ""), 404, "learner_not_found")

	assertError(t, authRequest(t, mux, "PUT", "/learners/learner-1", "user-token", `{"name":"x"}`), 403, "admin_required")
	w = adminRequest(t, mux, "PUT", "/learners/learner-1", `{"name":"张三丰"}`)
	assertStatus(t, w, 200)
	l = assertJSON(t, w)
	if l["name"] != "张三丰" || l["user_id"] != "user-123" || l["note"] != "内部备注" {
		t.Fatalf("Update = %v", l)
	}

	w = adminRequest(t, mux, "PATCH", "/learners/learner-1", `{"badge":"2 个游戏"}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["badge"]; got != "2 个游戏" {
		t.Fatalf("PATCH badge = %v", got)
	}
	assertError(t, adminRequest(t, mux, "PUT", "/learners/nonexistent", `{"name":"x"}`), 404, "learner_not_found")

	assertError(t, request(t, mux, "DELETE", "/learners/learner-1", ""), 401, "authorization_required")
	assertStatus(t, adminRequest(t, mux, "DELETE", "/learners/learner-1", ""), 204)
	assertError(t, adminRequest(t, mux, "DELETE", "/learners/nonexistent", ""), 404, "learner_not_found")
}

func TestLearnerHandler_UserIDConflict(t *testing.T) {
	mux := setupMux(t)

	body1 := `{"id":"learner-1","name":"张三","user_id":"user-123"}`
	body2 := `{"id":"learner-2","name":"李四","user_id":"user-123"}`
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", body1), 201)
	assertError(t, adminRequest(t, mux, "POST", "/learners", body2), 409, "learner_user_id_conflict")

	// 无 user_id 的学习者可以后绑定；已被占用的 user_id 不允许再绑定
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", `{"id":"learner-3","name":"王五"}`), 201)
	assertError(t, adminRequest(t, mux, "PATCH", "/learners/learner-3", `{"user_id":"user-123"}`), 409, "learner_user_id_conflict")
	assertStatus(t, adminRequest(t, mux, "PATCH", "/learners/learner-3", `{"user_id":"user-999"}`), 200)
	// 更新自己保持原 user_id 不算冲突
	assertStatus(t, adminRequest(t, mux, "PATCH", "/learners/learner-1", `{"name":"张三丰","user_id":"user-123"}`), 200)
}

// --- LearnArtifact ---

// TestArtifactHandler_ClassAdminUpdate：本班班级管理员可更新本班作品（关联/解除作业），
// 不得改到别班、不得动别班作品，建档与删除仍只归平台管理员。
func TestArtifactHandler_ClassAdminUpdate(t *testing.T) {
	mux := setupMux(t)
	createClass(t, mux, "ai-programming-1")
	createClass(t, mux, "ai-creative-1")
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", `{"id":"l-adm","name":"班级管理员","user_id":"user-sub"}`), 201)
	assertStatus(t, adminRequest(t, mux, "POST", "/learners", `{"id":"l-other","name":"别的学员"}`), 201)
	own := `{"id":"art-own","learner_id":"l-adm","class_id":"ai-programming-1","title":"本班作品","note":"说明","state":"已完成","url":"https://example.com/own"}`
	other := `{"id":"art-other","learner_id":"l-other","class_id":"ai-creative-1","title":"别班作品","note":"说明","state":"已完成","url":"https://example.com/other"}`
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", own), 201)
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", other), 201)
	assertStatus(t, adminRequest(t, mux, "POST", "/classes/ai-programming-1/admins", `{"learner_id":"l-adm"}`), 201)

	// 本班班级管理员可把本班作品关联到作业，再解除
	w := authRequest(t, mux, "PUT", "/artifacts/art-own", "user-token", `{"id":"art-own","learner_id":"l-adm","class_id":"ai-programming-1","title":"本班作品","note":"说明","state":"已完成","url":"https://example.com/own","assignment_id":"asn-1"}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["assignment_id"]; got != "asn-1" {
		t.Fatalf("assignment_id = %v, want asn-1", got)
	}
	w = authRequest(t, mux, "PATCH", "/artifacts/art-own", "user-token", `{"assignment_id":""}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["assignment_id"]; got != nil && got != "" {
		t.Fatalf("assignment_id after detach = %v", got)
	}

	// 不得把作品改到别的班；不得动别班作品
	assertError(t, authRequest(t, mux, "PATCH", "/artifacts/art-own", "user-token", `{"class_id":"ai-creative-1"}`), 403, "class_forbidden")
	assertError(t, authRequest(t, mux, "PUT", "/artifacts/art-other", "user-token", `{"title":"越权"}`), 403, "class_forbidden")

	// 建档与删除仍只归平台管理员
	assertError(t, authRequest(t, mux, "POST", "/artifacts", "user-token", `{"id":"art-new","learner_id":"l-adm","class_id":"ai-programming-1","title":"x","note":"y","state":"已完成","url":"https://example.com/x"}`), 403, "admin_required")
	assertError(t, authRequest(t, mux, "DELETE", "/artifacts/art-own", "user-token", ""), 403, "admin_required")
}

const artifactBody = `{
  "id": "artifact-1",
  "learner_id": "learner-1",
  "class_id": "ai-programming-1",
  "class_name": "AI编程班",
  "title": "滁州夜市 · 串串摊（复刻版）",
  "note": "照官方版复刻上线。",
  "state": "已完成",
  "url": "https://example.com/works/chuanchuan",
  "action": "打开作品 →",
  "artifact_refs": ["office-1", "office-1", "office-2"]
}`

func TestArtifactHandler_CRUDAndFilters(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "learner-1")
	createLearner(t, mux, "learner-2")
	createClass(t, mux, "ai-programming-1")
	createClass(t, mux, "ai-creative-1")

	w := request(t, mux, "GET", "/artifacts", "")
	assertStatus(t, w, 200)
	assertJSONArray(t, w)

	assertError(t, request(t, mux, "POST", "/artifacts", artifactBody), 401, "authorization_required")
	assertError(t, authRequest(t, mux, "POST", "/artifacts", "user-token", artifactBody), 403, "admin_required")

	w = adminRequest(t, mux, "POST", "/artifacts", artifactBody)
	assertStatus(t, w, 201)
	a := assertJSON(t, w)
	if a["id"] != "artifact-1" || a["class_name"] != "AI编程班" || a["state"] != "已完成" {
		t.Fatalf("Create = %v", a)
	}
	refs, ok := a["artifact_refs"].([]any)
	if !ok || len(refs) != 2 || refs[0] != "office-1" || refs[1] != "office-2" {
		t.Fatalf("artifact_refs dedupe = %v", a["artifact_refs"])
	}
	assertError(t, adminRequest(t, mux, "POST", "/artifacts", artifactBody), 409, "artifact_already_exists")
	assertError(t, adminRequest(t, mux, "POST", "/artifacts", `{"id":"bad"}`), 400, "learner_id_required")

	// 引用校验与空引用校验
	missingLearner := strings.Replace(artifactBody, `"id": "artifact-1"`, `"id": "artifact-x"`, 1)
	missingLearner = strings.Replace(missingLearner, `"learner-1"`, `"ghost-learner"`, 1)
	assertError(t, adminRequest(t, mux, "POST", "/artifacts", missingLearner), 400, "artifact_learner_not_found")
	missingClass := strings.Replace(artifactBody, `"id": "artifact-1"`, `"id": "artifact-y"`, 1)
	missingClass = strings.Replace(missingClass, `"ai-programming-1"`, `"ghost-class"`, 1)
	assertError(t, adminRequest(t, mux, "POST", "/artifacts", missingClass), 400, "artifact_class_not_found")
	emptyRef := strings.Replace(artifactBody, `["office-1", "office-1", "office-2"]`, `["office-1", "  "]`, 1)
	assertError(t, adminRequest(t, mux, "POST", "/artifacts", emptyRef), 400, "invalid_artifact_ref")

	second := strings.Replace(artifactBody, `"id": "artifact-1"`, `"id": "artifact-2"`, 1)
	second = strings.Replace(second, `"AI编程班"`, `"AI创意班"`, 1)
	second = strings.Replace(second, `"learner-1"`, `"learner-2"`, 1)
	second = strings.Replace(second, `"ai-programming-1"`, `"ai-creative-1"`, 1)
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", second), 201)

	// 匿名列表按公开投影裁剪：不含 artifact_refs
	w = request(t, mux, "GET", "/artifacts", "")
	assertStatus(t, w, 200)
	if got := w.Header().Get("Vary"); got != "Authorization" {
		t.Fatalf("Vary = %q, want Authorization", got)
	}
	rows := assertJSONArray(t, w)
	if len(rows) != 2 {
		t.Fatalf("GET /artifacts = %v", rows)
	}
	for _, row := range rows {
		if _, leaked := row.(map[string]any)["artifact_refs"]; leaked {
			t.Fatalf("public artifact leaked artifact_refs: %v", row)
		}
	}
	w = adminRequest(t, mux, "GET", "/artifacts", "")
	if rows := assertJSONArray(t, w); len(rows) != 2 {
		t.Fatalf("admin GET /artifacts = %v", rows)
	} else if _, ok := rows[0].(map[string]any)["artifact_refs"].([]any); !ok {
		t.Fatalf("admin artifact should include artifact_refs: %v", rows[0])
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

	w = request(t, mux, "GET", "/artifacts/artifact-1", "")
	assertStatus(t, w, 200)
	if _, leaked := assertJSON(t, w)["artifact_refs"]; leaked {
		t.Fatalf("public artifact detail leaked artifact_refs")
	}
	assertError(t, request(t, mux, "GET", "/artifacts/missing", ""), 404, "artifact_not_found")

	assertError(t, authRequest(t, mux, "PUT", "/artifacts/artifact-1", "user-token", `{"state":"进行中"}`), 403, "class_forbidden")
	w = adminRequest(t, mux, "PUT", "/artifacts/artifact-1", `{"state":"进行中"}`)
	assertStatus(t, w, 200)
	a = assertJSON(t, w)
	if a["state"] != "进行中" || a["title"] != "滁州夜市 · 串串摊（复刻版）" {
		t.Fatalf("Update = %v", a)
	}
	w = adminRequest(t, mux, "PATCH", "/artifacts/artifact-1", `{"note":"补丁说明"}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["note"]; got != "补丁说明" {
		t.Fatalf("PATCH note = %v", got)
	}
	assertError(t, adminRequest(t, mux, "PUT", "/artifacts/missing", `{"state":"进行中"}`), 404, "artifact_not_found")

	assertError(t, request(t, mux, "DELETE", "/artifacts/artifact-1", ""), 401, "authorization_required")
	assertStatus(t, adminRequest(t, mux, "DELETE", "/artifacts/artifact-1", ""), 204)
	assertError(t, adminRequest(t, mux, "DELETE", "/artifacts/missing", ""), 404, "artifact_not_found")
}

// TestDeleteGuards 班级与学习者在存在依赖时拒绝删除，解除依赖后可删。
func TestDeleteGuards(t *testing.T) {
	env := newTestEnv(t)
	mux := env.mux
	createClass(t, mux, "c-1")
	createLearner(t, mux, "learner-1")

	// 有学籍的班级不可删除
	if _, _, err := env.enrollments.Enroll(domain.Enrollment{ClassID: "c-1", LearnerID: "learner-1", Username: "u"}); err != nil {
		t.Fatalf("seed enrollment: %v", err)
	}
	msg := assertError(t, adminRequest(t, mux, "DELETE", "/classes/c-1", ""), 409, "resource_in_use")
	if !strings.Contains(msg, "1 enrollments") {
		t.Fatalf("class in use message = %q", msg)
	}

	// 有作品引用的班级与学习者不可删除
	artifact := `{"id":"art-1","learner_id":"learner-1","class_id":"c-1","title":"作品","note":"说明","state":"已完成","url":"https://example.com/1"}`
	assertStatus(t, adminRequest(t, mux, "POST", "/artifacts", artifact), 201)
	assertError(t, adminRequest(t, mux, "DELETE", "/classes/c-1", ""), 409, "resource_in_use")
	assertError(t, adminRequest(t, mux, "DELETE", "/learners/learner-1", ""), 409, "resource_in_use")

	// 删除作品后班级仍被学籍引用不可删、learner 也被学籍引用不可删
	assertStatus(t, adminRequest(t, mux, "DELETE", "/artifacts/art-1", ""), 204)
	assertError(t, adminRequest(t, mux, "DELETE", "/classes/c-1", ""), 409, "resource_in_use")
	assertError(t, adminRequest(t, mux, "DELETE", "/learners/learner-1", ""), 409, "resource_in_use")

	// 无依赖班级可删；有报名的班级仍不可删
	createClass(t, mux, "c-2")
	assertStatus(t, adminRequest(t, mux, "DELETE", "/classes/c-2", ""), 204)
}
