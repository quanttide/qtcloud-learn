package handler

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func seedExamEnv(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	if w := adminRequest(t, mux, http.MethodPost, "/classes", `{"id":"c1","name":"生产实习班","status":"running"}`); w.Code != http.StatusCreated {
		t.Fatalf("create class = %d: %s", w.Code, w.Body.String())
	}
	if w := adminRequest(t, mux, http.MethodPost, "/learners", `{"id":"l-stu","user_id":"user-sub","name":"Alice","slug":"alice"}`); w.Code != http.StatusCreated {
		t.Fatalf("create learner = %d: %s", w.Code, w.Body.String())
	}
	if w := adminRequest(t, mux, http.MethodPost, "/admin/enrollments", `{"class_id":"c1","learner_id":"l-stu","username":"alice"}`); w.Code != http.StatusCreated {
		t.Fatalf("enroll learner = %d: %s", w.Code, w.Body.String())
	}
}

func examWindowBody(t *testing.T, openOffset, closeOffset time.Duration) string {
	t.Helper()
	now := time.Now().UTC()
	open := now.Add(openOffset).Format(time.RFC3339)
	closeAt := now.Add(closeOffset).Format(time.RFC3339)
	return fmt.Sprintf(`{"open":"%s","close":"%s"}`, open, closeAt)
}

func createExam(t *testing.T, mux *http.ServeMux, classID, courseVersion string, attempts int, openOffset, closeOffset time.Duration, status string) string {
	t.Helper()
	body := fmt.Sprintf(`{"class_id":%q,"course_id":"course-1","course_version":%q,"lesson_ids":["lesson-1"],"attempts_limit":%d,"window":%s,"status":%q}`,
		classID, courseVersion, attempts, examWindowBody(t, openOffset, closeOffset), status)
	w := adminRequest(t, mux, http.MethodPost, "/exams", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("create exam = %d: %s", w.Code, w.Body.String())
	}
	return assertJSON(t, w)["id"].(string)
}

func TestExamHandler_AssignmentType(t *testing.T) {
	mux := setupMux(t)
	seedExamEnv(t, mux)

	w := adminRequest(t, mux, http.MethodPost, "/classes/c1/assignments", `{"title":"练习作业"}`)
	assertStatus(t, w, 201)
	if got := assertJSON(t, w)["type"]; got != "练习" {
		t.Fatalf("default assignment type = %v, want 练习", got)
	}
	w = adminRequest(t, mux, http.MethodPost, "/classes/c1/assignments", `{"title":"考试作业","type":"考试"}`)
	assertStatus(t, w, 201)
	examAsg := assertJSON(t, w)
	if examAsg["type"] != "考试" {
		t.Fatalf("exam assignment type = %v", examAsg["type"])
	}
	assertError(t, adminRequest(t, mux, http.MethodPost, "/classes/c1/assignments", `{"title":"坏作业","type":"其它"}`), 400, "invalid_assignment_type")

	id := examAsg["id"].(string)
	w = adminRequest(t, mux, http.MethodPut, "/assignments/"+id, `{"type":"练习"}`)
	assertStatus(t, w, 200)
	if got := assertJSON(t, w)["type"]; got != "练习" {
		t.Fatalf("updated assignment type = %v, want 练习", got)
	}
	assertError(t, adminRequest(t, mux, http.MethodPut, "/assignments/"+id, `{"type":"其它"}`), 400, "invalid_assignment_type")
}

func TestExamHandler_EntitlementHistoryAndRevoke(t *testing.T) {
	mux := setupMux(t)
	seedExamEnv(t, mux)

	exam1 := createExam(t, mux, "c1", "v1", 1, -time.Hour, time.Hour, "open")
	w := adminRequest(t, mux, http.MethodPost, "/exams/"+exam1+"/grades", `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true}],"conclusion":"passed"}`)
	assertStatus(t, w, 201)

	exam2 := createExam(t, mux, "c1", "v1", 1, -time.Hour, time.Hour, "open")
	w = adminRequest(t, mux, http.MethodPost, "/exams/"+exam2+"/grades", `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true}],"conclusion":"passed"}`)
	assertStatus(t, w, 201)

	w = request(t, mux, http.MethodGet, "/learners/alice/entitlements/history?course=course-1", "")
	assertStatus(t, w, 200)
	history := assertJSONArray(t, w)
	kinds := make([]string, 0, len(history))
	activeGrantID := ""
	for _, row := range history {
		e := row.(map[string]any)
		kind := e["kind"].(string)
		kinds = append(kinds, kind)
		if kind == "grant" {
			activeGrantID = e["id"].(string)
		}
		if e["at"] == "" || e["by"] != "admin" {
			t.Fatalf("event missing at/by: %v", e)
		}
	}
	if len(kinds) != 3 || kinds[0] != "grant" || kinds[1] != "supersede" || kinds[2] != "grant" {
		t.Fatalf("history kinds = %v, want grant/supersede/grant", kinds)
	}

	// reason 必填；非管理员不可撤回
	assertError(t, adminRequest(t, mux, http.MethodPost, "/entitlements/"+activeGrantID+"/revoke", `{"reason":"  "}`), 400, "reason_required")
	assertError(t, authRequest(t, mux, http.MethodPost, "/entitlements/"+activeGrantID+"/revoke", "user-token", `{"reason":"造假"}`), 403, "admin_required")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/entitlements/evt-missing/revoke", `{"reason":"造假"}`), 404, "entitlement_not_found")

	w = adminRequest(t, mux, http.MethodPost, "/entitlements/"+activeGrantID+"/revoke", `{"reason":"材料造假"}`)
	assertStatus(t, w, 200)
	revoked := assertJSON(t, w)
	if revoked["kind"] != "revoke" || revoked["reason"] != "材料造假" {
		t.Fatalf("revoke event = %v", revoked)
	}

	w = request(t, mux, http.MethodGet, "/entitlements?course=course-1", "")
	if rows := assertJSONArray(t, w); len(rows) != 0 {
		t.Fatalf("current entitlements after revoke = %v, want []", rows)
	}
	w = request(t, mux, http.MethodGet, "/learners/alice/entitlements/history?course=course-1", "")
	history = assertJSONArray(t, w)
	if len(history) != 4 || history[3].(map[string]any)["kind"] != "revoke" {
		t.Fatalf("history after revoke = %v", history)
	}
}

func TestExamHandler_MinimalLoop(t *testing.T) {
	mux := setupMux(t)
	seedExamEnv(t, mux)

	// 建考试（open，窗口内，attempts_limit=1）
	examID := createExam(t, mux, "c1", "v1", 1, -time.Hour, time.Hour, "open")

	// 四步提交，各记一轮，不覆盖
	steps := []string{"提案", "中期", "交付", "复盘"}
	for _, step := range steps {
		body := fmt.Sprintf(`{"step":%q,"payload":{"url":"https://example.com/%s","note":"ok"}}`, step, step)
		w := authRequest(t, mux, http.MethodPost, "/exams/"+examID+"/submissions", "user-token", body)
		assertStatus(t, w, 201)
		sub := assertJSON(t, w)
		if sub["step"] != step || sub["round"].(float64) != 1 {
			t.Fatalf("submission %s = %v", step, sub)
		}
	}
	// 同一 step 超过 attempts_limit -> 409
	w := authRequest(t, mux, http.MethodPost, "/exams/"+examID+"/submissions", "user-token", `{"step":"提案","payload":{"url":"https://example.com/again"}}`)
	assertError(t, w, 409, "exam_attempts_exhausted")

	// 有未过项时 conclusion=passed 被拒
	bad := `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true},{"criterion_id":"c2","passed":false}],"conclusion":"passed"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/exams/"+examID+"/grades", bad), 400, "invalid_exam_grade")

	// 逐条判定通过 -> 发资格
	pass := `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true},{"criterion_id":"c2","passed":true,"note":"完成"}],"conclusion":"passed"}`
	w = adminRequest(t, mux, http.MethodPost, "/exams/"+examID+"/grades", pass)
	assertStatus(t, w, 201)
	grade := assertJSON(t, w)
	if grade["conclusion"] != "passed" || grade["grader"] != "admin" {
		t.Fatalf("grade = %v", grade)
	}
	if hist, ok := grade["history"].([]any); !ok || len(hist) != 0 {
		t.Fatalf("first grade history = %v, want []", grade["history"])
	}

	w = request(t, mux, http.MethodGet, "/learners/alice/entitlements", "")
	assertStatus(t, w, 200)
	entitlements := assertJSONArray(t, w)
	if len(entitlements) != 1 {
		t.Fatalf("entitlements = %v, want 1", entitlements)
	}
	ent := entitlements[0].(map[string]any)
	if ent["learner_id"] != "l-stu" || ent["course_id"] != "course-1" || ent["exam_id"] != examID || ent["conclusion"] != "passed" {
		t.Fatalf("entitlement = %v", ent)
	}
	w = request(t, mux, http.MethodGet, "/entitlements?course=course-1", "")
	assertStatus(t, w, 200)
	if rows := assertJSONArray(t, w); len(rows) != 1 {
		t.Fatalf("course entitlements = %v, want 1", rows)
	}

	// 改判追加历史：第二次判定失败，history 增加一条
	fail := `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true},{"criterion_id":"c2","passed":false}],"conclusion":"failed"}`
	w = adminRequest(t, mux, http.MethodPost, "/exams/"+examID+"/grades", fail)
	assertStatus(t, w, 200)
	grade = assertJSON(t, w)
	if grade["conclusion"] != "failed" {
		t.Fatalf("regrade = %v", grade)
	}
	if hist, ok := grade["history"].([]any); !ok || len(hist) != 1 {
		t.Fatalf("regrade history = %v, want 1", grade["history"])
	}

	// 重考通过覆盖前一条资格
	exam2 := createExam(t, mux, "c1", "v1", 1, -time.Hour, time.Hour, "open")
	pass2 := `{"learner_id":"l-stu","checks":[{"criterion_id":"c1","passed":true}],"conclusion":"passed"}`
	w = adminRequest(t, mux, http.MethodPost, "/exams/"+exam2+"/grades", pass2)
	assertStatus(t, w, 201)
	w = request(t, mux, http.MethodGet, "/entitlements?course=course-1", "")
	assertStatus(t, w, 200)
	rows := assertJSONArray(t, w)
	if len(rows) != 1 {
		t.Fatalf("entitlement after retake = %v, want 1", rows)
	}
	if got := rows[0].(map[string]any)["exam_id"]; got != exam2 {
		t.Fatalf("entitlement exam_id = %v, want %s", got, exam2)
	}

	// 课程版本变更 -> 旧资格写 expire 事件，对外当前有效资格为空
	w = adminRequest(t, mux, http.MethodPut, "/exams/"+exam2, `{"course_version":"v2"}`)
	assertStatus(t, w, 200)
	w = request(t, mux, http.MethodGet, "/entitlements?course=course-1", "")
	rows = assertJSONArray(t, w)
	if len(rows) != 0 {
		t.Fatalf("expired entitlement should be absent from current view = %v", rows)
	}
	w = request(t, mux, http.MethodGet, "/learners/alice/entitlements/history?course=course-1", "")
	assertStatus(t, w, 200)
	history := assertJSONArray(t, w)
	if len(history) != 4 || history[len(history)-1].(map[string]any)["kind"] != "expire" {
		t.Fatalf("history after expire = %v", history)
	}

	// 窗口外提交 -> 409
	closedExam := createExam(t, mux, "c1", "v1", 1, -2*time.Hour, -time.Hour, "open")
	w = authRequest(t, mux, http.MethodPost, "/exams/"+closedExam+"/submissions", "user-token", `{"step":"提案","payload":{"url":"https://example.com/out"}}`)
	assertError(t, w, 409, "exam_window_closed")
}
