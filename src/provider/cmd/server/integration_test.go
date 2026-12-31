package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/handler"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// startIdentityDirectory 启动按 Bearer token 返回不同身份的 userinfo fake：
//
//	admin-token    -> 平台 admin
//	monitor-token  -> sub=u-monitor（绑定 learner l-mon，班长）
//	student-token  -> sub=u-student（绑定 learner l-stu，普通学员）
//	outsider-token -> sub=u-outsider（绑定 learner l-out，另一班学员）
func startIdentityDirectory(t *testing.T) {
	t.Helper()
	dir := map[string]identity.User{
		"admin-token":    {Sub: "admin-sub", Username: "admin", Role: "admin"},
		"monitor-token":  {Sub: "u-monitor", Username: "monitor", Role: "user"},
		"student-token":  {Sub: "u-student", Username: "student", Role: "user"},
		"outsider-token": {Sub: "u-outsider", Username: "outsider", Role: "user"},
		"newbie-token":   {Sub: "u-newbie", Username: "newbie.user", Role: "user"},
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/qtcloud-auth/userinfo" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		authz := strings.TrimSpace(r.Header.Get("Authorization"))
		token := strings.TrimPrefix(authz, "Bearer ")
		user, ok := dir[token]
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "unauthorized"}})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(user)
	}))
	t.Cleanup(up.Close)
	t.Setenv("QTCLOUD_LEARN_API_BASE_URL", up.URL)
}

func reqJSON(t *testing.T, mux http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func mustDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode status=%d: %v (body=%s)", rec.Code, err, rec.Body.String())
	}
	return m
}

// seedClassAndPeople 建班 c1、三个 learner（绑定 user），并由 admin 任命班长。
func seedClassAndPeople(t *testing.T, mux http.Handler) {
	t.Helper()
	if rec := reqJSON(t, mux, http.MethodPost, "/classes", "admin-token",
		`{"id":"c1","name":"生产实习班","status":"running"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create class: %d %s", rec.Code, rec.Body.String())
	}
	learners := `[
		{"id":"l-mon","user_id":"u-monitor","name":"班长甲"},
		{"id":"l-stu","user_id":"u-student","name":"学员乙"},
		{"id":"l-out","user_id":"u-outsider","name":"外班丙"}
	]`
	var rows []map[string]string
	if err := json.Unmarshal([]byte(learners), &rows); err != nil {
		t.Fatal(err)
	}
	for _, l := range rows {
		b, _ := json.Marshal(l)
		if rec := reqJSON(t, mux, http.MethodPost, "/learners", "admin-token", string(b)); rec.Code != http.StatusCreated {
			t.Fatalf("create learner %s: %d %s", l["id"], rec.Code, rec.Body.String())
		}
	}
	// 学员乙有本班学籍（Enrollment 是名单唯一权威）；外班丙不入 c1。
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/enrollments", "admin-token",
		`{"class_id":"c1","learner_id":"l-stu","username":"student"}`); rec.Code != http.StatusCreated {
		t.Fatalf("enroll student l-stu: %d %s", rec.Code, rec.Body.String())
	}
	// 授予 l-mon 本班班级管理员权限。
	if rec := reqJSON(t, mux, http.MethodPost, "/classes/c1/admins", "admin-token",
		`{"learner_id":"l-mon"}`); rec.Code != http.StatusCreated {
		t.Fatalf("appoint monitor: %d %s", rec.Code, rec.Body.String())
	}
}

// TestIntegration_CommitteeAssignmentLifecycle 班委视角完整业务闭环：
// 任命→布置→学员提交→核对→POST 别名评审，且 POST 别名与 PATCH 等价。
func TestIntegration_CommitteeAssignmentLifecycle(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	seedClassAndPeople(t, mux)

	// 班长布置作业。
	rec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "monitor-token",
		`{"title":"第1周 · Issue","due_at":"2026-12-31"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("monitor create assignment = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	asgID := mustDecode(t, rec)["id"].(string)

	// 学员本人提交（body 里伪造 learner_id 也必须被忽略，强制绑定本人 l-stu）。
	rec = reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "student-token",
		`{"learner_id":"l-mon","learner_name":"伪造","url":"https://x/me"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("student self submit = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	sub := mustDecode(t, rec)
	subID := sub["id"].(string)
	if sub["learner_id"] != "l-stu" {
		t.Fatalf("self submission learner_id = %v, want l-stu（body 伪造必须被忽略）", sub["learner_id"])
	}
	// 同一学员再次提交，核对须标重复并取最新。
	rec = reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "student-token",
		`{"url":"https://x/me-v2"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("student second submit = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	// 班长也入 c1 学籍（名单 2 人：班长未交、学员已交）；admin 代名单外 l-out 提交。
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/enrollments", "admin-token",
		`{"class_id":"c1","learner_id":"l-mon","username":"monitor"}`); rec.Code != http.StatusCreated {
		t.Fatalf("enroll monitor l-mon: %d %s", rec.Code, rec.Body.String())
	}
	// 管理员为非本班学籍学员补录必须被拒（403）。
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/assignments/"+asgID+"/submissions", "monitor-token",
		`{"learner_id":"l-out","url":"https://x/out"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("admin backfill outsider = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	// 原生学籍核对：名单 2 人；l-stu 已交（重复 2 次）、l-mon 未交。
	rec = reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/reconcile", "monitor-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("monitor reconcile = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	sum := mustDecode(t, rec)
	if sum["total_roster"].(float64) != 2 || sum["submitted"].(float64) != 1 ||
		sum["missing"].(float64) != 1 || sum["outside_roster"].(float64) != 0 ||
		sum["duplicate_names"].(float64) != 1 {
		t.Fatalf("native reconcile summary wrong: %s", rec.Body.String())
	}
	rows, _ := sum["rows"].([]any)
	statusByLearner := map[string]string{}
	for _, raw := range rows {
		row := raw.(map[string]any)
		statusByLearner[row["learner_id"].(string)] = row["status"].(string)
	}
	if statusByLearner["l-stu"] != "submitted" || statusByLearner["l-mon"] != "missing" {
		t.Fatalf("native reconcile rows wrong: %s", rec.Body.String())
	}
	// 旧粘贴核对端点必须下线。
	if rec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments/reconcile", "monitor-token", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("old paste reconcile = %d, want 404", rec.Code)
	}

	// 上一代提交评审端点已退出（v0.2.0-alpha.2）：POST 与 PATCH 均 404。
	if rec := reqJSON(t, mux, http.MethodPost, "/submissions/"+subID+"/review", "monitor-token",
		`{"review_state":"approved"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("legacy POST review = %d, want 404", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodPatch, "/submissions/"+subID+"/review", "monitor-token",
		`{"review_state":"approved"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("legacy PATCH review = %d, want 404", rec.Code)
	}
	// 上一代课时完成度端点退出；同路径的 POST 现在是本人报名（c1 已开课，回 409）。
	if rec := reqJSON(t, mux, http.MethodGet, "/enrollments/c1:l-stu/progress", "student-token", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("legacy progress = %d, want 404", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/classes/c1/enrollments", "student-token", `{}`); rec.Code != http.StatusConflict {
		t.Fatalf("self-enroll on running class = %d, want 409: %s", rec.Code, rec.Body.String())
	}

	// 班长可列提交；学员本人 /me/submissions 只看到自己的 2 条。
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/submissions", "monitor-token", ""); rec.Code != http.StatusOK {
		t.Fatalf("monitor list submissions = %d: %s", rec.Code, rec.Body.String())
	}
	rec = reqJSON(t, mux, http.MethodGet, "/me/submissions", "student-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("student /me/submissions = %d: %s", rec.Code, rec.Body.String())
	}
	var mine []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &mine); err != nil || len(mine) != 2 {
		t.Fatalf("student own submissions = %s err=%v, want 2", rec.Body.String(), err)
	}
}

// TestIntegration_AuthorizationMatrix 覆盖匿名/跨班/非班委/任期失效/任命越权。
func TestIntegration_AuthorizationMatrix(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	seedClassAndPeople(t, mux)

	// 未登录：写作业、核对、评审、授权、我的授权列表均 401（不是 404，路由已注册）。
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/classes/c1/assignments", `{"title":"x"}`},
		{http.MethodGet, "/assignments/nope/reconcile", ""},
		{http.MethodPost, "/classes/c1/admins", `{"learner_id":"l-stu"}`},
		{http.MethodGet, "/classes/c1/admins", ""},
		{http.MethodGet, "/me/admin-classes", ""},
	} {
		rec := reqJSON(t, mux, tc.method, tc.path, "", tc.body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("anon %s %s = %d, want 401", tc.method, tc.path, rec.Code)
		}
	}

	// 普通学员不能布置/核对/评审/列名单。评审需要真实提交 id（先取资源定位班级，再做班级授权）。
	asgRec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "admin-token", `{"title":"鉴权用作业"}`)
	if asgRec.Code != http.StatusCreated {
		t.Fatalf("seed assignment = %d %s", asgRec.Code, asgRec.Body.String())
	}
	authAsgID := mustDecode(t, asgRec)["id"].(string)
	subRec := reqJSON(t, mux, http.MethodPost, "/assignments/"+authAsgID+"/submissions", "student-token",
		`{"url":"https://x/auth"}`)
	if subRec.Code != http.StatusCreated {
		t.Fatalf("seed submission = %d %s", subRec.Code, subRec.Body.String())
	}
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/classes/c1/assignments", `{"title":"x"}`},
		{http.MethodGet, "/assignments/" + authAsgID + "/reconcile", ""},
		{http.MethodGet, "/classes/c1/admins", ""},
		{http.MethodPost, "/classes/c1/admins", `{"learner_id":"l-stu"}`},
	} {
		rec := reqJSON(t, mux, tc.method, tc.path, "student-token", tc.body)
		if rec.Code != http.StatusForbidden {
			t.Errorf("student %s %s = %d, want 403: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// 外班学员（已绑定 learner 但非 c1 成员）核对 c1 作业 -> 403。
	rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+authAsgID+"/reconcile", "outsider-token", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("outsider reconcile = %d, want 403", rec.Code)
	}

	// 班级管理员不能授予他人（仅平台 admin）。
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c1/admins", "monitor-token",
		`{"learner_id":"l-stu"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("monitor grant = %d, want 403", rec.Code)
	}

	// admin 读本班授权并收回 l-mon 的授权。
	var gid string
	rec = reqJSON(t, mux, http.MethodGet, "/classes/c1/admins", "admin-token", "")
	var grants []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &grants); err != nil {
		t.Fatal(err)
	}
	for _, g := range grants {
		if g["learner_id"] == "l-mon" && g["status"] == "active" {
			gid = g["id"].(string)
		}
	}
	if gid == "" {
		t.Fatalf("monitor grant id missing: %s", rec.Body.String())
	}
	rec = reqJSON(t, mux, http.MethodPost, "/admins/"+gid+"/revoke", "admin-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke grant = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if got := mustDecode(t, rec)["status"]; got != "revoked" {
		t.Fatalf("revoked status = %v, want revoked", got)
	}

	// 收回后，原班级管理员再布置作业 -> 403；同一学习者再次授予生成新记录。
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "monitor-token",
		`{"title":"收回后越权"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("revoked monitor create assignment = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c1/admins", "admin-token",
		`{"learner_id":"l-mon"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("regrant monitor = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	regrant := mustDecode(t, rec)
	if regrant["id"] == gid || regrant["status"] != "active" {
		t.Fatalf("regrant = %s, want new active record", rec.Body.String())
	}
	// 同班已有有效授权再授予 -> 409。
	if rec := reqJSON(t, mux, http.MethodPost, "/classes/c1/admins", "admin-token",
		`{"learner_id":"l-mon"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate active grant = %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

// TestIntegration_EnrollmentGateAndRoster 覆盖 v0.1.4-alpha.1：
// 班委可读本班学籍名单（最小字段）；学员按登录身份读作业并提交；
// 未入班不能提交；伪造 learner_id 必须被忽略。
func TestIntegration_EnrollmentGateAndRoster(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	seedClassAndPeople(t, mux)

	// 匿名读学籍名单 401；学员/外班班委 403；本班班长 200。
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/enrollments", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon enrollments = %d, want 401", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/enrollments", "student-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("student enrollments = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/enrollments", "outsider-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider enrollments = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/enrollments", "monitor-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("monitor enrollments = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var roster struct {
		Enrollments []map[string]any `json:"enrollments"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &roster); err != nil {
		t.Fatal(err)
	}
	if len(roster.Enrollments) != 1 || roster.Enrollments[0]["learner_id"] != "l-stu" ||
		roster.Enrollments[0]["name"] != "学员乙" {
		t.Fatalf("roster = %s, want l-stu/学员乙", rec.Body.String())
	}
	if _, hasUserID := roster.Enrollments[0]["user_id"]; hasUserID {
		t.Fatalf("roster must not expose user_id: %s", rec.Body.String())
	}

	// 班长布置作业；学员有学籍可读本班作业；外班学员不可读。
	asgRec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "monitor-token",
		`{"title":"学籍门禁作业"}`)
	if asgRec.Code != http.StatusCreated {
		t.Fatalf("create assignment = %d: %s", asgRec.Code, asgRec.Body.String())
	}
	asgID := mustDecode(t, asgRec)["id"].(string)
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/assignments", "student-token", ""); rec.Code != http.StatusOK {
		t.Fatalf("enrolled student list assignments = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID, "student-token", ""); rec.Code != http.StatusOK {
		t.Fatalf("enrolled student get assignment = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/assignments", "outsider-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider list assignments = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID, "outsider-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider get assignment = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	// 学员本人提交：body 伪造 learner_id/learner_name 不生效；外班学员不能提交。
	subRec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "student-token",
		`{"learner_id":"l-mon","learner_name":"伪造","url":"https://x/student"}`)
	if subRec.Code != http.StatusCreated {
		t.Fatalf("student submit = %d, want 201: %s", subRec.Code, subRec.Body.String())
	}
	sub := mustDecode(t, subRec)
	if sub["learner_id"] != "l-stu" || sub["learner_name"] != "学员乙" {
		t.Fatalf("submission identity = %s, want session learner l-stu/学员乙", subRec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "outsider-token",
		`{"url":"https://x/outsider"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider submit = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "",
		`{"learner_id":"l-stu","url":"https://x/anon"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon submit = %d, want 401", rec.Code)
	}
}

// TestIntegration_ExceptionHandling 覆盖 v0.1.4-alpha.3：
// 核对例外（未交、未绑定、名单外）；班委逐条处理并留操作者/时间/结论/备注；
// 非法结论 400、未知例外 404、匿名 401、学员 403。
func TestIntegration_ExceptionHandling(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	seedClassAndPeople(t, mux)

	// 建一个没有身份账号绑定的学员（UserID 为空）并加入 c1 学籍。
	if rec := reqJSON(t, mux, http.MethodPost, "/learners", "admin-token",
		`{"id":"l-unbound","name":"未绑定学员"}`); rec.Code != http.StatusCreated {
		t.Fatalf("seed unbound learner = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/enrollments", "admin-token",
		`{"class_id":"c1","learner_id":"l-unbound","username":""}`); rec.Code != http.StatusCreated {
		t.Fatalf("enroll unbound learner = %d: %s", rec.Code, rec.Body.String())
	}
	asgRec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "admin-token",
		`{"title":"例外处理作业"}`)
	if asgRec.Code != http.StatusCreated {
		t.Fatalf("create assignment = %d: %s", asgRec.Code, asgRec.Body.String())
	}
	asgID := mustDecode(t, asgRec)["id"].(string)

	// 权限：匿名 401、学员 403、外班 403。
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/exceptions", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon exceptions = %d, want 401", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/exceptions", "student-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("student exceptions = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/exceptions", "outsider-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider exceptions = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	// 班长读到两类例外：l-stu 未交、l-unbound 未绑定。
	rec := reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/exceptions", "monitor-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("monitor exceptions = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Exceptions []map[string]any `json:"exceptions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Exceptions) != 2 {
		t.Fatalf("exceptions = %s, want 2", rec.Body.String())
	}
	kinds := map[string]string{}
	for _, item := range list.Exceptions {
		kinds[item["learner_id"].(string)] = item["kind"].(string)
		if item["status"] != "open" {
			t.Fatalf("initial exception status = %v, want open: %s", item["status"], rec.Body.String())
		}
	}
	if kinds["l-stu"] != "missing" || kinds["l-unbound"] != "unbound" {
		t.Fatalf("exception kinds wrong: %s", rec.Body.String())
	}

	// 班长处理 l-stu：豁免 + 备注，留操作者与时间。
	rec = reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/exceptions/l-stu/handle", "monitor-token",
		`{"resolution":"waived","note":"已联系本人"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("handle exception = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	handled := mustDecode(t, rec)
	if handled["status"] != "handled" || handled["resolution"] != "waived" ||
		handled["note"] != "已联系本人" || handled["handled_by_name"] != "monitor" ||
		handled["handled_by"] != "u-monitor" || handled["handled_at"] == "" {
		t.Fatalf("handled exception wrong: %s", rec.Body.String())
	}
	// 再次列出：l-stu 已处理，l-unbound 仍待处理。
	rec = reqJSON(t, mux, http.MethodGet, "/assignments/"+asgID+"/exceptions", "monitor-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("monitor exceptions after handle = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	statusByLearner := map[string]string{}
	for _, item := range list.Exceptions {
		statusByLearner[item["learner_id"].(string)] = item["status"].(string)
	}
	if statusByLearner["l-stu"] != "handled" || statusByLearner["l-unbound"] != "open" {
		t.Fatalf("exception statuses after handle wrong: %s", rec.Body.String())
	}

	// 非法结论 400；未知例外 404；匿名/学员处理 401/403。
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/exceptions/l-stu/handle", "monitor-token",
		`{"resolution":"bogus"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid resolution = %d, want 400", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/exceptions/l-nope/handle", "monitor-token",
		`{"resolution":"confirmed"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown exception = %d, want 404", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/exceptions/l-stu/handle", "",
		`{"resolution":"confirmed"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon handle = %d, want 401", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/exceptions/l-stu/handle", "student-token",
		`{"resolution":"confirmed"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("student handle = %d, want 403", rec.Code)
	}
}

// TestIntegration_MeEndpointsAlwaysArrays 回归线上白屏：
// admin-sub 未绑定 Learner 时，/me/admin-classes 与 /me/submissions 曾返回字面 null，
// Studio 按 List 解析崩溃。必须返回 []。
func TestIntegration_MeEndpointsAlwaysArrays(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()

	for _, path := range []string{"/me/admin-classes", "/me/submissions"} {
		rec := reqJSON(t, mux, http.MethodGet, path, "admin-token", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200: %s", path, rec.Code, rec.Body.String())
		}
		body := strings.TrimSpace(rec.Body.String())
		if body != "[]" {
			t.Fatalf("GET %s body = %q, want []（不得为 null）", path, body)
		}
	}
}

// TestIntegration_CORSWriteMethods 预检必须放行写方法与授权头（浏览器班委工作台依赖）。
func TestIntegration_CORSWriteMethods(t *testing.T) {
	// CORS 中间件在 main.go 于 newRouter() 外层包裹，测试须同样包裹才反映真实行为。
	h := handler.CORS(newRouter())
	req := httptest.NewRequest(http.MethodOptions, "/classes/c1/assignments", nil)
	req.Header.Set("Origin", "https://studio.learn.cloud.quanttide.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type,authorization")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent && rec.Code != http.StatusOK {
		t.Fatalf("preflight = %d", rec.Code)
	}
	allowMethods := rec.Header().Get("Access-Control-Allow-Methods")
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete} {
		if !strings.Contains(allowMethods, m) {
			t.Errorf("Allow-Methods %q missing %s", allowMethods, m)
		}
	}
	if h := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(strings.ToLower(h), "authorization") {
		t.Errorf("Allow-Headers %q missing authorization", h)
	}
}

// TestIntegration_ClassSharedResources 本班共享资源：
// 本班学籍成员可读本班作品与学员公开档案；非本班 403；匿名 401；
// 共享资源只含公开投影（不含 user_id / note / 内部引用字段）。
func TestIntegration_ClassSharedResources(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	seedClassAndPeople(t, mux)

	// 本班学籍学员与本班班级管理员可读。
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "student-token", ""); rec.Code != http.StatusOK {
		t.Fatalf("member shared = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "monitor-token", ""); rec.Code != http.StatusOK {
		t.Fatalf("class admin shared = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	// 非本班学员 403，匿名 401，班级不存在 404。
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "outsider-token", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider shared = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anon shared = %d, want 401", rec.Code)
	}
	if rec := reqJSON(t, mux, http.MethodGet, "/classes/nope/shared", "student-token", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("missing class shared = %d, want 404", rec.Code)
	}

	// 造一件本班作品：共享视图应包含它，且只给公开投影。
	if rec := reqJSON(t, mux, http.MethodPost, "/learners", "admin-token",
		`{"id":"l-share","user_id":"u-share","name":"共享甲","badge":"1 个作品","bio":"介绍","note":"内部备注"}`); rec.Code != http.StatusCreated {
		t.Fatalf("seed learner = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/enrollments", "admin-token",
		`{"class_id":"c1","learner_id":"l-share","username":"share"}`); rec.Code != http.StatusCreated {
		t.Fatalf("enroll share learner = %d: %s", rec.Code, rec.Body.String())
	}
	artifact := `{"id":"art-share","learner_id":"l-share","class_id":"c1","title":"作品甲","note":"作品说明","state":"已完成","url":"https://example.com/a","artifact_refs":["office-1"]}`
	if rec := reqJSON(t, mux, http.MethodPost, "/artifacts", "admin-token", artifact); rec.Code != http.StatusCreated {
		t.Fatalf("seed artifact = %d: %s", rec.Code, rec.Body.String())
	}

	rec := reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "student-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("member shared = %d: %s", rec.Code, rec.Body.String())
	}
	var shared struct {
		Artifacts []map[string]any `json:"artifacts"`
		Learners  []map[string]any `json:"learners"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil {
		t.Fatal(err)
	}
	if len(shared.Artifacts) != 1 || shared.Artifacts[0]["id"] != "art-share" {
		t.Fatalf("shared artifacts = %s", rec.Body.String())
	}
	for _, hidden := range []string{"artifact_refs", "proposal_ref", "source_url"} {
		if _, leaked := shared.Artifacts[0][hidden]; leaked {
			t.Fatalf("shared artifact leaked %s: %v", hidden, shared.Artifacts[0])
		}
	}
	foundShare := false
	for _, l := range shared.Learners {
		if l["id"] == "l-share" {
			foundShare = true
			if l["name"] != "共享甲" || l["badge"] != "1 个作品" || l["bio"] != "介绍" {
				t.Fatalf("shared learner card = %v", l)
			}
			for _, hidden := range []string{"user_id", "note"} {
				if _, leaked := l[hidden]; leaked {
					t.Fatalf("shared learner leaked %s: %v", hidden, l)
				}
			}
		}
	}
	if !foundShare {
		t.Fatalf("shared learners missing l-share: %s", rec.Body.String())
	}

	// 班级进度：本班作业的已交学员（多交只算一次，补录也算已交），不含提交内容与来源。
	asgRec := reqJSON(t, mux, http.MethodPost, "/classes/c1/assignments", "monitor-token", `{"title":"进度作业"}`)
	if asgRec.Code != http.StatusCreated {
		t.Fatalf("seed assignment = %d: %s", asgRec.Code, asgRec.Body.String())
	}
	asgID := mustDecode(t, asgRec)["id"].(string)
	if rec := reqJSON(t, mux, http.MethodPost, "/assignments/"+asgID+"/submissions", "student-token",
		`{"url":"https://x/s1","note":"我的说明"}`); rec.Code != http.StatusCreated {
		t.Fatalf("self submit = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := reqJSON(t, mux, http.MethodPost, "/admin/assignments/"+asgID+"/submissions", "monitor-token",
		`{"learner_id":"l-share","url":"https://x/s2"}`); rec.Code != http.StatusCreated {
		t.Fatalf("admin backfill = %d: %s", rec.Code, rec.Body.String())
	}

	rec = reqJSON(t, mux, http.MethodGet, "/classes/c1/shared", "student-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("member shared = %d: %s", rec.Code, rec.Body.String())
	}
	var withProgress struct {
		Progress []struct {
			AssignmentID   string           `json:"assignment_id"`
			Title          string           `json:"title"`
			Submitted      []map[string]any `json:"submitted"`
			SubmittedCount int              `json:"submitted_count"`
			RosterCount    int              `json:"roster_count"`
		} `json:"progress"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &withProgress); err != nil {
		t.Fatal(err)
	}
	if len(withProgress.Progress) != 1 {
		t.Fatalf("progress = %s, want 1 item", rec.Body.String())
	}
	item := withProgress.Progress[0]
	if item.AssignmentID != asgID || item.SubmittedCount != 2 || item.RosterCount != 2 {
		t.Fatalf("progress item = %+v", item)
	}
	submittedIDs := map[string]bool{}
	for _, s := range item.Submitted {
		submittedIDs[s["learner_id"].(string)] = true
	}
	if !submittedIDs["l-stu"] || !submittedIDs["l-share"] {
		t.Fatalf("progress submitted = %v", item.Submitted)
	}
	for _, s := range item.Submitted {
		for _, hidden := range []string{"url", "note", "source", "recorded_by"} {
			if _, leaked := s[hidden]; leaked {
				t.Fatalf("progress leaked %s: %v", hidden, s)
			}
		}
	}
}

// TestIntegration_SelfEnroll 学员登录即报名入班：身份只取令牌，请求体只收空 JSON；
// 只有招生中的班可报名；首次报名同时产生学习者与学籍，再次报名幂等，报第二个班只加学籍。
func TestIntegration_SelfEnroll(t *testing.T) {
	startIdentityDirectory(t)
	mux := newRouter()
	for _, c := range []string{
		`{"id":"c-open","name":"招生班","status":"recruiting"}`,
		`{"id":"c-open2","name":"第二个招生班","status":"recruiting"}`,
		`{"id":"c-run","name":"已开课班","status":"running"}`,
	} {
		if rec := reqJSON(t, mux, http.MethodPost, "/classes", "admin-token", c); rec.Code != http.StatusCreated {
			t.Fatalf("create class %s: %d %s", c, rec.Code, rec.Body.String())
		}
	}

	// 匿名报名 401
	rec := reqJSON(t, mux, http.MethodPost, "/classes/c-open/enrollments", "", `{}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous self enroll = %d, want 401: %s", rec.Code, rec.Body.String())
	}
	if code := mustDecode(t, rec)["error"].(map[string]any)["code"]; code != "authorization_required" {
		t.Fatalf("anonymous self enroll code = %v, want authorization_required", code)
	}

	// 未知班 404
	rec = reqJSON(t, mux, http.MethodPost, "/classes/nope/enrollments", "newbie-token", `{}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown class self enroll = %d, want 404: %s", rec.Code, rec.Body.String())
	}
	if code := mustDecode(t, rec)["error"].(map[string]any)["code"]; code != "class_not_found" {
		t.Fatalf("unknown class code = %v, want class_not_found", code)
	}

	// 已开课班 409，message 带当前状态
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-run/enrollments", "newbie-token", `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("running class self enroll = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	errObj := mustDecode(t, rec)["error"].(map[string]any)
	if errObj["code"] != "class_not_open_for_enrollment" || !strings.Contains(errObj["message"].(string), "running") {
		t.Fatalf("running class error = %v", errObj)
	}

	// 请求体只收空 JSON：带未定义字段一律 400 invalid_body
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-open/enrollments", "newbie-token", `{"learner_id":"l-stu"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("self enroll with learner_id = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if code := mustDecode(t, rec)["error"].(map[string]any)["code"]; code != "invalid_body" {
		t.Fatalf("self enroll unknown field code = %v, want invalid_body", code)
	}
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-open/enrollments", "newbie-token", `{"user_id":"u-monitor"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("self enroll with user_id = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// 首次报名 201：产生学习者（name/slug 用账号名补）与学籍
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-open/enrollments", "newbie-token", `{}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first self enroll = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	first := mustDecode(t, rec)
	if first["created"] != true {
		t.Fatalf("first self enroll created = %v, want true", first["created"])
	}
	enr := first["enrollment"].(map[string]any)
	learnerID := enr["learner_id"].(string)
	if !strings.HasPrefix(learnerID, "lea-") {
		t.Fatalf("self enroll learner_id = %q, want lea- prefix", learnerID)
	}
	enrID := enr["id"].(string)
	if enrID != "c-open:"+learnerID || enr["class_id"] != "c-open" || enr["username"] != "newbie.user" {
		t.Fatalf("first self enroll enrollment = %v", enr)
	}

	// 同班二次报名幂等：200、created=false、不新增学习者
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-open/enrollments", "newbie-token", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat self enroll = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	again := mustDecode(t, rec)
	if again["created"] != false {
		t.Fatalf("repeat self enroll created = %v, want false", again["created"])
	}
	if got := again["enrollment"].(map[string]any)["id"]; got != enrID {
		t.Fatalf("repeat self enroll enrollment id = %v, want %s", got, enrID)
	}

	// 报第二个招生班：只加学籍，学习者仍只有一条
	rec = reqJSON(t, mux, http.MethodPost, "/classes/c-open2/enrollments", "newbie-token", `{}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second class self enroll = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	second := mustDecode(t, rec)
	if got := second["enrollment"].(map[string]any)["learner_id"]; got != learnerID {
		t.Fatalf("second class self enroll learner_id = %v, want same %s", got, learnerID)
	}

	// 学习者一条：name 与 slug 由账号名补齐
	rec = reqJSON(t, mux, http.MethodGet, "/learners", "admin-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list learners = %d: %s", rec.Code, rec.Body.String())
	}
	var learners []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &learners); err != nil {
		t.Fatal(err)
	}
	mine := 0
	for _, l := range learners {
		if l["user_id"] == "u-newbie" {
			mine++
			if l["name"] != "newbie.user" || l["slug"] != "newbie-user" {
				t.Fatalf("self enroll learner = %v", l)
			}
		}
	}
	if mine != 1 {
		t.Fatalf("u-newbie learners = %d, want 1: %s", mine, rec.Body.String())
	}

	// 本人学籍两条，班级名单里各有人
	rec = reqJSON(t, mux, http.MethodGet, "/enrollments", "newbie-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("my enrollments = %d: %s", rec.Code, rec.Body.String())
	}
	var mineEnrollments []any
	if err := json.Unmarshal(mustDecodeBytes(t, rec, "enrollments"), &mineEnrollments); err != nil {
		t.Fatal(err)
	}
	if len(mineEnrollments) != 2 {
		t.Fatalf("my enrollments = %v, want 2", mineEnrollments)
	}
	for _, classID := range []string{"c-open", "c-open2"} {
		if rec := reqJSON(t, mux, http.MethodGet, "/classes/"+classID+"/enrollments", "admin-token", ""); rec.Code != http.StatusOK ||
			!strings.Contains(rec.Body.String(), learnerID) {
			t.Fatalf("roster %s = %d: %s", classID, rec.Code, rec.Body.String())
		}
	}
}

// mustDecodeBytes 取响应里指定字段的原始 JSON，便于解成任意切片类型。
func mustDecodeBytes(t *testing.T, rec *httptest.ResponseRecorder, field string) []byte {
	t.Helper()
	raw, err := json.Marshal(mustDecode(t, rec)[field])
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
