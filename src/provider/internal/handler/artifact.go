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

// ArtifactHandler 提供学生作品：读公开（可按 learner_id / class_id / class_name 筛选），
// 写需身份云 role=admin。
type ArtifactHandler struct {
	Store *store.LearnArtifactStore
	Auth  *identity.Client
}

func NewArtifactHandler(s *store.LearnArtifactStore, auth *identity.Client) *ArtifactHandler {
	return &ArtifactHandler{Store: s, Auth: auth}
}

// List GET /artifacts：公开只读，支持 learner_id / class_id / class_name 筛选。
func (h *ArtifactHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rows := h.Store.ListFiltered(
		strings.TrimSpace(q.Get("learner_id")),
		strings.TrimSpace(q.Get("class_id")),
		strings.TrimSpace(q.Get("class_name")),
	)
	writeJSON(w, http.StatusOK, rows)
}

// Get GET /artifacts/{id}：公开只读。
func (h *ArtifactHandler) Get(w http.ResponseWriter, r *http.Request) {
	a, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not found"})
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// Create POST /artifacts：管理员新建作品（id 由调用方提供）。
func (h *ArtifactHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	var artifact domain.LearnArtifact
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&artifact); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if msg := validateArtifact(&artifact); msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
		return
	}
	created, err := h.Store.Create(&artifact)
	if err != nil {
		if errors.Is(err, store.ErrArtifactExists) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "artifact already exists"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "artifact not saved"})
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// Update PUT /artifacts/{id}：管理员局部更新作品（合并语义）。
func (h *ArtifactHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	id := r.PathValue("id")
	existing, ok := h.Store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not found"})
		return
	}
	merged, err := mergeJSON(existing, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	var artifact domain.LearnArtifact
	if err := json.Unmarshal(merged, &artifact); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	artifact.ID = id
	if msg := validateArtifact(&artifact); msg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
		return
	}
	updated, ok := h.Store.Update(&artifact)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not found"})
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Delete DELETE /artifacts/{id}：管理员删除作品。
func (h *ArtifactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	if !h.Store.Delete(r.PathValue("id")) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ArtifactHandler) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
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

func validateArtifact(a *domain.LearnArtifact) string {
	required := []struct {
		name  string
		value string
	}{
		{"id", a.ID},
		{"learner_id", a.LearnerID},
		{"class_id", a.ClassID},
		{"title", a.Title},
		{"note", a.Note},
		{"state", a.State},
		{"url", a.URL},
	}
	for _, field := range required {
		if strings.TrimSpace(field.value) == "" {
			return field.name + " is required"
		}
	}
	return ""
}
