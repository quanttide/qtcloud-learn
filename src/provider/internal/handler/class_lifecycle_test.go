package handler

import (
	"net/http"
	"testing"
	"time"
)

func seedLifecycleClass(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	w := adminRequest(t, mux, http.MethodPost, "/classes",
		`{"id":"c-life","name":"生命周期班","status":"running","phase":"teaching"}`)
	assertStatus(t, w, 201)
	for _, body := range []string{
		`{"id":"l-stu","user_id":"user-sub","name":"Alice","slug":"alice"}`,
		`{"id":"l-stu2","user_id":"user2-sub","name":"Bob","slug":"bob"}`,
	} {
		w = adminRequest(t, mux, http.MethodPost, "/learners", body)
		assertStatus(t, w, 201)
	}
	w = adminRequest(t, mux, http.MethodPost, "/admin/enrollments",
		`{"class_id":"c-life","learner_id":"l-stu","username":"alice"}`)
	assertStatus(t, w, 201)
	enr := assertJSON(t, w)["enrollment"].(map[string]any)
	if enr["source"] != "管理导入" || enr["status"] != "学习中" {
		t.Fatalf("admin import enrollment defaults = %v", enr)
	}
}

func TestClassHandler_PhaseValidationAndFilter(t *testing.T) {
	mux := setupMux(t)
	seedLifecycleClass(t, mux)

	w := adminRequest(t, mux, http.MethodPost, "/classes",
		`{"id":"c-bad","name":"坏班","status":"running","phase":"unknown"}`)
	assertError(t, w, 400, "invalid_phase")
	assertError(t, adminRequest(t, mux, http.MethodPatch, "/classes/c-life", `{"phase":"unknown"}`), 400, "invalid_phase")

	w = adminRequest(t, mux, http.MethodPost, "/classes",
		`{"id":"c-other","name":"结业班","status":"running","phase":"closed"}`)
	assertStatus(t, w, 201)
	if got := assertJSON(t, w)["phase"]; got != "closed" {
		t.Fatalf("phase = %v", got)
	}

	w = adminRequest(t, mux, http.MethodPatch, "/classes/c-life", `{"phase":"closed"}`)
	assertStatus(t, w, 200)
	updated := assertJSON(t, w)
	if updated["phase"] != "closed" {
		t.Fatalf("updated class = %v", updated)
	}
	if _, ok := updated["term"]; ok {
		t.Fatalf("class should not carry term: %v", updated)
	}
	w = adminRequest(t, mux, http.MethodPatch, "/classes/c-life", `{"phase":"teaching"}`)
	assertStatus(t, w, 200)
	assertError(t, adminRequest(t, mux, http.MethodPatch, "/classes/c-life", `{"term":"2027-q1b"}`), 400, "invalid_body")

	w = request(t, mux, http.MethodGet, "/classes?phase=teaching", "")
	assertStatus(t, w, 200)
	rows := assertJSONArray(t, w)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != "c-life" {
		t.Fatalf("filtered classes = %v", rows)
	}
	w = request(t, mux, http.MethodGet, "/classes?term=ignored", "")
	assertStatus(t, w, 200)
	if rows = assertJSONArray(t, w); len(rows) != 2 {
		t.Fatalf("term query should not filter: %v", rows)
	}
	w = request(t, mux, http.MethodGet, "/classes?phase=closed", "")
	rows = assertJSONArray(t, w)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != "c-other" {
		t.Fatalf("phase filter = %v", rows)
	}
	assertError(t, request(t, mux, http.MethodGet, "/classes?phase=unknown", ""), 400, "invalid_phase")
}

func TestEnrollmentHandler_SourceStatusAndAnonymous(t *testing.T) {
	mux := setupMux(t)
	seedLifecycleClass(t, mux)

	// 管理员导入可带来源/状态；未知值 400。
	w := adminRequest(t, mux, http.MethodPost, "/admin/enrollments",
		`{"class_id":"c-life","learner_id":"l-stu2","username":"bob","source":"招聘应试","status":"备考"}`)
	assertStatus(t, w, 201)
	second := assertJSON(t, w)["enrollment"].(map[string]any)
	if second["source"] != "招聘应试" || second["status"] != "备考" {
		t.Fatalf("recruit enrollment = %v", second)
	}
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/enrollments",
		`{"class_id":"c-life","learner_id":"l-stu2","status":"未知"}`), 400, "invalid_enrollment_status")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/enrollments",
		`{"class_id":"c-life","learner_id":"l-stu2","source":"未知"}`), 400, "invalid_enrollment_source")

	w = adminRequest(t, mux, http.MethodGet, "/classes/c-life/enrollments?status=备考", "")
	assertStatus(t, w, 200)
	rosters := assertJSON(t, w)["enrollments"].([]any)
	if len(rosters) != 1 || rosters[0].(map[string]any)["learner_id"] != "l-stu2" {
		t.Fatalf("status filter = %v", rosters)
	}
	w = adminRequest(t, mux, http.MethodGet, "/classes/c-life/enrollments", "")
	if got := len(assertJSON(t, w)["enrollments"].([]any)); got != 2 {
		t.Fatalf("default roster count = %d, want 2", got)
	}
	assertError(t, adminRequest(t, mux, http.MethodGet, "/classes/c-life/enrollments?status=未知", ""), 400, "invalid_enrollment_status")

	// 入班只认登录：登录报名=课堂报名/学习中；匿名报名与匿名导入均 401。
	w = adminRequest(t, mux, http.MethodPost, "/classes",
		`{"id":"c-self","name":"招生班","status":"recruiting"}`)
	assertStatus(t, w, 201)
	assertError(t, authRequest(t, mux, http.MethodPost, "/classes/c-self/enrollments", "", `{}`), 401, "authorization_required")
	assertError(t, authRequest(t, mux, http.MethodPost, "/admin/enrollments", "", `{"class_id":"c-self","learner_id":"l-stu"}`), 401, "authorization_required")
	w = authRequest(t, mux, http.MethodPost, "/classes/c-self/enrollments", "user-token", `{}`)
	assertStatus(t, w, 201)
	self := assertJSON(t, w)["enrollment"].(map[string]any)
	if self["source"] != "课堂报名" || self["status"] != "学习中" {
		t.Fatalf("self enrollment = %v", self)
	}
}

func TestProgressHandler_PracticeOnlyAndExamStatus(t *testing.T) {
	mux := setupMux(t)
	seedLifecycleClass(t, mux)

	// 练习一条 + 考试类作业一条
	w := adminRequest(t, mux, http.MethodPost, "/classes/c-life/assignments", `{"title":"练习一","type":"练习"}`)
	assertStatus(t, w, 201)
	practiceID := assertJSON(t, w)["id"].(string)
	w = adminRequest(t, mux, http.MethodPost, "/classes/c-life/assignments", `{"title":"期末考作业","type":"考试"}`)
	assertStatus(t, w, 201)
	examAsgID := assertJSON(t, w)["id"].(string)

	// 练习与考试类作业都提交：进度只算练习。
	w = authRequest(t, mux, http.MethodPost, "/assignments/"+practiceID+"/submissions", "user-token", `{"url":"https://example.com/practice"}`)
	assertStatus(t, w, 201)
	w = authRequest(t, mux, http.MethodPost, "/assignments/"+examAsgID+"/submissions", "user-token", `{"url":"https://example.com/exam-asg"}`)
	assertStatus(t, w, 201)

	examID := createExam(t, mux, "c-life", "2027.1", 1, -time.Hour, time.Hour, "open")
	w = authRequest(t, mux, http.MethodPost, "/exams/"+examID+"/submissions", "user-token",
		`{"step":"提案","payload":{"url":"https://example.com/exam-step"}}`)
	assertStatus(t, w, 201)

	w = authRequest(t, mux, http.MethodGet, "/classes/c-life/progress", "user-token", "")
	assertStatus(t, w, 200)
	body := assertJSON(t, w)
	if body["class_id"] != "c-life" {
		t.Fatalf("progress class = %v", body)
	}
	learners := body["learners"].([]any)
	if len(learners) != 1 {
		t.Fatalf("progress learners = %v", learners)
	}
	row := learners[0].(map[string]any)
	if row["learner_id"] != "l-stu" || row["practice_total"].(float64) != 1 || row["practice_submitted"].(float64) != 1 {
		t.Fatalf("progress row = %v", row)
	}
	if row["last_submitted_at"] == "" {
		t.Fatalf("last_submitted_at missing: %v", row)
	}
	if row["exam_id"] != examID || row["latest_step"] != "提案" {
		t.Fatalf("exam status = %v", row)
	}
}

func TestClassLifecycle_GraduationAndArchiveReadOnly(t *testing.T) {
	mux := setupMux(t)
	seedLifecycleClass(t, mux)

	w := adminRequest(t, mux, http.MethodPost, "/classes/c-life/assignments", `{"title":"练习一","type":"练习"}`)
	assertStatus(t, w, 201)
	assignmentID := assertJSON(t, w)["id"].(string)

	// 结业记录单列写入；非法结论 400。
	assertError(t, adminRequest(t, mux, http.MethodPost, "/classes/c-life/graduations",
		`{"learner_id":"l-stu","conclusion":"待定"}`), 400, "invalid_graduation_conclusion")
	w = adminRequest(t, mux, http.MethodPost, "/classes/c-life/graduations",
		`{"learner_id":"l-stu","conclusion":"通过","note":"全部考核完成"}`)
	assertStatus(t, w, 201)
	grad := assertJSON(t, w)
	if grad["class_id"] != "c-life" || grad["learner_id"] != "l-stu" || grad["conclusion"] != "通过" {
		t.Fatalf("graduation = %v", grad)
	}
	w = adminRequest(t, mux, http.MethodGet, "/classes/c-life/graduations", "")
	assertStatus(t, w, 200)
	if rows := assertJSONArray(t, w); len(rows) != 1 {
		t.Fatalf("graduations = %v", rows)
	}

	// 归档后作业与提交写操作 409 class_archived，读不受影响。
	w = adminRequest(t, mux, http.MethodPatch, "/classes/c-life", `{"phase":"archived"}`)
	assertStatus(t, w, 200)
	assertError(t, adminRequest(t, mux, http.MethodPost, "/classes/c-life/assignments", `{"title":"归档后布置"}`), 409, "class_archived")
	assertError(t, adminRequest(t, mux, http.MethodPatch, "/assignments/"+assignmentID, `{"title":"归档后改名"}`), 409, "class_archived")
	assertError(t, authRequest(t, mux, http.MethodPost, "/assignments/"+assignmentID+"/submissions", "user-token",
		`{"url":"https://example.com/after-archive"}`), 409, "class_archived")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/assignments/"+assignmentID+"/submissions",
		`{"learner_id":"l-stu","url":"https://example.com/backfill"}`), 409, "class_archived")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/classes/c-life/graduations",
		`{"learner_id":"l-stu","conclusion":"通过"}`), 409, "class_archived")
	w = authRequest(t, mux, http.MethodGet, "/assignments/"+assignmentID, "user-token", "")
	assertStatus(t, w, 200)
	w = request(t, mux, http.MethodGet, "/classes/c-life", "")
	assertStatus(t, w, 200)
}
