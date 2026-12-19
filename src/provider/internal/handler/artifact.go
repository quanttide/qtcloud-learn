package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/crud"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// ArtifactHandler 提供学生作品：读公开（可按 learner_id / class_id / class_name 筛选），
// 写需身份云 role=admin。
type ArtifactHandler struct {
	Store *store.LearnArtifactStore
	Auth  *identity.Client
	crud  *crud.Handler[domain.LearnArtifact]
}

func NewArtifactHandler(s *store.LearnArtifactStore, auth *identity.Client) *ArtifactHandler {
	h := &ArtifactHandler{Store: s, Auth: auth}
	h.crud = crud.NewHandler[domain.LearnArtifact](artifactRepo{s: s}, crud.Options[domain.LearnArtifact]{
		Envelope:   httpx.Flat,
		MergePatch: true,
		Validate: func(a *domain.LearnArtifact) error {
			if msg := validateArtifact(a); msg != "" {
				return errors.New(msg)
			}
			return nil
		},
		Mapper: errorMapperFunc(artifactHTTPError),
	})
	return h
}

func artifactHTTPError(err error) (int, string, string) {
	var ve *crud.ValidationError
	switch {
	case errors.Is(err, store.ErrArtifactExists):
		return http.StatusConflict, "artifact already exists", "artifact already exists"
	case errors.Is(err, corestorage.ErrNotFound):
		return http.StatusNotFound, "artifact not found", "artifact not found"
	case errors.Is(err, crud.ErrInvalidBody):
		return http.StatusBadRequest, "invalid body", "invalid body"
	case errors.As(err, &ve):
		return http.StatusBadRequest, ve.Msg, ve.Msg
	default:
		return http.StatusInternalServerError, "artifact not saved", "artifact not saved"
	}
}

type artifactRepo struct {
	s *store.LearnArtifactStore
}

func (r artifactRepo) List() ([]*domain.LearnArtifact, error) {
	return r.s.ListFiltered("", "", ""), nil
}

func (r artifactRepo) Get(id string) (*domain.LearnArtifact, error) {
	a, ok := r.s.Get(id)
	if !ok {
		return nil, corestorage.ErrNotFound
	}
	return a, nil
}

func (r artifactRepo) Create(a *domain.LearnArtifact) (*domain.LearnArtifact, error) {
	return r.s.Create(a)
}

func (r artifactRepo) Update(id string, a *domain.LearnArtifact) (*domain.LearnArtifact, error) {
	a.ID = id
	updated, ok := r.s.Update(a)
	if !ok {
		return nil, corestorage.ErrNotFound
	}
	return updated, nil
}

func (r artifactRepo) Delete(id string) error {
	if !r.s.Delete(id) {
		return corestorage.ErrNotFound
	}
	return nil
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
func (h *ArtifactHandler) Get(w http.ResponseWriter, r *http.Request) { h.crud.Get(w, r) }

// Create POST /artifacts：管理员新建作品（id 由调用方提供）。
func (h *ArtifactHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Create(w, r)
}

// Update PUT /artifacts/{id}：管理员局部更新作品（合并语义）。
func (h *ArtifactHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Update(w, r)
}

// Delete DELETE /artifacts/{id}：管理员删除作品。
func (h *ArtifactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Delete(w, r)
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
