package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// GraduationHandler 处理班级结业记录（与 Entitlement 分开存，结业不自动改资格）。
type GraduationHandler struct {
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Graduations *store.GraduationStore
	Grants      *store.GrantStore
	Auth        *identity.Client
}

func NewGraduationHandler(classes *store.ClassStore, learners *store.LearnerStore,
	graduations *store.GraduationStore, grants *store.GrantStore, auth *identity.Client) *GraduationHandler {
	return &GraduationHandler{Classes: classes, Learners: learners, Graduations: graduations, Grants: grants, Auth: auth}
}

type graduationRequest struct {
	LearnerID  string `json:"learner_id"`
	Conclusion string `json:"conclusion"`
	Note       string `json:"note"`
}

// Create POST /classes/{id}/graduations：管理员写结业记录。
func (h *GraduationHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if classID == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class id required")
		return
	}
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if !h.authorizeManageClass(w, r, user, classID) {
		return
	}
	if rejectArchivedClass(w, h.Classes, classID) {
		return
	}
	var req graduationRequest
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
	if _, exists := h.Learners.Get(learnerID); !exists {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	conclusion := strings.TrimSpace(req.Conclusion)
	if !domain.IsValidGraduationConclusion(conclusion) {
		writeError(w, http.StatusBadRequest, codeInvalidGraduationConclusion, "invalid conclusion")
		return
	}
	created, err := h.Graduations.Create(&domain.Graduation{
		ClassID:    classID,
		LearnerID:  learnerID,
		Conclusion: conclusion,
		Note:       strings.TrimSpace(req.Note),
		RecordedBy: examActor(user),
	})
	if err != nil {
		if errors.Is(err, store.ErrGraduationExists) {
			writeError(w, http.StatusConflict, codeGraduationNotSaved, "graduation exists")
			return
		}
		writeError(w, http.StatusInternalServerError, codeGraduationNotSaved, "graduation not saved")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// List GET /classes/{id}/graduations：管理员读结业记录。
func (h *GraduationHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if classID == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class id required")
		return
	}
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if !h.authorizeManageClass(w, r, user, classID) {
		return
	}
	rows := h.Graduations.ListByClass(classID)
	if rows == nil {
		rows = []*domain.Graduation{}
	}
	writeJSON(w, http.StatusOK, rows)
}

func (h *GraduationHandler) authorizeManageClass(w http.ResponseWriter, r *http.Request, user identity.User, classID string) bool {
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
