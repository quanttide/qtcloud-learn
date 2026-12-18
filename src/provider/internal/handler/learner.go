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

// LearnerHandler 提供 Learner 的读写：读公开，写需身份云 role=admin。
// 展示字段（name / badge / note）随学习者保存，服务作品合集等学员侧投影。
type LearnerHandler struct {
	Store *store.LearnerStore
	Auth  *identity.Client
}

func NewLearnerHandler(s *store.LearnerStore, auth *identity.Client) *LearnerHandler {
	return &LearnerHandler{Store: s, Auth: auth}
}

// List GET /learners：公开只读，按 id 排序。
func (h *LearnerHandler) List(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.ListSorted())
}

// Get GET /learners/{id}：公开只读。
func (h *LearnerHandler) Get(w http.ResponseWriter, r *http.Request) {
	l, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// Create POST /learners：管理员新建学习者；id 可省略（自动生成）或显式提供。
func (h *LearnerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	var learner domain.Learner
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&learner); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if strings.TrimSpace(learner.ID) != "" && strings.TrimSpace(learner.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}
	created, err := h.Store.Create(&learner)
	if err != nil {
		if errors.Is(err, store.ErrLearnerExists) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "learner already exists"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "learner not saved"})
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// Update PUT /learners/{id}：管理员局部更新（合并语义），未出现字段保持不变。
func (h *LearnerHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	id := r.PathValue("id")
	existing, ok := h.Store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	merged, err := mergeJSON(existing, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	var learner domain.Learner
	if err := json.Unmarshal(merged, &learner); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	learner.ID = id
	updated, ok := h.Store.Update(&learner)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Delete DELETE /learners/{id}：管理员删除学习者。
func (h *LearnerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	if !h.Store.Delete(r.PathValue("id")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *LearnerHandler) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return false
	}
	if !isAdmin(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return false
	}
	return true
}
