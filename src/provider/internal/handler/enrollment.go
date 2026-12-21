package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// EnrollmentHandler 处理班级报名：学员报名自己，管理员可查看名单与计数，
// 报名本人读写自己的课时完成度。
type EnrollmentHandler struct {
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Progress    *store.ProgressStore
	Auth        *identity.Client
}

func NewEnrollmentHandler(classes *store.ClassStore, learners *store.LearnerStore, enrollments *store.EnrollmentStore, progress *store.ProgressStore, auth *identity.Client) *EnrollmentHandler {
	return &EnrollmentHandler{Classes: classes, Learners: learners, Enrollments: enrollments, Progress: progress, Auth: auth}
}

// enrollmentView 是报名的对外表示：在领域模型之外补一个对外标识 id
// （{class_id}:{learner_id}），课时进度等按报名寻址的接口用它。
type enrollmentView struct {
	ID string `json:"id"`
	domain.Enrollment
}

func viewEnrollment(e domain.Enrollment) enrollmentView {
	return enrollmentView{ID: store.EnrollmentID(e.ClassID, e.LearnerID), Enrollment: e}
}

func viewEnrollments(rows []domain.Enrollment) []enrollmentView {
	views := make([]enrollmentView, 0, len(rows))
	for _, row := range rows {
		views = append(views, viewEnrollment(row))
	}
	return views
}

type enrollResponse struct {
	Enrollment enrollmentView `json:"enrollment"`
	Created    bool           `json:"created"`
}

// Enroll POST /classes/{id}/enrollments：当前登录学员报名自己（幂等）。
func (h *EnrollmentHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if classID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "class id required"})
		return
	}
	class, ok := h.Classes.Get(classID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "class not found"})
		return
	}
	if class.Status != domain.ClassStatusRecruiting {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error":  "class not open for enrollment",
			"status": string(class.Status),
		})
		return
	}

	learner := h.Learners.EnsureByUserID(user.Sub)
	row, created, err := h.Enrollments.Enroll(domain.Enrollment{
		ClassID:   classID,
		LearnerID: learner.ID,
		Username:  user.Username,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "enrollment not saved"})
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, enrollResponse{Enrollment: viewEnrollment(row), Created: created})
}

type enrollmentListResponse struct {
	Enrollments []enrollmentView `json:"enrollments"`
}

type adminEnrollmentListResponse struct {
	Enrollments []enrollmentView `json:"enrollments"`
	Counts      map[string]int   `json:"counts"`
}

// List GET /enrollments：普通用户看自己的报名；管理员可按 class_id 查看名单与计数。
func (h *EnrollmentHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if isAdmin(user) {
		classID := strings.TrimSpace(r.URL.Query().Get("class_id"))
		writeJSON(w, http.StatusOK, adminEnrollmentListResponse{
			Enrollments: viewEnrollments(h.Enrollments.List(classID)),
			Counts:      h.Enrollments.Counts(),
		})
		return
	}
	learner, ok := h.Learners.FindByUserID(user.Sub)
	if !ok {
		writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: []enrollmentView{}})
		return
	}
	writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: viewEnrollments(h.Enrollments.ByLearner(learner.ID))})
}

type adminEnrollRequest struct {
	ClassID   string `json:"class_id"`
	UserID    string `json:"user_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
}

// AdminImport POST /admin/enrollments：管理员导入既有报名（迁移用，幂等，不受招生状态限制）。
func (h *EnrollmentHandler) AdminImport(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}
	var req adminEnrollRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if strings.TrimSpace(req.ClassID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "class_id is required"})
		return
	}
	if strings.TrimSpace(req.UserID) == "" && strings.TrimSpace(req.LearnerID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "learner_id or user_id is required"})
		return
	}
	if _, ok := h.Classes.Get(req.ClassID); !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "class not found"})
		return
	}
	var learner *domain.Learner
	if id := strings.TrimSpace(req.LearnerID); id != "" {
		found, ok := h.Learners.Get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "learner not found"})
			return
		}
		learner = found
	} else {
		learner = h.Learners.EnsureByUserID(req.UserID)
	}
	row, created, err := h.Enrollments.Enroll(domain.Enrollment{
		ClassID:   req.ClassID,
		LearnerID: learner.ID,
		Username:  req.Username,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "enrollment not saved"})
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, enrollResponse{Enrollment: viewEnrollment(row), Created: created})
}
