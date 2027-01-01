package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// AssignmentHandler 处理作业布置、提交与名单核对。
type AssignmentHandler struct {
	Assignments *store.AssignmentStore
	Submissions *store.SubmissionStore
	Exceptions  *store.ExceptionStore
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Grants      *store.GrantStore
	Auth        *identity.Client
}

func NewAssignmentHandler(a *store.AssignmentStore, s *store.SubmissionStore,
	e *store.ExceptionStore, c *store.ClassStore, l *store.LearnerStore,
	en *store.EnrollmentStore, g *store.GrantStore, auth *identity.Client) *AssignmentHandler {
	return &AssignmentHandler{
		Assignments: a, Submissions: s, Exceptions: e, Classes: c, Learners: l,
		Enrollments: en, Grants: g, Auth: auth,
	}
}

type assignmentRequest struct {
	ClassID string `json:"class_id"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	Brief   string `json:"brief"`
	DueAt   string `json:"due_at"`
	Status  string `json:"status"`
}

type assignmentPatch struct {
	Title  *string `json:"title"`
	Type   *string `json:"type"`
	Brief  *string `json:"brief"`
	DueAt  *string `json:"due_at"`
	Status *string `json:"status"`
}

func (h *AssignmentHandler) ListByClass(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	// 班级作业列表对本班成员/管理员可见；其余已登录用户也可看标题（教学透明），
	// 但为收敛范围，alpha/beta 要求本班成员或管理员。
	if !h.canReadClass(user, classID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	writeJSON(w, http.StatusOK, h.Assignments.ListByClass(classID))
}

func (h *AssignmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	// 先认证身份（任意已登录用户），classID 解析后再做班级动作授权。
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	var req assignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	classID := strings.TrimSpace(req.ClassID)
	if classID == "" {
		classID = strings.TrimSpace(r.PathValue("id"))
	}
	if classID == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class_id required")
		return
	}
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	// 平台 admin 或本班有效班级管理员可布置。
	if !h.authorizeForClass(w, r, user, classID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, classID) {
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, codeTitleRequired, "title required")
		return
	}
	assignmentType := domain.NormalizeAssignmentType(req.Type)
	if !domain.IsValidAssignmentType(assignmentType) {
		writeError(w, http.StatusBadRequest, codeInvalidAssignmentType, "invalid assignment type")
		return
	}
	var learner *domain.Learner
	if l, found := h.Learners.FindByUserID(user.Sub); found {
		learner = l
	}
	a, err := h.Assignments.Create(&domain.Assignment{
		ClassID:   classID,
		Title:     strings.TrimSpace(req.Title),
		Type:      assignmentType,
		Brief:     req.Brief,
		DueAt:     req.DueAt,
		Status:    req.Status,
		CreatedBy: actorRef(&user, learner),
	})
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

// Update PUT/PATCH /assignments/{id}：更新作业字段（含 type）。
func (h *AssignmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, a.ClassID) {
		return
	}
	var patch assignmentPatch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	updated := *a
	if patch.Title != nil {
		if strings.TrimSpace(*patch.Title) == "" {
			writeError(w, http.StatusBadRequest, codeTitleRequired, "title required")
			return
		}
		updated.Title = strings.TrimSpace(*patch.Title)
	}
	if patch.Type != nil {
		assignmentType := domain.NormalizeAssignmentType(*patch.Type)
		if !domain.IsValidAssignmentType(assignmentType) {
			writeError(w, http.StatusBadRequest, codeInvalidAssignmentType, "invalid assignment type")
			return
		}
		updated.Type = assignmentType
	}
	if patch.Brief != nil {
		updated.Brief = *patch.Brief
	}
	if patch.DueAt != nil {
		updated.DueAt = *patch.DueAt
	}
	if patch.Status != nil {
		updated.Status = *patch.Status
	}
	saved, err := h.Assignments.Update(&updated)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *AssignmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !h.canReadClass(user, a.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

type submissionRequest struct {
	LearnerID   string `json:"learner_id"`
	LearnerName string `json:"learner_name"`
	URL         string `json:"url"`
	Note        string `json:"note"`
}

// ListSubmissions GET /assignments/{id}/submissions：本班有评审权限的成员/管理员可见。
func (h *AssignmentHandler) ListSubmissions(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	writeJSON(w, http.StatusOK, h.Submissions.ListByAssignment(id))
}

// CreateSubmission POST /assignments/{id}/submissions：学员本人提交。
// 提交人由登录会话映射到学习者并校验本班学籍；忽略请求体的 learner_id 与姓名。
// 管理员补录走 POST /admin/assignments/{id}/submissions，来源区分本人提交与管理员补录。
func (h *AssignmentHandler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if rejectArchivedClass(w, h.Classes, a.ClassID) {
		return
	}
	var req submissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	selfLearner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return
	}
	if !h.isEnrolled(selfLearner.ID, a.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not enrolled in this class")
		return
	}
	sub, err := h.Submissions.Create(&domain.Submission{
		AssignmentID:   id,
		ClassID:        a.ClassID,
		LearnerID:      selfLearner.ID,
		LearnerName:    selfLearner.Name,
		URL:            req.URL,
		Note:           req.Note,
		Source:         domain.SubmissionSourceSelf,
		RecordedBy:     user.Sub,
		RecordedByName: user.Username,
	})
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

// AdminCreateSubmission POST /admin/assignments/{id}/submissions：
// 平台管理员或本班有效班级管理员为学籍内学员补录离线提交（链接、可选备注）；
// 服务端校验目标在本班学籍内，记录来源=管理员补录、操作人与时间。
func (h *AssignmentHandler) AdminCreateSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, a.ClassID) {
		return
	}
	var req submissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	learnerID := strings.TrimSpace(req.LearnerID)
	if learnerID == "" {
		writeError(w, http.StatusBadRequest, codeLearnerIDRequired, "learner_id required")
		return
	}
	learner, found := h.Learners.Get(learnerID)
	if !found {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	if !h.isEnrolled(learnerID, a.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner not enrolled in this class")
		return
	}
	sub, err := h.Submissions.Create(&domain.Submission{
		AssignmentID:   id,
		ClassID:        a.ClassID,
		LearnerID:      learnerID,
		LearnerName:    learner.Name,
		URL:            req.URL,
		Note:           req.Note,
		Source:         domain.SubmissionSourceAdmin,
		RecordedBy:     user.Sub,
		RecordedByName: user.Username,
	})
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

// Reconcile GET /assignments/{id}/reconcile：
// 原生学籍核对：以本班学籍（Enrollment）名单 + 本作业的提交记录，算出
// 已交 / 未交 / 名单外；不接收请求体的名单或提交输入。匿名 401，
// 非本班评审权限 403，作业不存在 404（认证先于资源查询）。
func (h *AssignmentHandler) Reconcile(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	writeJSON(w, http.StatusOK, h.nativeReconcile(a))
}

// nativeReconcile 用学籍名单与提交记录构建核对结果：
//   - 学籍中每人：有提交 → submitted（多条标 duplicate、count 为条数，取最新一条）；
//     无提交 → missing。
//   - 提交里出现但不在学籍名单的 learner：outside_roster（不并入 missing）。
func (h *AssignmentHandler) nativeReconcile(a *domain.Assignment) domain.ReconcileSummary {
	roster := h.Enrollments.List(a.ClassID)
	submissions := h.Submissions.ListByAssignment(a.ID)

	type agg struct {
		count  int
		latest *domain.Submission
	}
	byLearner := map[string]*agg{}
	for _, sub := range submissions {
		g := byLearner[sub.LearnerID]
		if g == nil {
			g = &agg{}
			byLearner[sub.LearnerID] = g
		}
		g.count++
		// ListByAssignment 已按 submitted_at 升序；>= 保留最后一条为最新。
		if g.latest == nil || sub.SubmittedAt >= g.latest.SubmittedAt {
			g.latest = sub
		}
	}

	summary := domain.ReconcileSummary{TotalRoster: len(roster)}
	rows := make([]domain.ReconcileRow, 0, len(roster)+len(byLearner))
	rosterIDs := map[string]bool{}
	for _, e := range roster {
		rosterIDs[e.LearnerID] = true
		name := strings.TrimSpace(e.Username)
		if learner, found := h.Learners.Get(e.LearnerID); found && strings.TrimSpace(learner.Name) != "" {
			name = learner.Name
		}
		row := domain.ReconcileRow{
			LearnerID: e.LearnerID,
			Name:      name,
			Status:    "missing",
		}
		if g, found := byLearner[e.LearnerID]; found && g.latest != nil {
			row.Status = "submitted"
			row.Count = g.count
			row.Duplicate = g.count > 1
			row.LatestURL = g.latest.URL
			row.LatestAt = g.latest.SubmittedAt
			summary.Submitted++
			if row.Duplicate {
				summary.DuplicateNames++
			}
		} else {
			summary.Missing++
		}
		rows = append(rows, row)
	}

	outsideIDs := make([]string, 0)
	for learnerID := range byLearner {
		if !rosterIDs[learnerID] {
			outsideIDs = append(outsideIDs, learnerID)
		}
	}
	sort.Strings(outsideIDs)
	for _, learnerID := range outsideIDs {
		g := byLearner[learnerID]
		name := strings.TrimSpace(g.latest.LearnerName)
		if name == "" {
			name = learnerID
		}
		rows = append(rows, domain.ReconcileRow{
			LearnerID: learnerID,
			Name:      name,
			Status:    "outside_roster",
			Count:     g.count,
			Duplicate: g.count > 1,
			LatestURL: g.latest.URL,
			LatestAt:  g.latest.SubmittedAt,
		})
		summary.OutsideRoster++
	}
	summary.Rows = rows
	return summary
}

// exceptionView 是核对后需要班委处理的例外（未交/未绑定/名单外）及处理状态。
type exceptionView struct {
	AssignmentID  string `json:"assignment_id"`
	ClassID       string `json:"class_id"`
	LearnerID     string `json:"learner_id"`
	LearnerName   string `json:"learner_name,omitempty"`
	Kind          string `json:"kind"`
	Status        string `json:"status"`
	Resolution    string `json:"resolution,omitempty"`
	Note          string `json:"note,omitempty"`
	HandledBy     string `json:"handled_by,omitempty"`
	HandledByName string `json:"handled_by_name,omitempty"`
	HandledAt     string `json:"handled_at,omitempty"`
	LatestURL     string `json:"latest_url,omitempty"`
}

type exceptionListResponse struct {
	Exceptions []exceptionView `json:"exceptions"`
}

type handleExceptionRequest struct {
	Resolution string `json:"resolution"`
	Note       string `json:"note"`
}

// ListExceptions GET /assignments/{id}/exceptions：
// 列出该作业当前未交/未绑定/名单外例外及处理状态。匿名 401，
// 非本班 submission:review 403，作业不存在 404。
func (h *AssignmentHandler) ListExceptions(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	writeJSON(w, http.StatusOK, exceptionListResponse{Exceptions: h.exceptionsFor(a)})
}

// HandleException POST /assignments/{id}/exceptions/{learnerId}/handle：
// 班委逐条处理例外并留痕（操作者、时间、结论、备注）。可重复处理，记录追加保存。
func (h *AssignmentHandler) HandleException(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, exists := h.Assignments.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
		return
	}
	if !h.authorizeForClass(w, r, user, a.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, a.ClassID) {
		return
	}
	learnerID := strings.TrimSpace(r.PathValue("learnerId"))
	if learnerID == "" {
		writeError(w, http.StatusBadRequest, codeLearnerIDRequired, "learner_id required")
		return
	}
	var req handleExceptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	resolution := strings.ToLower(strings.TrimSpace(req.Resolution))
	switch resolution {
	case domain.ExceptionResolutionConfirmed, domain.ExceptionResolutionWaived, domain.ExceptionResolutionNoted:
	default:
		writeError(w, http.StatusBadRequest, codeInvalidExceptionResolution, "invalid resolution")
		return
	}
	targets := h.exceptionsFor(a)
	var target *exceptionView
	for i := range targets {
		if targets[i].LearnerID == learnerID {
			target = &targets[i]
			break
		}
	}
	if target == nil {
		writeError(w, http.StatusNotFound, codeExceptionNotFound, "exception not found")
		return
	}
	rec, err := h.Exceptions.Create(&domain.ExceptionRecord{
		AssignmentID:  a.ID,
		ClassID:       a.ClassID,
		LearnerID:     learnerID,
		LearnerName:   target.LearnerName,
		Kind:          target.Kind,
		Resolution:    resolution,
		Note:          strings.TrimSpace(req.Note),
		HandledBy:     user.Sub,
		HandledByName: user.Username,
		HandledAt:     time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeExceptionNotSaved, "exception not saved")
		return
	}
	updated := *target
	updated.Status = domain.ExceptionStatusHandled
	updated.Resolution = rec.Resolution
	updated.Note = rec.Note
	updated.HandledBy = rec.HandledBy
	updated.HandledByName = rec.HandledByName
	updated.HandledAt = rec.HandledAt
	writeJSON(w, http.StatusOK, updated)
}

// exceptionsFor 从原生核对结果和已保存处理记录合成当前例外列表：
// 未交（含未绑定账号）与名单外为非已交行；同一例外取最新处理记录。
func (h *AssignmentHandler) exceptionsFor(a *domain.Assignment) []exceptionView {
	summary := h.nativeReconcile(a)
	latest := map[string]*domain.ExceptionRecord{}
	for _, rec := range h.Exceptions.ListByAssignment(a.ID) {
		cur := latest[rec.LearnerID]
		if cur == nil || rec.HandledAt >= cur.HandledAt {
			latest[rec.LearnerID] = rec
		}
	}
	views := make([]exceptionView, 0, len(summary.Rows))
	for _, row := range summary.Rows {
		if row.Status == "submitted" {
			continue
		}
		kind := domain.ExceptionKindMissing
		if row.Status == "outside_roster" {
			kind = domain.ExceptionKindOutsideRoster
		} else if learner, found := h.Learners.Get(row.LearnerID); !found || strings.TrimSpace(learner.UserID) == "" {
			kind = domain.ExceptionKindUnbound
		}
		item := exceptionView{
			AssignmentID: a.ID,
			ClassID:      a.ClassID,
			LearnerID:    row.LearnerID,
			LearnerName:  row.Name,
			Kind:         kind,
			Status:       domain.ExceptionStatusOpen,
			LatestURL:    row.LatestURL,
		}
		if rec, found := latest[row.LearnerID]; found {
			item.Status = domain.ExceptionStatusHandled
			item.Resolution = rec.Resolution
			item.Note = rec.Note
			item.HandledBy = rec.HandledBy
			item.HandledByName = rec.HandledByName
			item.HandledAt = rec.HandledAt
		}
		views = append(views, item)
	}
	return views
}

// MySubmissions GET /me/submissions：当前学员查看自己的提交（可带 class_id）。
// 未绑定 learner 返回空数组 []，不返回 null。
func (h *AssignmentHandler) MySubmissions(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeJSON(w, http.StatusOK, []domain.Submission{})
		return
	}
	classID := strings.TrimSpace(r.URL.Query().Get("class_id"))
	rows := h.Submissions.ListByLearner(learner.ID, classID)
	if rows == nil {
		rows = []domain.Submission{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// canReadClass 判定已登录用户是否可读本班作业：管理员、本班在任角色成员，
// 或本班有学籍（Enrollment）的学员。未入班/未绑定 403，匿名 401。
func (h *AssignmentHandler) canReadClass(user identity.User, classID string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		return false
	}
	if h.Grants != nil && h.Grants.Authorize(learner.ID, classID) {
		return true
	}
	return h.isEnrolled(learner.ID, classID)
}

// isEnrolled 判定 learner 是否在该班学籍名单内（学籍是名单唯一权威）。
func (h *AssignmentHandler) isEnrolled(learnerID, classID string) bool {
	if h.Enrollments == nil || learnerID == "" || classID == "" {
		return false
	}
	for _, e := range h.Enrollments.ByLearner(learnerID) {
		if e.ClassID == classID {
			return true
		}
	}
	return false
}

// authorizeForClass 对已认证 user（平台管理员或本班有效班级管理员）授权，
// 用于路径里 classID 来自 body/path 的场景。
func (h *AssignmentHandler) authorizeForClass(w http.ResponseWriter, r *http.Request,
	user identity.User, classID string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return false
	}
	if h.Grants == nil || !h.Grants.Authorize(learner.ID, classID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a class admin for this class")
		return false
	}
	return true
}

func (h *AssignmentHandler) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrAssignmentNotFound):
		writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
	case errors.Is(err, store.ErrClassExists):
		writeError(w, http.StatusConflict, codeAssignmentAlreadyExists, "assignment id exists")
	default:
		writeError(w, http.StatusInternalServerError, codeAssignmentNotSaved, "assignment not saved")
	}
}

func actorRef(user *identity.User, learner *domain.Learner) string {
	if learner != nil && learner.ID != "" {
		return learner.ID
	}
	if user != nil {
		return user.Sub
	}
	return ""
}
