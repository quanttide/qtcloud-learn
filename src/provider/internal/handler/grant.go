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

// AdminGrantHandler 提供班级管理员授权的读取、授予、收回与「我的被授权班级」查询。
type AdminGrantHandler struct {
	Store    *store.GrantStore
	Classes  *store.ClassStore
	Learners *store.LearnerStore
	Auth     *identity.Client
}

func NewAdminGrantHandler(g *store.GrantStore, classes *store.ClassStore,
	learners *store.LearnerStore, auth *identity.Client) *AdminGrantHandler {
	return &AdminGrantHandler{Store: g, Classes: classes, Learners: learners, Auth: auth}
}

// ListByClass GET /classes/{id}/admins：平台管理员读本班授权记录（含已收回）。
func (h *AdminGrantHandler) ListByClass(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	rows := h.Store.ListByClass(classID)
	if rows == nil {
		rows = []*domain.ClassAdminGrant{}
	}
	writeJSON(w, http.StatusOK, rows)
}

type grantRequest struct {
	LearnerID string `json:"learner_id"`
}

// Create POST /classes/{id}/admins：平台管理员授予某学习者本班班级管理员权限。
func (h *AdminGrantHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required to grant class admin")
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	var req grantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	learnerID := strings.TrimSpace(req.LearnerID)
	if learnerID == "" {
		writeError(w, http.StatusBadRequest, codeLearnerIDRequired, "learner_id required")
		return
	}
	if _, found := h.Learners.Get(learnerID); !found {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	grant, err := h.Store.Create(&domain.ClassAdminGrant{
		ClassID:   classID,
		LearnerID: learnerID,
		GrantedBy: user.Sub,
	})
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, grant)
}

// Revoke POST /admins/{id}/revoke：平台管理员收回授权。
func (h *AdminGrantHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required to revoke class admin")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	revoked, err := h.Store.Revoke(id, user.Sub)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, revoked)
}

// Me GET /me/admin-classes：当前账号的有效班级管理员授权列表；未绑定学习者返回空数组。
func (h *AdminGrantHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeJSON(w, http.StatusOK, []*domain.ClassAdminGrant{})
		return
	}
	rows := h.Store.ActiveByLearner(learner.ID)
	if rows == nil {
		rows = []*domain.ClassAdminGrant{}
	}
	writeJSON(w, http.StatusOK, rows)
}

func (h *AdminGrantHandler) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrGrantNotFound):
		writeError(w, http.StatusNotFound, codeGrantNotFound, "class admin grant not found")
	case errors.Is(err, store.ErrGrantExists):
		writeError(w, http.StatusConflict, codeGrantExists, "active class admin grant already exists")
	case errors.Is(err, store.ErrGrantAlreadyRevoked):
		writeError(w, http.StatusConflict, codeGrantAlreadyRevoked, "class admin grant already revoked")
	case errors.Is(err, store.ErrGrantInvalid):
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class_id and learner_id required")
	default:
		writeError(w, http.StatusInternalServerError, codeGrantNotSaved, "class admin grant not saved")
	}
}
