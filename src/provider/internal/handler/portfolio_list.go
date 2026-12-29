package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// portfolioDefaultLimit / portfolioMaxLimit 约束公开作品集列表一次返回的条数，
// 避免匿名接口一次拉全量大字段。
const (
	portfolioDefaultLimit = 100
	portfolioMaxLimit     = 500
)

// portfolioPublic 是公开作品集（列表与两级档案）的匿名投影。
// 与 artifactPublic 的关键差别：**不含 note（内部备注）**，并补学员身份
// learner_slug/learner_name，使下游（qtclass lite 等）不必再调 /learners join。
// 管理字段 source_url/check_detail/proposal_ref/publish_ref/artifact_refs 同样不出现。
type portfolioPublic struct {
	ID            string `json:"id"`
	LearnerID     string `json:"learner_id"`
	LearnerSlug   string `json:"learner_slug,omitempty"`
	LearnerName   string `json:"learner_name,omitempty"`
	ClassID       string `json:"class_id"`
	ClassName     string `json:"class_name,omitempty"`
	Title         string `json:"title"`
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

// portfolioView 按调用方身份返回作品视图：管理员返回全量模型（含 note/管理字段），
// 匿名返回不含内部备注、带学员 slug/name 的公开投影。
func (h *ArtifactHandler) portfolioView(a *domain.LearnArtifact, admin bool) any {
	if admin {
		return a
	}
	v := portfolioPublic{
		ID:            a.ID,
		LearnerID:     a.LearnerID,
		ClassID:       a.ClassID,
		ClassName:     a.ClassName,
		Title:         a.Title,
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
	if learner, ok := h.Learners.Get(a.LearnerID); ok {
		v.LearnerName = learner.Name
		v.LearnerSlug = learner.EffectiveSlug()
	}
	return v
}

// ListPortfolios GET /portfolios：匿名安全的作品集清单。
// 支持 class_id / learner_slug 过滤与 limit；只读，不要求鉴权。
func (h *ArtifactHandler) ListPortfolios(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	learnerID := ""
	if slug := strings.TrimSpace(q.Get("learner_slug")); slug != "" {
		learner, ok := h.Learners.FindBySlug(slug)
		if !ok {
			// 过滤条件指向不存在的学员：返回空清单而非 404，便于前端筛选态稳定。
			writeJSON(w, http.StatusOK, []any{})
			return
		}
		learnerID = learner.ID
	}

	limit := portfolioDefaultLimit
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, codeInvalidQuery, "limit must be a positive integer")
			return
		}
		if n > portfolioMaxLimit {
			n = portfolioMaxLimit
		}
		limit = n
	}

	// ListFiltered(learnerID, classID, className, "")；learner_slug 已解析为内部 id。
	rows := h.Store.ListFiltered(
		learnerID,
		strings.TrimSpace(q.Get("class_id")),
		"",
		"",
	)

	admin := requestIsAdmin(r, h.Auth)
	views := make([]any, 0, min(limit, len(rows)))
	for _, a := range rows {
		if len(views) >= limit {
			break
		}
		views = append(views, h.portfolioView(a, admin))
	}
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, views)
}
