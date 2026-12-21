package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

var testUsers = map[string]identity.User{
	"admin-token": {Sub: "admin-sub", Username: "admin", Role: "admin"},
	"user-token":  {Sub: "user-sub", Username: "alice"},
	"user2-token": {Sub: "user2-sub", Username: "bob"},
}

// newTestAuth 启动模拟身份云 /userinfo，按 Bearer token 返回固定用户。
func newTestAuth(t *testing.T) *identity.Client {
	t.Helper()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, ok := testUsers[token]
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(user)
	}))
	t.Cleanup(up.Close)
	return identity.New(up.URL)
}

func authRequest(t *testing.T, mux *http.ServeMux, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func setupClassEnrollmentMux(t *testing.T) (*http.ServeMux, *store.ClassStore) {
	t.Helper()
	mux, classStore, _ := setupEnrollmentStores(t)
	return mux, classStore
}

// setupEnrollmentStores 同 setupClassEnrollmentMux，另把仓储暴露给需要直接造数据的用例。
func setupEnrollmentStores(t *testing.T) (*http.ServeMux, *store.ClassStore, *store.EnrollmentStore) {
	t.Helper()
	auth := newTestAuth(t)
	classStore := store.NewClassStore()
	learnerStore := store.NewLearnerStore()
	enrollmentStore := store.NewEnrollmentStore()
	progressStore := store.NewProgressStore()
	classh := NewClassHandler(classStore, auth)
	enrollh := NewEnrollmentHandler(classStore, learnerStore, enrollmentStore, progressStore, auth)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /classes", classh.List)
	mux.HandleFunc("POST /classes", classh.Create)
	mux.HandleFunc("GET /classes/{id}", classh.Get)
	mux.HandleFunc("PUT /classes/{id}", classh.Update)
	mux.HandleFunc("DELETE /classes/{id}", classh.Delete)
	mux.HandleFunc("POST /classes/{id}/enrollments", enrollh.Enroll)
	mux.HandleFunc("GET /enrollments", enrollh.List)
	mux.HandleFunc("POST /admin/enrollments", enrollh.AdminImport)
	mux.HandleFunc("POST /enrollments/{enrollmentId}/progress", enrollh.RecordProgress)
	mux.HandleFunc("GET /enrollments/{enrollmentId}/progress", enrollh.LessonProgress)
	return mux, classStore, enrollmentStore
}

func TestClassHandler_PublicRead(t *testing.T) {
	mux, _ := setupClassEnrollmentMux(t)
	w := authRequest(t, mux, "GET", "/classes", "", "")
	assertStatus(t, w, 200)
	if rows := assertJSONArray(t, w); len(rows) != 0 {
		t.Fatalf("GET /classes = %v, want []", rows)
	}
	w = authRequest(t, mux, "GET", "/classes/missing", "", "")
	assertStatus(t, w, 404)
}

func TestClassHandler_AdminWriteAndTransitions(t *testing.T) {
	mux, _ := setupClassEnrollmentMux(t)
	body := `{"id":"demo-1","course":"demo","name":"首期","status":"recruiting","quota":"免费 3~5 名"}`

	assertStatus(t, authRequest(t, mux, "POST", "/classes", "", body), 401)
	assertStatus(t, authRequest(t, mux, "POST", "/classes", "user-token", body), 403)

	w := authRequest(t, mux, "POST", "/classes", "admin-token", body)
	assertStatus(t, w, 201)
	created := assertJSON(t, w)
	if created["id"] != "demo-1" || created["status"] != "recruiting" || created["created_at"] == "" {
		t.Fatalf("created = %v", created)
	}
	assertStatus(t, authRequest(t, mux, "POST", "/classes", "admin-token", body), 409)

	w = authRequest(t, mux, "GET", "/classes", "", "")
	assertStatus(t, w, 200)
	if rows := assertJSONArray(t, w); len(rows) != 1 {
		t.Fatalf("GET /classes = %v", rows)
	}

	w = authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"name":"首期（改）"}`)
	assertStatus(t, w, 200)
	updated := assertJSON(t, w)
	if updated["name"] != "首期（改）" || updated["status"] != "recruiting" || updated["quota"] != "免费 3~5 名" {
		t.Fatalf("partial update = %v", updated)
	}

	w = authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"status":"closed"}`)
	assertStatus(t, w, 409)
	conflict := assertJSON(t, w)
	if conflict["status"] != "recruiting" {
		t.Fatalf("skip conflict = %v", conflict)
	}

	w = authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"status":"running"}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["status"]; got != "running" {
		t.Fatalf("status = %v, want running", got)
	}

	w = authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"status":"recruiting"}`)
	assertStatus(t, w, 409)
	if got := assertJSON(t, w)["status"]; got != "running" {
		t.Fatalf("regression conflict = %v", assertJSON(t, w))
	}

	assertStatus(t, authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"status":"paused"}`), 400)
	assertStatus(t, authRequest(t, mux, "PUT", "/classes/demo-1", "admin-token", `{"course":""}`), 400)
	assertStatus(t, authRequest(t, mux, "PUT", "/classes/missing", "admin-token", `{"name":"x"}`), 404)
	assertStatus(t, authRequest(t, mux, "PUT", "/classes/demo-1", "user-token", `{"name":"x"}`), 403)

	assertStatus(t, authRequest(t, mux, "DELETE", "/classes/demo-1", "user-token", ""), 403)
	assertStatus(t, authRequest(t, mux, "DELETE", "/classes/demo-1", "admin-token", ""), 204)
	assertStatus(t, authRequest(t, mux, "DELETE", "/classes/demo-1", "admin-token", ""), 404)
}

func TestClassHandler_DisplayProjection(t *testing.T) {
	mux, _ := setupClassEnrollmentMux(t)
	body := `{"id":"demo-display","course":"demo-code","name":"首期","status":"recruiting","signup":{"label":"发邮件报名","href":"mailto:class@example.com"},"note":"班级备注","sections":[{"label":"安排","items":["第 1 周","第 2 周"]}]}`
	w := authRequest(t, mux, "POST", "/classes", "admin-token", body)
	assertStatus(t, w, 201)
	created := assertJSON(t, w)
	signup, ok := created["signup"].(map[string]any)
	if !ok || signup["label"] != "发邮件报名" || signup["href"] != "mailto:class@example.com" {
		t.Fatalf("created signup = %v", created["signup"])
	}
	if created["note"] != "班级备注" {
		t.Fatalf("created note = %v", created["note"])
	}
	sections, ok := created["sections"].([]any)
	if !ok || len(sections) != 1 || sections[0].(map[string]any)["label"] != "安排" {
		t.Fatalf("created sections = %v", created["sections"])
	}

	// 展示投影可局部更新
	w = authRequest(t, mux, "PUT", "/classes/demo-display", "admin-token", `{"note":"改后备注","signup":{"label":"群内报名","href":"https://example.com/apply"},"sections":[{"label":"安排","items":["第 1 周"]}]}`)
	assertStatus(t, w, 200)
	updated := assertJSON(t, w)
	signup, _ = updated["signup"].(map[string]any)
	if updated["note"] != "改后备注" || signup["label"] != "群内报名" {
		t.Fatalf("updated display = %v", updated)
	}
	sections, _ = updated["sections"].([]any)
	if len(sections) != 1 || len(sections[0].(map[string]any)["items"].([]any)) != 1 {
		t.Fatalf("updated sections = %v", updated["sections"])
	}

	// 空串 / 空对象 / 空数组清空展示投影
	w = authRequest(t, mux, "PUT", "/classes/demo-display", "admin-token", `{"note":"","signup":{},"sections":[]}`)
	assertStatus(t, w, 200)
	cleared := assertJSON(t, w)
	for _, key := range []string{"signup", "note", "sections"} {
		if _, exists := cleared[key]; exists {
			t.Fatalf("%s 应已清空: %v", key, cleared)
		}
	}
	if cleared["status"] != "recruiting" {
		t.Fatalf("未被 patch 的字段应保持原值: %v", cleared)
	}
}

func TestEnrollmentHandler_EnrollAndList(t *testing.T) {
	mux, classStore := setupClassEnrollmentMux(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-recruiting", Course: "demo", Name: "招生班", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatal(err)
	}
	if _, err := classStore.Create(&domain.Class{ID: "c-running", Course: "demo", Name: "进行班", Status: domain.ClassStatusRunning}); err != nil {
		t.Fatal(err)
	}

	assertStatus(t, authRequest(t, mux, "POST", "/classes/c-recruiting/enrollments", "", ""), 401)
	w := authRequest(t, mux, "POST", "/classes/c-recruiting/enrollments", "user-token", "")
	assertStatus(t, w, 201)
	first := assertJSON(t, w)
	if first["created"] != true {
		t.Fatalf("first enroll = %v", first)
	}
	enrollment := first["enrollment"].(map[string]any)
	learnerID := enrollment["learner_id"].(string)
	if learnerID == "" || enrollment["username"] != "alice" || enrollment["class_id"] != "c-recruiting" {
		t.Fatalf("enrollment = %v", enrollment)
	}

	w = authRequest(t, mux, "POST", "/classes/c-recruiting/enrollments", "user-token", "")
	assertStatus(t, w, 200)
	second := assertJSON(t, w)
	if second["created"] != false || second["enrollment"].(map[string]any)["learner_id"] != learnerID {
		t.Fatalf("repeat enroll = %v", second)
	}

	assertStatus(t, authRequest(t, mux, "POST", "/classes/c-recruiting/enrollments", "user2-token", ""), 201)

	w = authRequest(t, mux, "POST", "/classes/c-running/enrollments", "user-token", "")
	assertStatus(t, w, 409)
	if got := assertJSON(t, w)["status"]; got != "running" {
		t.Fatalf("closed class conflict = %v", assertJSON(t, w))
	}
	assertStatus(t, authRequest(t, mux, "POST", "/classes/missing/enrollments", "user-token", ""), 404)

	w = authRequest(t, mux, "GET", "/enrollments", "user-token", "")
	assertStatus(t, w, 200)
	own := assertJSON(t, w)
	if rows := own["enrollments"].([]any); len(rows) != 1 {
		t.Fatalf("own enrollments = %v", own)
	}
	if _, ok := own["counts"]; ok {
		t.Fatalf("own enrollments should not include counts: %v", own)
	}

	w = authRequest(t, mux, "GET", "/enrollments", "admin-token", "")
	assertStatus(t, w, 200)
	admin := assertJSON(t, w)
	if rows := admin["enrollments"].([]any); len(rows) != 2 {
		t.Fatalf("admin enrollments = %v", admin)
	}
	counts := admin["counts"].(map[string]any)
	if counts["c-recruiting"] != float64(2) {
		t.Fatalf("counts = %v", counts)
	}

	w = authRequest(t, mux, "GET", "/enrollments?class_id=c-running", "admin-token", "")
	assertStatus(t, w, 200)
	filtered := assertJSON(t, w)
	if rows := filtered["enrollments"].([]any); len(rows) != 0 {
		t.Fatalf("filtered enrollments = %v", filtered)
	}
	if got := filtered["counts"].(map[string]any)["c-recruiting"]; got != float64(2) {
		t.Fatalf("counts after filter = %v", filtered)
	}
}

func TestEnrollmentHandler_AdminImport(t *testing.T) {
	mux, classStore := setupClassEnrollmentMux(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-running", Course: "demo", Name: "进行班", Status: domain.ClassStatusRunning}); err != nil {
		t.Fatal(err)
	}
	body := `{"class_id":"c-running","user_id":"legacy-sub","username":"legacy"}`

	assertStatus(t, authRequest(t, mux, "POST", "/admin/enrollments", "", body), 401)
	assertStatus(t, authRequest(t, mux, "POST", "/admin/enrollments", "user-token", body), 403)
	assertStatus(t, authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", `{"class_id":"missing","user_id":"legacy-sub"}`), 404)
	assertStatus(t, authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", `{"class_id":"c-running"}`), 400)

	w := authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", body)
	assertStatus(t, w, 201)
	first := assertJSON(t, w)
	if first["created"] != true || first["enrollment"].(map[string]any)["username"] != "legacy" {
		t.Fatalf("import = %v", first)
	}
	w = authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", body)
	assertStatus(t, w, 200)
	second := assertJSON(t, w)
	if second["created"] != false || second["enrollment"].(map[string]any)["learner_id"] != first["enrollment"].(map[string]any)["learner_id"] {
		t.Fatalf("repeat import = %v", second)
	}

	// 按既有 learner_id 导入（无身份账号的学习者）：不新建学习者，未知 learner 404
	assertStatus(t, authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", `{"class_id":"c-running","learner_id":"missing-learner"}`), 404)
	byLearner := `{"class_id":"c-running","learner_id":"` + first["enrollment"].(map[string]any)["learner_id"].(string) + `","username":"legacy"}`
	w = authRequest(t, mux, "POST", "/admin/enrollments", "admin-token", byLearner)
	assertStatus(t, w, 200)
	third := assertJSON(t, w)
	if third["created"] != false {
		t.Fatalf("learner_id import = %v", third)
	}
}
