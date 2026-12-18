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

// ClassHandler 提供班级读写：读公开，写需身份云 role=admin。
type ClassHandler struct {
	Store *store.ClassStore
	Auth  *identity.Client
}

func NewClassHandler(s *store.ClassStore, auth *identity.Client) *ClassHandler {
	return &ClassHandler{Store: s, Auth: auth}
}

// List GET /classes：公开只读。
func (h *ClassHandler) List(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.ListSorted())
}

// Get GET /classes/{id}：公开只读。
func (h *ClassHandler) Get(w http.ResponseWriter, r *http.Request) {
	class, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "class not found"})
		return
	}
	writeJSON(w, http.StatusOK, class)
}

// Create POST /classes：管理员新建班级。
func (h *ClassHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}

	var class domain.Class
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&class); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if msg := validateClass(&class); msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
		return
	}
	created, err := h.Store.Create(&class)
	if err != nil {
		if errors.Is(err, store.ErrClassExists) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "class already exists"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "class not saved"})
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// Update PUT /classes/{id}：管理员局部更新；状态回退或跳级返回 409 并附当前状态。
func (h *ClassHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "class id required"})
		return
	}
	var patch store.ClassPatch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	updated, err := h.Store.UpdateClass(id, patch)
	if err != nil {
		var transitionErr *store.ClassTransitionError
		switch {
		case errors.Is(err, store.ErrClassNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "class not found"})
		case errors.Is(err, store.ErrInvalidClassStatus):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid status"})
		case errors.Is(err, store.ErrInvalidClassPatch):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		case errors.As(err, &transitionErr):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error":  "invalid status transition",
				"status": string(transitionErr.From),
			})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "class not saved"})
		}
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Delete DELETE /classes/{id}：管理员删除班级。
func (h *ClassHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}
	if !h.Store.Delete(r.PathValue("id")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "class not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateClass(class *domain.Class) string {
	if strings.TrimSpace(class.ID) == "" {
		return "id is required"
	}
	if strings.TrimSpace(class.Course) == "" {
		return "course is required"
	}
	if strings.TrimSpace(class.Name) == "" {
		return "name is required"
	}
	if _, ok := domain.ClassStatusRank(class.Status); !ok {
		return "invalid status"
	}
	return ""
}
