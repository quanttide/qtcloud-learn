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

// LearnerHandler 提供 Learner 的读写：读公开，写需身份云 role=admin。
// 展示字段（name / badge / note）随学习者保存，服务作品合集等学员侧投影。
type LearnerHandler struct {
	Store *store.LearnerStore
	Auth  *identity.Client
	crud  *crud.Handler[domain.Learner]
}

func NewLearnerHandler(s *store.LearnerStore, auth *identity.Client) *LearnerHandler {
	h := &LearnerHandler{Store: s, Auth: auth}
	h.crud = crud.NewHandler[domain.Learner](learnerRepo{s: s}, crud.Options[domain.Learner]{
		Envelope:   httpx.Flat,
		MergePatch: true,
		Validate: func(l *domain.Learner) error {
			if strings.TrimSpace(l.ID) != "" && strings.TrimSpace(l.Name) == "" {
				return errors.New("name is required")
			}
			return nil
		},
		Mapper: errorMapperFunc(learnerHTTPError),
	})
	return h
}

func learnerHTTPError(err error) (int, string, string) {
	var ve *crud.ValidationError
	switch {
	case errors.Is(err, store.ErrLearnerExists):
		return http.StatusConflict, "learner already exists", "learner already exists"
	case errors.Is(err, corestorage.ErrNotFound):
		return http.StatusNotFound, "not found", "not found"
	case errors.Is(err, crud.ErrInvalidBody):
		return http.StatusBadRequest, "invalid body", "invalid body"
	case errors.As(err, &ve):
		return http.StatusBadRequest, ve.Msg, ve.Msg
	default:
		return http.StatusInternalServerError, "learner not saved", "learner not saved"
	}
}

type learnerRepo struct {
	s *store.LearnerStore
}

func (r learnerRepo) List() ([]*domain.Learner, error) { return r.s.ListSorted(), nil }

func (r learnerRepo) Get(id string) (*domain.Learner, error) {
	l, ok := r.s.Get(id)
	if !ok {
		return nil, corestorage.ErrNotFound
	}
	return l, nil
}

func (r learnerRepo) Create(l *domain.Learner) (*domain.Learner, error) {
	return r.s.Create(l)
}

func (r learnerRepo) Update(id string, l *domain.Learner) (*domain.Learner, error) {
	l.ID = id
	updated, ok := r.s.Update(l)
	if !ok {
		return nil, corestorage.ErrNotFound
	}
	return updated, nil
}

func (r learnerRepo) Delete(id string) error {
	if !r.s.Delete(id) {
		return corestorage.ErrNotFound
	}
	return nil
}

// List GET /learners：公开只读，按 id 排序。
func (h *LearnerHandler) List(w http.ResponseWriter, r *http.Request) { h.crud.List(w, r) }

// Get GET /learners/{id}：公开只读。
func (h *LearnerHandler) Get(w http.ResponseWriter, r *http.Request) { h.crud.Get(w, r) }

// Create POST /learners：管理员新建学习者；id 可省略（自动生成）或显式提供。
func (h *LearnerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Create(w, r)
}

// Update PUT /learners/{id}：管理员局部更新（合并语义），未出现字段保持不变。
func (h *LearnerHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Update(w, r)
}

// Delete DELETE /learners/{id}：管理员删除学习者。
func (h *LearnerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Delete(w, r)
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
