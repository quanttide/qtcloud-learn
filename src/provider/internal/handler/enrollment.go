package handler

import (
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// EnrollmentHandler 处理班级报名：学员报名自己，管理员可查看名单与计数。
type EnrollmentHandler struct {
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Auth        *identity.Client
}

func NewEnrollmentHandler(classes *store.ClassStore, learners *store.LearnerStore, enrollments *store.EnrollmentStore, auth *identity.Client) *EnrollmentHandler {
	return &EnrollmentHandler{Classes: classes, Learners: learners, Enrollments: enrollments, Auth: auth}
}

type enrollResponse struct {
	Enrollment domain.Enrollment `json:"enrollment"`
	Created    bool              `json:"created"`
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
	writeJSON(w, status, enrollResponse{Enrollment: row, Created: created})
}

type enrollmentListResponse struct {
	Enrollments []domain.Enrollment `json:"enrollments"`
}

type adminEnrollmentListResponse struct {
	Enrollments []domain.Enrollment `json:"enrollments"`
	Counts      map[string]int      `json:"counts"`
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
			Enrollments: h.Enrollments.List(classID),
			Counts:      h.Enrollments.Counts(),
		})
		return
	}
	learner, ok := h.Learners.FindByUserID(user.Sub)
	if !ok {
		writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: []domain.Enrollment{}})
		return
	}
	writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: h.Enrollments.ByLearner(learner.ID)})
}
