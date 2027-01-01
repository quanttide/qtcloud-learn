package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// ExamHandler 处理考试对象、四步提交、逐条判定与资格。
type ExamHandler struct {
	Exams        *store.ExaminationStore
	Submissions  *store.ExamSubmissionStore
	Grades       *store.ExamGradeStore
	Entitlements *store.EntitlementStore
	Assignments  *store.AssignmentStore
	Classes      *store.ClassStore
	Learners     *store.LearnerStore
	Enrollments  *store.EnrollmentStore
	Grants       *store.GrantStore
	Auth         *identity.Client

	submissionMu sync.Mutex
}

func NewExamHandler(exams *store.ExaminationStore, submissions *store.ExamSubmissionStore,
	grades *store.ExamGradeStore, entitlements *store.EntitlementStore,
	assignments *store.AssignmentStore, classes *store.ClassStore, learners *store.LearnerStore,
	enrollments *store.EnrollmentStore, grants *store.GrantStore, auth *identity.Client) *ExamHandler {
	return &ExamHandler{
		Exams: exams, Submissions: submissions, Grades: grades, Entitlements: entitlements,
		Assignments: assignments, Classes: classes, Learners: learners,
		Enrollments: enrollments, Grants: grants, Auth: auth,
	}
}

type examRequest struct {
	ID             string            `json:"id"`
	ClassID        string            `json:"class_id"`
	AssignmentID   string            `json:"assignment_id"`
	CourseID       string            `json:"course_id"`
	CourseVersion  string            `json:"course_version"`
	CriteriaSource string            `json:"criteria_source"`
	LessonIDs      []string          `json:"lesson_ids"`
	AttemptsLimit  int               `json:"attempts_limit"`
	Window         domain.ExamWindow `json:"window"`
	Status         string            `json:"status"`
}

type examPatch struct {
	ID             string             `json:"id"`
	ClassID        *string            `json:"class_id"`
	AssignmentID   *string            `json:"assignment_id"`
	CourseID       *string            `json:"course_id"`
	CourseVersion  *string            `json:"course_version"`
	CriteriaSource *string            `json:"criteria_source"`
	LessonIDs      *[]string          `json:"lesson_ids"`
	AttemptsLimit  *int               `json:"attempts_limit"`
	Window         *domain.ExamWindow `json:"window"`
	Status         *string            `json:"status"`
}

func normalizeLessonIDs(ids []string) ([]string, bool) {
	out := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, false
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, len(out) > 0
}

// validateExamFields 校验考试自身字段；课时目录在课程云，provider 只校验 lesson_ids 非空。
func validateExamFields(e *domain.Examination) (string, string) {
	e.ClassID = strings.TrimSpace(e.ClassID)
	e.CourseID = strings.TrimSpace(e.CourseID)
	if e.ClassID == "" {
		return codeInvalidExam, "class_id required"
	}
	if e.CourseID == "" {
		return codeInvalidExam, "course_id required"
	}
	ids, ok := normalizeLessonIDs(e.LessonIDs)
	if !ok {
		return codeInvalidExam, "lesson_ids required"
	}
	e.LessonIDs = ids
	if e.AttemptsLimit < 0 {
		return codeInvalidExam, "attempts_limit must be positive"
	}
	if e.AttemptsLimit == 0 {
		e.AttemptsLimit = 1
	}
	if e.Status == "" {
		e.Status = domain.ExamStatusDraft
	}
	if !domain.IsValidExamStatus(e.Status) {
		return codeInvalidExamStatus, "invalid exam status"
	}
	if !domain.ValidateExamWindow(e.Window) {
		return codeInvalidExamWindow, "invalid exam window"
	}
	return "", ""
}

// CreateExam POST /exams：平台管理员或本班有效班级管理员建考试。
func (h *ExamHandler) CreateExam(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	var req examRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	e := &domain.Examination{
		ID:             strings.TrimSpace(req.ID),
		ClassID:        strings.TrimSpace(req.ClassID),
		AssignmentID:   strings.TrimSpace(req.AssignmentID),
		CourseID:       strings.TrimSpace(req.CourseID),
		CourseVersion:  strings.TrimSpace(req.CourseVersion),
		CriteriaSource: strings.TrimSpace(req.CriteriaSource),
		LessonIDs:      req.LessonIDs,
		AttemptsLimit:  req.AttemptsLimit,
		Window:         req.Window,
		Status:         strings.TrimSpace(req.Status),
	}
	if e.ClassID == "" {
		writeError(w, http.StatusBadRequest, codeInvalidExam, "class_id required")
		return
	}
	if _, exists := h.Classes.Get(e.ClassID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if !h.authorizeManageClass(w, r, user, e.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, e.ClassID) {
		return
	}
	if code, msg := validateExamFields(e); msg != "" {
		writeError(w, http.StatusBadRequest, code, msg)
		return
	}
	if e.AssignmentID != "" {
		a, exists := h.Assignments.Get(e.AssignmentID)
		if !exists {
			writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
			return
		}
		if a.ClassID != e.ClassID {
			writeError(w, http.StatusBadRequest, codeInvalidExam, "assignment belongs to another class")
			return
		}
		a.Type = domain.AssignmentTypeExam
		if _, err := h.Assignments.Update(a); err != nil {
			writeError(w, http.StatusInternalServerError, codeAssignmentNotSaved, "assignment not saved")
			return
		}
	}
	created, err := h.Exams.Create(e)
	if err != nil {
		if errors.Is(err, store.ErrExamExists) {
			writeError(w, http.StatusConflict, codeExamAlreadyExists, "exam already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, codeExamNotSaved, "exam not saved")
		return
	}
	if created.CourseVersion != "" {
		if _, err := h.Entitlements.ExpireCourseVersion(created.CourseID, created.CourseVersion, examActor(user), "课程版本变更"); err != nil {
			writeError(w, http.StatusInternalServerError, codeEntitlementNotSaved, "entitlement not saved")
			return
		}
	}
	writeJSON(w, http.StatusCreated, created)
}

// ListExams GET /exams：管理员看全部，可按 class_id 过滤；班级管理员看被授权班级的考试。
func (h *ExamHandler) ListExams(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.URL.Query().Get("class_id"))
	if classID != "" {
		if _, exists := h.Classes.Get(classID); !exists {
			writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
			return
		}
		if !h.authorizeManageClass(w, r, user, classID) {
			return
		}
		writeJSON(w, http.StatusOK, h.Exams.ListByClass(classID))
		return
	}
	if isAdmin(user) {
		writeJSON(w, http.StatusOK, h.Exams.List())
		return
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return
	}
	allowed := map[string]bool{}
	if h.Grants != nil {
		for _, g := range h.Grants.ActiveByLearner(learner.ID) {
			allowed[g.ClassID] = true
		}
	}
	rows := make([]*domain.Examination, 0)
	for _, row := range h.Exams.List() {
		if allowed[row.ClassID] {
			rows = append(rows, row)
		}
	}
	writeJSON(w, http.StatusOK, rows)
}

// GetExam GET /exams/{id}：本班成员、本班班级管理员与平台管理员可读。
func (h *ExamHandler) GetExam(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	e, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if !h.canReadClass(user, e.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// UpdateExam PUT/PATCH /exams/{id}：平台管理员或本班班级管理员更新考试。
func (h *ExamHandler) UpdateExam(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	existing, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if !h.authorizeManageClass(w, r, user, existing.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, existing.ClassID) {
		return
	}
	var patch examPatch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	updated := *existing
	if patch.ClassID != nil {
		updated.ClassID = strings.TrimSpace(*patch.ClassID)
		if _, exists := h.Classes.Get(updated.ClassID); !exists {
			writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
			return
		}
		if updated.ClassID != existing.ClassID && !h.authorizeManageClass(w, r, user, updated.ClassID) {
			return
		}
	}
	if patch.AssignmentID != nil {
		updated.AssignmentID = strings.TrimSpace(*patch.AssignmentID)
	}
	if patch.CourseID != nil {
		updated.CourseID = strings.TrimSpace(*patch.CourseID)
	}
	if patch.CourseVersion != nil {
		updated.CourseVersion = strings.TrimSpace(*patch.CourseVersion)
	}
	if patch.CriteriaSource != nil {
		updated.CriteriaSource = strings.TrimSpace(*patch.CriteriaSource)
	}
	if patch.LessonIDs != nil {
		updated.LessonIDs = *patch.LessonIDs
	}
	if patch.AttemptsLimit != nil {
		updated.AttemptsLimit = *patch.AttemptsLimit
	}
	if patch.Window != nil {
		updated.Window = *patch.Window
	}
	if patch.Status != nil {
		updated.Status = strings.TrimSpace(*patch.Status)
	}
	if code, msg := validateExamFields(&updated); msg != "" {
		writeError(w, http.StatusBadRequest, code, msg)
		return
	}
	if updated.AssignmentID != "" {
		a, exists := h.Assignments.Get(updated.AssignmentID)
		if !exists {
			writeError(w, http.StatusNotFound, codeAssignmentNotFound, "assignment not found")
			return
		}
		if a.ClassID != updated.ClassID {
			writeError(w, http.StatusBadRequest, codeInvalidExam, "assignment belongs to another class")
			return
		}
		a.Type = domain.AssignmentTypeExam
		if _, err := h.Assignments.Update(a); err != nil {
			writeError(w, http.StatusInternalServerError, codeAssignmentNotSaved, "assignment not saved")
			return
		}
	}
	saved, err := h.Exams.Update(&updated)
	if err != nil {
		if errors.Is(err, store.ErrExamNotFound) {
			writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
			return
		}
		writeError(w, http.StatusInternalServerError, codeExamNotSaved, "exam not saved")
		return
	}
	if saved.CourseVersion != existing.CourseVersion || saved.CourseID != existing.CourseID {
		if _, err := h.Entitlements.ExpireCourseVersion(saved.CourseID, saved.CourseVersion, examActor(user), "课程版本变更"); err != nil {
			writeError(w, http.StatusInternalServerError, codeEntitlementNotSaved, "entitlement not saved")
			return
		}
	}
	writeJSON(w, http.StatusOK, saved)
}

type examSubmissionRequest struct {
	Step    string             `json:"step"`
	Round   int                `json:"round"`
	Payload domain.ExamPayload `json:"payload"`
}

// CreateExamSubmission POST /exams/{id}/submissions：登录学员在考试窗口内按步骤提交，每轮留档。
func (h *ExamHandler) CreateExamSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	e, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if rejectArchivedClass(w, h.Classes, e.ClassID) {
		return
	}
	if e.Status != domain.ExamStatusOpen {
		writeError(w, http.StatusConflict, codeExamNotOpen, fmt.Sprintf("exam is %s, not open", e.Status))
		return
	}
	now := time.Now().UTC()
	openAt, errOpen := time.Parse(time.RFC3339, strings.TrimSpace(e.Window.Open))
	closeAt, errClose := time.Parse(time.RFC3339, strings.TrimSpace(e.Window.Close))
	if errOpen != nil || errClose != nil || now.Before(openAt) || now.After(closeAt) {
		writeError(w, http.StatusConflict, codeExamWindowClosed, "exam window is closed")
		return
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return
	}
	if !h.isEnrolled(learner.ID, e.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not enrolled in this class")
		return
	}
	var req examSubmissionRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	step := strings.TrimSpace(req.Step)
	if !domain.IsValidExamStep(step) {
		writeError(w, http.StatusBadRequest, codeInvalidExamStep, "invalid exam step")
		return
	}
	// 同一 exam + learner + step 的轮次检查与写入串行化，避免并发提交出现重复 round。
	h.submissionMu.Lock()
	defer h.submissionMu.Unlock()
	count := h.Submissions.CountByExamLearnerStep(e.ID, learner.ID, step)
	if count >= e.AttemptsLimit {
		writeError(w, http.StatusConflict, codeExamAttemptsExhausted, "exam attempts exhausted")
		return
	}
	round := count + 1
	if req.Round != 0 {
		if req.Round != round {
			if h.Submissions.RoundExists(e.ID, learner.ID, step, req.Round) {
				writeError(w, http.StatusConflict, codeExamRoundExists, "exam round already submitted")
				return
			}
			if req.Round > e.AttemptsLimit {
				writeError(w, http.StatusConflict, codeExamAttemptsExhausted, "exam attempts exhausted")
				return
			}
			writeError(w, http.StatusBadRequest, codeInvalidExam, "round must be next round")
			return
		}
	}
	sub, err := h.Submissions.Create(&domain.ExamSubmission{
		ExamID:    e.ID,
		LearnerID: learner.ID,
		Step:      step,
		Round:     round,
		Payload:   req.Payload,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeExamSubmissionNotSaved, "exam submission not saved")
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

// ListExamSubmissions GET /exams/{id}/submissions：管理方看全部，学员只看自己的。
func (h *ExamHandler) ListExamSubmissions(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	e, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if !h.canReadClass(user, e.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	rows := h.Submissions.ListByExam(e.ID)
	learnerID := strings.TrimSpace(r.URL.Query().Get("learner_id"))
	if !isAdmin(user) && !h.hasGrant(user, e.ClassID) {
		learner, found := h.Learners.FindByUserID(user.Sub)
		if !found {
			rows = []*domain.ExamSubmission{}
		} else {
			learnerID = learner.ID
		}
	}
	if learnerID != "" {
		filtered := make([]*domain.ExamSubmission, 0)
		for _, row := range rows {
			if row.LearnerID == learnerID {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	if rows == nil {
		rows = []*domain.ExamSubmission{}
	}
	writeJSON(w, http.StatusOK, rows)
}

type examGradeRequest struct {
	LearnerID  string             `json:"learner_id"`
	Checks     []domain.ExamCheck `json:"checks"`
	Conclusion string             `json:"conclusion"`
	Grader     string             `json:"grader"`
}

// CreateExamGrade POST /exams/{id}/grades：逐条判定与结论；改判追加 history。
func (h *ExamHandler) CreateExamGrade(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	e, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if !h.authorizeManageClass(w, r, user, e.ClassID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, e.ClassID) {
		return
	}
	var req examGradeRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	learnerID := strings.TrimSpace(req.LearnerID)
	if learnerID == "" {
		writeError(w, http.StatusBadRequest, codeLearnerIDRequired, "learner_id required")
		return
	}
	if _, ok := h.Learners.Get(learnerID); !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	conclusion := strings.TrimSpace(req.Conclusion)
	if !domain.ValidateExamGrade(req.Checks, conclusion) {
		writeError(w, http.StatusBadRequest, codeInvalidExamGrade, "invalid exam grade")
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	grader := user.Username
	if grader == "" {
		grader = user.Sub
	}
	existing, found := h.Grades.FindByExamLearner(e.ID, learnerID)
	var saved *domain.ExamGrade
	status := http.StatusCreated
	if found {
		history := append([]domain.ExamGradeHistory{}, existing.History...)
		history = append(history, domain.ExamGradeHistory{
			Checks:     append([]domain.ExamCheck{}, existing.Checks...),
			Conclusion: existing.Conclusion,
			Grader:     existing.Grader,
			GradedAt:   existing.GradedAt,
		})
		existing.Checks = req.Checks
		existing.Conclusion = conclusion
		existing.Grader = grader
		existing.GradedAt = now
		existing.History = history
		var err error
		saved, err = h.Grades.Update(existing)
		if err != nil {
			writeError(w, http.StatusInternalServerError, codeExamGradeNotSaved, "exam grade not saved")
			return
		}
		status = http.StatusOK
	} else {
		var err error
		saved, err = h.Grades.Create(&domain.ExamGrade{
			ExamID:     e.ID,
			LearnerID:  learnerID,
			Checks:     req.Checks,
			Conclusion: conclusion,
			Grader:     grader,
			GradedAt:   now,
			History:    []domain.ExamGradeHistory{},
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, codeExamGradeNotSaved, "exam grade not saved")
			return
		}
	}
	if conclusion == domain.ExamConclusionPassed {
		if _, err := h.Entitlements.Grant(learnerID, e.CourseID, e.ID, e.CourseVersion, conclusion, grader, "考试通过"); err != nil {
			writeError(w, http.StatusInternalServerError, codeEntitlementNotSaved, "entitlement not saved")
			return
		}
	}
	writeJSON(w, status, saved)
}

// ListExamGrades GET /exams/{id}/grades：管理方看全部，学员只看自己的判定。
func (h *ExamHandler) ListExamGrades(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	e, exists := h.Exams.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeExamNotFound, "exam not found")
		return
	}
	if !h.canReadClass(user, e.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	rows := h.Grades.ListByExam(e.ID)
	if !isAdmin(user) && !h.hasGrant(user, e.ClassID) {
		learner, found := h.Learners.FindByUserID(user.Sub)
		if !found {
			rows = []*domain.ExamGrade{}
		} else {
			filtered := make([]*domain.ExamGrade, 0)
			for _, row := range rows {
				if row.LearnerID == learner.ID {
					filtered = append(filtered, row)
				}
			}
			rows = filtered
		}
	}
	if rows == nil {
		rows = []*domain.ExamGrade{}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].GradedAt != rows[j].GradedAt {
			return rows[i].GradedAt < rows[j].GradedAt
		}
		return rows[i].ID < rows[j].ID
	})
	writeJSON(w, http.StatusOK, rows)
}

// ListLearnerEntitlements GET /learners/{learnerSlug}/entitlements：对外只读资格。
func (h *ExamHandler) ListLearnerEntitlements(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("learnerSlug"))
	learner, ok := h.Learners.FindBySlug(slug)
	if !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	rows := h.Entitlements.ListByLearner(learner.ID)
	course := strings.TrimSpace(r.URL.Query().Get("course"))
	if course != "" {
		filtered := make([]*domain.Entitlement, 0)
		for _, row := range rows {
			if row.CourseID == course {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	if rows == nil {
		rows = []*domain.Entitlement{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// ListEntitlements GET /entitlements?course=：对外只读资格，按课程过滤（空则全部）。
func (h *ExamHandler) ListEntitlements(w http.ResponseWriter, r *http.Request) {
	course := strings.TrimSpace(r.URL.Query().Get("course"))
	rows := h.Entitlements.ListByCourse(course)
	if rows == nil {
		rows = []*domain.Entitlement{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// ListLearnerEntitlementHistory GET /learners/{learnerSlug}/entitlements/history?course=：
// 对内资格账本（事件列表，按时间升序）。
func (h *ExamHandler) ListLearnerEntitlementHistory(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("learnerSlug"))
	learner, ok := h.Learners.FindBySlug(slug)
	if !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	course := strings.TrimSpace(r.URL.Query().Get("course"))
	rows := h.Entitlements.ListEventsByLearner(learner.ID, course)
	if rows == nil {
		rows = []*domain.EntitlementEvent{}
	}
	writeJSON(w, http.StatusOK, rows)
}

type revokeEntitlementRequest struct {
	Reason string `json:"reason"`
}

// RevokeEntitlement POST /entitlements/{id}/revoke：管理员撤回当前有效资格（按当前 grant 事件 id），写 revoke 事件。
func (h *ExamHandler) RevokeEntitlement(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req revokeEntitlementRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		writeError(w, http.StatusBadRequest, codeReasonRequired, "reason required")
		return
	}
	ev, err := h.Entitlements.Revoke(id, examActor(user), reason)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrEntitlementNotFound):
			writeError(w, http.StatusNotFound, codeEntitlementNotFound, "entitlement not found")
		case errors.Is(err, store.ErrEntitlementNotActive):
			writeError(w, http.StatusConflict, codeEntitlementNotActive, "entitlement not active")
		default:
			writeError(w, http.StatusInternalServerError, codeEntitlementNotSaved, "entitlement not saved")
		}
		return
	}
	writeJSON(w, http.StatusOK, ev)
}

func examActor(user identity.User) string {
	if strings.TrimSpace(user.Username) != "" {
		return user.Username
	}
	return user.Sub
}

func (h *ExamHandler) hasGrant(user identity.User, classID string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		return false
	}
	return h.Grants != nil && h.Grants.Authorize(learner.ID, classID)
}

func (h *ExamHandler) authorizeManageClass(w http.ResponseWriter, r *http.Request, user identity.User, classID string) bool {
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

func (h *ExamHandler) canReadClass(user identity.User, classID string) bool {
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

func (h *ExamHandler) isEnrolled(learnerID, classID string) bool {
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
