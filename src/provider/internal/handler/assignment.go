package handler

import (
	"encoding/json"
	"errors"
	"net/http"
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
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Membership  *MembershipHandler
	Auth        *identity.Client
}

func NewAssignmentHandler(a *store.AssignmentStore, s *store.SubmissionStore,
	c *store.ClassStore, l *store.LearnerStore, e *store.EnrollmentStore,
	m *MembershipHandler, auth *identity.Client) *AssignmentHandler {
	return &AssignmentHandler{
		Assignments: a, Submissions: s, Classes: c, Learners: l,
		Enrollments: e, Membership: m, Auth: auth,
	}
}

type assignmentRequest struct {
	ClassID string `json:"class_id"`
	Title   string `json:"title"`
	Brief   string `json:"brief"`
	DueAt   string `json:"due_at"`
	Status  string `json:"status"`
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
	// 平台 admin 或本班有 assignment:manage 的班委可布置。
	if !h.authorizeForClass(w, r, user, classID, domain.ActionAssignmentManage) {
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, codeTitleRequired, "title required")
		return
	}
	var learner *domain.Learner
	if l, found := h.Learners.FindByUserID(user.Sub); found {
		learner = l
	}
	a, err := h.Assignments.Create(&domain.Assignment{
		ClassID:   classID,
		Title:     strings.TrimSpace(req.Title),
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
	if !h.authorizeForClass(w, r, user, a.ClassID, domain.ActionSubmissionReview) {
		return
	}
	writeJSON(w, http.StatusOK, h.Submissions.ListByAssignment(id))
}

// CreateSubmission POST /assignments/{id}/submissions：
// 有评审权限的班委可代登记；学员本人提交需匹配本人 learner（beta 先要求评审权限或本人）。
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
	var req submissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	learnerID := strings.TrimSpace(req.LearnerID)
	learnerName := strings.TrimSpace(req.LearnerName)

	// 权限：班委有 submission:review 可代任意学员登记；否则只能以本人 learner 提交。
	var selfLearner *domain.Learner
	if l, found := h.Learners.FindByUserID(user.Sub); found {
		selfLearner = l
	}
	canReview := isAdmin(user) || (selfLearner != nil &&
		h.Membership.Store.Authorize(selfLearner.ID, a.ClassID, domain.ActionSubmissionReview, time.Now()))

	if !canReview {
		if selfLearner == nil {
			writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
			return
		}
		if !h.isEnrolled(selfLearner.ID, a.ClassID) {
			writeError(w, http.StatusForbidden, codeClassForbidden, "not enrolled in this class")
			return
		}
		// 学员本人：忽略请求里的 learner_id/姓名，强制用登录会话对应的本人。
		learnerID = selfLearner.ID
		learnerName = selfLearner.Name
	}
	if learnerID == "" {
		writeError(w, http.StatusBadRequest, codeLearnerIDRequired, "learner_id required")
		return
	}
	sub, err := h.Submissions.Create(&domain.Submission{
		AssignmentID: id,
		ClassID:      a.ClassID,
		LearnerID:    learnerID,
		LearnerName:  learnerName,
		URL:          req.URL,
		Note:         req.Note,
	})
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

type reviewRequest struct {
	ReviewState string `json:"review_state"`
	ReviewNote  string `json:"review_note"`
}

// ReviewSubmission PATCH/POST /submissions/{id}/review：评审状态/备注。
// 先认证（未登录 401 先于资源 404，避免探测），再加载提交取班级做评审授权。
func (h *AssignmentHandler) ReviewSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req reviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	state := strings.TrimSpace(req.ReviewState)
	if state != domain.ReviewPending && state != domain.ReviewApproved && state != domain.ReviewChanges {
		writeError(w, http.StatusBadRequest, codeInvalidReviewState, "invalid review_state")
		return
	}
	sub, exists := h.Submissions.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeSubmissionNotFound, "submission not found")
		return
	}
	if !h.authorizeForClass(w, r, user, sub.ClassID, domain.ActionSubmissionReview) {
		return
	}
	sub.ReviewState = state
	sub.ReviewNote = req.ReviewNote
	updated, err := h.Submissions.Update(sub)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

type reconcileRequest struct {
	Roster      []domain.RosterEntry     `json:"roster"`
	Submissions []domain.SubmissionInput `json:"submissions"`
}

// Reconcile POST /classes/{id}/assignments/reconcile：
// 无状态核对（名单 + 粘贴的提交记录），返回四分类结果；班委有评审/工具权限即可。
// 认证与班级授权先于班级存在性查询，避免未登录探测班级是否存在。
func (h *AssignmentHandler) Reconcile(w http.ResponseWriter, r *http.Request) {
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, _, ok := h.Membership.AuthorizeClassAction(w, r, classID, domain.ActionSubmissionReview); !ok {
		return
	}
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	var req reconcileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	summary := domain.Reconcile(req.Roster, req.Submissions)
	writeJSON(w, http.StatusOK, summary)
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
	for _, m := range h.Membership.Store.CurrentForLearner(learner.ID, time.Now()) {
		if m.ClassID == classID {
			return true
		}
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

// authorizeForClass 对已认证 user（可能是 admin 或班委）按班级+动作授权，
// 用于路径里 classID 来自 body/path 而 AuthorizeClassAction 尚未拿到 class 的场景。
func (h *AssignmentHandler) authorizeForClass(w http.ResponseWriter, r *http.Request,
	user identity.User, classID, action string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return false
	}
	if !h.Membership.Store.Authorize(learner.ID, classID, action, time.Now()) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "action not permitted in this class")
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
