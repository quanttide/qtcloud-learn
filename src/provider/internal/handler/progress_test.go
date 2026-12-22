package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// enrollAlice 建一个招生中的班级并让 alice 报名，返回 alice 的报名标识。
func enrollAlice(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	w := authRequest(t, mux, "POST", "/classes/c-progress/enrollments", "user-token", "")
	assertStatus(t, w, http.StatusCreated)
	row, ok := assertJSON(t, w)["enrollment"].(map[string]any)
	if !ok {
		t.Fatalf("enroll response = %s", w.Body.String())
	}
	id, _ := row["id"].(string)
	if id == "" {
		t.Fatalf("enrollment id missing: %v", row)
	}
	return id
}

func progressLessons(t *testing.T, w *httptest.ResponseRecorder) []string {
	t.Helper()
	body := assertJSON(t, w)
	rows, ok := body["lessons"].([]any)
	if !ok {
		t.Fatalf("lessons missing: %s", w.Body.String())
	}
	slugs := make([]string, 0, len(rows))
	for _, row := range rows {
		slugs = append(slugs, row.(string))
	}
	return slugs
}

func TestEnrollmentProgress_OwnWriteAndRead(t *testing.T) {
	mux, classStore, _ := setupEnrollmentStores(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-progress", Course: "demo", Name: "进度班", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatal(err)
	}
	id := enrollAlice(t, mux)
	path := "/enrollments/" + id + "/progress"

	// 未带 token 一律 401
	assertError(t, authRequest(t, mux, "POST", path, "", `{"lesson_slug":"lesson-1"}`), 401, "authorization_required")
	assertError(t, authRequest(t, mux, "GET", path, "", ""), 401, "authorization_required")

	// 第一条：显式 done → 201
	w := authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-2","status":"done"}`)
	assertStatus(t, w, http.StatusCreated)
	created := assertJSON(t, w)
	if created["created"] != true || created["status"] != "done" || created["lesson_slug"] != "lesson-2" || created["enrollment_id"] != id {
		t.Fatalf("done response = %v", created)
	}

	// 第二条：status 缺省按 done → 201
	w = authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-1"}`)
	assertStatus(t, w, http.StatusCreated)
	if got := assertJSON(t, w)["status"]; got != "done" {
		t.Fatalf("default status = %v, want done", got)
	}

	// 回读：按写入先后（lesson-2 先写、lesson-1 后写）
	w = authRequest(t, mux, "GET", path, "user-token", "")
	assertStatus(t, w, http.StatusOK)
	body := assertJSON(t, w)
	if body["enrollment_id"] != id {
		t.Fatalf("GET progress = %v", body)
	}
	slugs := progressLessons(t, w)
	if len(slugs) != 2 || slugs[0] != "lesson-2" || slugs[1] != "lesson-1" {
		t.Fatalf("lessons = %v, want [lesson-2 lesson-1]", slugs)
	}

	// 重复写入幂等：200 + created=false，列表不变
	w = authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-2","status":"done"}`)
	assertStatus(t, w, http.StatusOK)
	repeat := assertJSON(t, w)
	if repeat["created"] != false {
		t.Fatalf("repeat write = %v, want created=false", repeat)
	}
	w = authRequest(t, mux, "GET", path, "user-token", "")
	if slugs := progressLessons(t, w); len(slugs) != 2 {
		t.Fatalf("after repeat lessons = %v, want 2 条", slugs)
	}

	// undo：撤销后不再出现在列表，重复撤销也幂等
	w = authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-2","status":"undo"}`)
	assertStatus(t, w, http.StatusOK)
	undo := assertJSON(t, w)
	if undo["removed"] != true || undo["status"] != "undo" || undo["lesson_slug"] != "lesson-2" || undo["enrollment_id"] != id {
		t.Fatalf("undo response = %v", undo)
	}
	w = authRequest(t, mux, "GET", path, "user-token", "")
	if slugs := progressLessons(t, w); len(slugs) != 1 || slugs[0] != "lesson-1" {
		t.Fatalf("after undo lessons = %v, want [lesson-1]", slugs)
	}
	w = authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-2","status":"undo"}`)
	assertStatus(t, w, http.StatusOK)
	if got := assertJSON(t, w)["removed"]; got != false {
		t.Fatalf("repeat undo removed = %v, want false", got)
	}

	// 撤销的课时可以再次标记完成，重新出现的序号排在最后
	w = authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-2"}`)
	assertStatus(t, w, http.StatusCreated)
	w = authRequest(t, mux, "GET", path, "user-token", "")
	if slugs := progressLessons(t, w); len(slugs) != 2 || slugs[1] != "lesson-2" {
		t.Fatalf("re-mark lessons = %v, want [lesson-1 lesson-2]", slugs)
	}
}

func TestEnrollmentProgress_OtherLearnerForbidden(t *testing.T) {
	mux, classStore, _ := setupEnrollmentStores(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-progress", Course: "demo", Name: "进度班", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatal(err)
	}
	id := enrollAlice(t, mux)
	path := "/enrollments/" + id + "/progress"

	// alice 可以先写自己的
	assertStatus(t, authRequest(t, mux, "POST", path, "user-token", `{"lesson_slug":"lesson-1"}`), http.StatusCreated)

	// bob 读写 alice 的报名都 403；管理员同样不是报名本人
	assertError(t, authRequest(t, mux, "POST", path, "user2-token", `{"lesson_slug":"lesson-9"}`), 403, "not_enrollment_owner")
	assertError(t, authRequest(t, mux, "GET", path, "user2-token", ""), 403, "not_enrollment_owner")
	assertError(t, authRequest(t, mux, "POST", path, "admin-token", `{"lesson_slug":"lesson-9"}`), 403, "not_enrollment_owner")
	assertError(t, authRequest(t, mux, "GET", path, "admin-token", ""), 403, "not_enrollment_owner")

	// 越权写入不落库：alice 回读仍只有自己的课时
	w := authRequest(t, mux, "GET", path, "user-token", "")
	if slugs := progressLessons(t, w); len(slugs) != 1 || slugs[0] != "lesson-1" {
		t.Fatalf("lessons after forbidden write = %v", slugs)
	}
}

func TestEnrollmentProgress_NotFound(t *testing.T) {
	mux, classStore, _ := setupEnrollmentStores(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-progress", Course: "demo", Name: "进度班", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatal(err)
	}
	id := enrollAlice(t, mux)

	for _, missing := range []string{
		"/enrollments/nope:lea-404/progress",       // 班级与学习者都不存在
		"/enrollments/c-progress:lea-404/progress", // 班级存在、学习者没报名
		"/enrollments/" + id + "-x/progress",       // 标识不带分隔符，无法解析
		"/enrollments/%3A/progress",                // 标识为空
	} {
		assertError(t, authRequest(t, mux, "POST", missing, "user-token", `{"lesson_slug":"lesson-1"}`), 404, "enrollment_not_found")
		assertError(t, authRequest(t, mux, "GET", missing, "user-token", ""), 404, "enrollment_not_found")
	}
}

func TestEnrollmentProgress_InvalidBody(t *testing.T) {
	mux, classStore, _ := setupEnrollmentStores(t)
	if _, err := classStore.Create(&domain.Class{ID: "c-progress", Course: "demo", Name: "进度班", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatal(err)
	}
	id := enrollAlice(t, mux)
	path := "/enrollments/" + id + "/progress"

	for _, tc := range []struct {
		body string
		code string
	}{
		{`{invalid`, "invalid_body"},
		{``, "invalid_body"},
		{`{}`, "lesson_slug_required"},                                         // 缺 lesson_slug
		{`{"lesson_slug":"  "}`, "lesson_slug_required"},                       // 空白 slug
		{`{"lesson_slug":"lesson-1","status":"x"}`, "invalid_progress_status"}, // 未知状态
		{`{"lesson_slug":"lesson-1","extra":1}`, "invalid_body"},               // 未知字段
		{`{"lessonSlug":"lesson-1"}`, "invalid_body"},                          // 旧字段名不再接受
	} {
		assertError(t, authRequest(t, mux, "POST", path, "user-token", tc.body), 400, tc.code)
	}

	// 非法请求不落库
	w := authRequest(t, mux, "GET", path, "user-token", "")
	if slugs := progressLessons(t, w); len(slugs) != 0 {
		t.Fatalf("lessons after invalid body = %v, want 空", slugs)
	}
}
