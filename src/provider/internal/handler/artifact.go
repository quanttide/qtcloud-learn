package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/quanttide/qtcloud-learn-provider/internal/artifacthealth"
	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/crud"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// ArtifactHandler 提供学生作品：读公开（匿名按公开投影裁剪，可按 learner_id / class_id / class_name 筛选），
// 建档与删除需身份云 role=admin；本班班级管理员可更新本班作品（如把作品关联到作业或解除）。
type ArtifactHandler struct {
	Store          *store.LearnArtifactStore
	Learners       *store.LearnerStore
	Classes        *store.ClassStore
	Grants         *store.GrantStore
	Auth           *identity.Client
	Checker        *artifacthealth.Checker
	checkLinksMu   sync.Mutex
	checkContentMu sync.Mutex
	crud           *crud.Handler[domain.LearnArtifact]
}

func NewArtifactHandler(s *store.LearnArtifactStore, learners *store.LearnerStore, classes *store.ClassStore, grants *store.GrantStore, auth *identity.Client) *ArtifactHandler {
	h := &ArtifactHandler{
		Store: s, Learners: learners, Classes: classes, Grants: grants, Auth: auth,
		Checker: artifacthealth.NewChecker(artifacthealth.ConfigFromEnv()),
	}
	h.crud = crud.NewHandler[domain.LearnArtifact](artifactRepo{s: s}, crud.Options[domain.LearnArtifact]{
		Envelope:   httpx.Nested,
		MergePatch: true,
		Validate: func(a *domain.LearnArtifact) error {
			if msg := validateArtifact(a); msg != "" {
				return errors.New(msg)
			}
			refs, msg := normalizeArtifactRefs(a.ArtifactRefs)
			if msg != "" {
				return errors.New(msg)
			}
			a.ArtifactRefs = refs
			if learners != nil {
				if _, ok := learners.Get(a.LearnerID); !ok {
					return errors.New("artifact learner not found")
				}
			}
			if classes != nil {
				if _, ok := classes.Get(a.ClassID); !ok {
					return errors.New("artifact class not found")
				}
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
		return http.StatusConflict, codeArtifactAlreadyExists, "artifact already exists"
	case errors.Is(err, store.ErrArtifactSlugExists):
		return http.StatusConflict, codeArtifactSlugConflict, "slug already used by another artifact of this learner"
	case errors.Is(err, corestorage.ErrNotFound):
		return http.StatusNotFound, codeArtifactNotFound, "artifact not found"
	case errors.Is(err, crud.ErrInvalidBody):
		return http.StatusBadRequest, codeInvalidBody, "invalid body"
	case errors.As(err, &ve):
		return http.StatusBadRequest, validationCode(ve.Msg), ve.Msg
	default:
		return http.StatusInternalServerError, codeArtifactNotSaved, "artifact not saved"
	}
}

type artifactRepo struct {
	s *store.LearnArtifactStore
}

func (r artifactRepo) List() ([]*domain.LearnArtifact, error) {
	return r.s.ListFiltered("", "", "", ""), nil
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
	updated, err := r.s.Update(a)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r artifactRepo) Delete(id string) error {
	if !r.s.Delete(id) {
		return corestorage.ErrNotFound
	}
	return nil
}

// artifactPublic 是匿名公开读的作品投影：不含办公云实体引用 artifact_refs、
// 内部管理字段 source_url/check_detail/proposal_ref/publish_ref。
type artifactPublic struct {
	ID            string `json:"id"`
	LearnerID     string `json:"learner_id"`
	ClassID       string `json:"class_id"`
	AssignmentID  string `json:"assignment_id,omitempty"`
	ClassName     string `json:"class_name,omitempty"`
	Title         string `json:"title"`
	Note          string `json:"note"`
	State         string `json:"state"`
	URL           string `json:"url"`
	Action        string `json:"action,omitempty"`
	Slug          string `json:"slug,omitempty"`
	HostedURL     string `json:"hosted_url,omitempty"`
	SnapshotAt    string `json:"snapshot_at,omitempty"`
	Version       string `json:"version,omitempty"`
	LinkStatus    string `json:"link_status,omitempty"`
	LastCheckedAt string `json:"last_checked_at,omitempty"`
	ContentKind   string `json:"content_kind,omitempty"`
	EntryPath     string `json:"entry_path,omitempty"`
}

func artifactView(a *domain.LearnArtifact, admin bool) any {
	if admin {
		return a
	}
	return artifactPublic{
		ID:            a.ID,
		LearnerID:     a.LearnerID,
		ClassID:       a.ClassID,
		AssignmentID:  a.AssignmentID,
		ClassName:     a.ClassName,
		Title:         a.Title,
		Note:          a.Note,
		State:         a.State,
		URL:           a.URL,
		Action:        a.Action,
		Slug:          a.Slug,
		HostedURL:     a.HostedURL,
		SnapshotAt:    a.SnapshotAt,
		Version:       a.Version,
		LinkStatus:    a.LinkStatus,
		LastCheckedAt: a.LastCheckedAt,
		ContentKind:   a.ContentKind,
		EntryPath:     a.EntryPath,
	}
}

// List GET /artifacts：公开只读，支持 learner_id / class_id / class_name 筛选；匿名按公开投影裁剪。
func (h *ArtifactHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	admin := requestIsAdmin(r, h.Auth)
	rows := h.Store.ListFiltered(
		strings.TrimSpace(q.Get("learner_id")),
		strings.TrimSpace(q.Get("class_id")),
		strings.TrimSpace(q.Get("class_name")),
		strings.TrimSpace(q.Get("assignment_id")),
	)
	views := make([]any, 0, len(rows))
	for _, a := range rows {
		views = append(views, artifactView(a, admin))
	}
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, views)
}

// Get GET /artifacts/{id}：公开只读；匿名按公开投影裁剪。
func (h *ArtifactHandler) Get(w http.ResponseWriter, r *http.Request) {
	admin := requestIsAdmin(r, h.Auth)
	a, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, codeArtifactNotFound, "artifact not found")
		return
	}
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, artifactView(a, admin))
}

// Create POST /artifacts：管理员新建作品（id 由调用方提供）。
func (h *ArtifactHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	h.crud.Create(w, r)
}

// Update PUT / PATCH /artifacts/{id}：平台管理员可更新任意作品；本班班级管理员只能更新本班作品
// （例如把作品关联到作业或解除关联），且不得把作品改到别的班。建档与删除仍只归平台管理员。
func (h *ArtifactHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		if !h.authorizeClassArtifact(w, r, user) {
			return
		}
	}
	h.crud.Update(w, r)
}

// authorizeClassArtifact 核对被更新作品属于调用方被授权的班，并拒绝把作品改到别班。
func (h *ArtifactHandler) authorizeClassArtifact(w http.ResponseWriter, r *http.Request, user identity.User) bool {
	id := strings.TrimSpace(r.PathValue("id"))
	artifact, exists := h.Store.Get(id)
	if !exists {
		writeError(w, http.StatusNotFound, codeArtifactNotFound, "artifact not found")
		return false
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found || h.Grants == nil || !h.Grants.Authorize(learner.ID, artifact.ClassID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a class admin for this class")
		return false
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "invalid request body")
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var patch struct {
		ClassID string `json:"class_id"`
	}
	if err := json.Unmarshal(body, &patch); err == nil && patch.ClassID != "" && patch.ClassID != artifact.ClassID {
		writeError(w, http.StatusForbidden, codeClassForbidden, "cannot move artifact to another class")
		return false
	}
	return true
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
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return false
	}
	return true
}

// normalizeArtifactRefs 去空白、去重并保留给定顺序；空元素视为非法。
func normalizeArtifactRefs(refs []string) ([]string, string) {
	if len(refs) == 0 {
		return nil, ""
	}
	seen := make(map[string]struct{}, len(refs))
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			return nil, "artifact_refs must not contain empty values"
		}
		if _, dup := seen[ref]; dup {
			continue
		}
		seen[ref] = struct{}{}
		out = append(out, ref)
	}
	return out, ""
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
	a.Slug = strings.TrimSpace(a.Slug)
	if a.Slug != "" && !domain.IsValidSlug(a.Slug) {
		return "slug is invalid"
	}
	a.SourceURL = strings.TrimSpace(a.SourceURL)
	if a.SourceURL == "" {
		a.SourceURL = a.URL
	}
	a.ContentKind = strings.ToLower(strings.TrimSpace(a.ContentKind))
	if a.ContentKind != "" && !validContentKind(a.ContentKind) {
		return "content_kind is invalid"
	}
	a.EntryPath = strings.TrimSpace(a.EntryPath)
	if a.EntryPath != "" && (strings.HasPrefix(a.EntryPath, "/") || strings.Contains(a.EntryPath, "..")) {
		return "entry_path is invalid"
	}
	return ""
}

func validContentKind(k string) bool {
	switch k {
	case "html", "image", "video", "link":
		return true
	default:
		return false
	}
}
