package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/crud"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// LearnerHandler 提供 Learner 的读写：读公开并按身份裁剪，写需身份云 role=admin。
// 展示字段（name / badge / bio）随学习者保存，服务作品合集等学员侧投影；note 仅管理员可见。
type LearnerHandler struct {
	Store       *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Artifacts   *store.LearnArtifactStore
	Auth        *identity.Client
	crud        *crud.Handler[domain.Learner]
}

func NewLearnerHandler(s *store.LearnerStore, enrollments *store.EnrollmentStore, artifacts *store.LearnArtifactStore, auth *identity.Client) *LearnerHandler {
	h := &LearnerHandler{Store: s, Enrollments: enrollments, Artifacts: artifacts, Auth: auth}
	h.crud = crud.NewHandler[domain.Learner](learnerRepo{s: s}, crud.Options[domain.Learner]{
		Envelope:   httpx.Nested,
		MergePatch: true,
		Validate: func(l *domain.Learner) error {
			if strings.TrimSpace(l.ID) != "" && strings.TrimSpace(l.Name) == "" {
				return errors.New("name is required")
			}
			l.Slug = strings.TrimSpace(l.Slug)
			if l.Slug != "" && !domain.IsValidSlug(l.Slug) {
				return errors.New("slug is invalid")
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
		return http.StatusConflict, codeLearnerAlreadyExists, "learner already exists"
	case errors.Is(err, store.ErrLearnerUserIDExists):
		return http.StatusConflict, codeLearnerUserIDConflict, "user_id already bound to another learner"
	case errors.Is(err, store.ErrLearnerSlugExists):
		return http.StatusConflict, codeLearnerSlugConflict, "slug already bound to another learner"
	case errors.Is(err, corestorage.ErrNotFound):
		return http.StatusNotFound, codeLearnerNotFound, "learner not found"
	case errors.Is(err, crud.ErrInvalidBody):
		return http.StatusBadRequest, codeInvalidBody, "invalid body"
	case errors.As(err, &ve):
		return http.StatusBadRequest, validationCode(ve.Msg), ve.Msg
	default:
		return http.StatusInternalServerError, codeLearnerNotSaved, "learner not saved"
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
	return r.s.Update(l)
}

func (r learnerRepo) Delete(id string) error {
	if !r.s.Delete(id) {
		return corestorage.ErrNotFound
	}
	return nil
}

// learnerPublic 是匿名公开读的学员卡投影：不含 user_id 与内部备注 note。
type learnerPublic struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Badge string `json:"badge,omitempty"`
	Bio   string `json:"bio,omitempty"`
	Slug  string `json:"slug,omitempty"`
}

func learnerView(l *domain.Learner, admin bool) any {
	if admin {
		view := *l
		if view.Slug == "" {
			view.Slug = l.EffectiveSlug()
		}
		return &view
	}
	return learnerPublic{ID: l.ID, Name: l.Name, Badge: l.Badge, Bio: l.Bio, Slug: l.EffectiveSlug()}
}

// List GET /learners：公开只读，按 id 排序；匿名按公开投影裁剪，管理员返回全量。
func (h *LearnerHandler) List(w http.ResponseWriter, r *http.Request) {
	admin := requestIsAdmin(r, h.Auth)
	rows := h.Store.ListSorted()
	views := make([]any, 0, len(rows))
	for _, l := range rows {
		views = append(views, learnerView(l, admin))
	}
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, views)
}

// Get GET /learners/{id}：公开只读；匿名按公开投影裁剪，管理员返回全量。
func (h *LearnerHandler) Get(w http.ResponseWriter, r *http.Request) {
	admin := requestIsAdmin(r, h.Auth)
	l, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, learnerView(l, admin))
}

// Create POST /learners：管理员新建学习者；id 可省略（自动生成）或显式提供。
func (h *LearnerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Create(w, r)
}

// Update PUT / PATCH /learners/{id}：管理员局部更新（合并语义），未出现字段保持不变。
func (h *LearnerHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Update(w, r)
}

// Delete DELETE /learners/{id}：管理员删除学习者；存在报名或学生作品引用时拒绝。
func (h *LearnerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	id := r.PathValue("id")
	if _, ok := h.Store.Get(id); !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	enrollments, artifacts := h.dependencies(id)
	if enrollments > 0 || artifacts > 0 {
		writeError(w, http.StatusConflict, codeResourceInUse,
			fmt.Sprintf("learner is referenced by %d enrollments and %d artifacts", enrollments, artifacts))
		return
	}
	h.crud.Delete(w, r)
}

// dependencies 统计引用该学习者的报名与学生作品数。
func (h *LearnerHandler) dependencies(id string) (enrollments, artifacts int) {
	if h.Enrollments != nil {
		enrollments = len(h.Enrollments.ByLearner(id))
	}
	if h.Artifacts != nil {
		artifacts = len(h.Artifacts.ListFiltered(id, "", "", ""))
	}
	return enrollments, artifacts
}

func (h *LearnerHandler) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return false
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return false
	}
	return true
}
