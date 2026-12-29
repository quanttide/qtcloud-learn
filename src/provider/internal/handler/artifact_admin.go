package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

type archiveRequest struct {
	HostedURL string `json:"hosted_url"`
	Version   string `json:"version,omitempty"`
}

// Archive POST /admin/artifacts/{id}/archive：
// 管理员登记一次快照坐标（hosted_url 必填，version 可选，snapshot_at 由服务端写入）。
// 本期不实际抓取或托管快照内容。
func (h *ArtifactHandler) Archive(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	var req archiveRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	hostedURL := strings.TrimSpace(req.HostedURL)
	if hostedURL == "" {
		writeError(w, http.StatusBadRequest, codeHostedURLRequired, "hosted_url is required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	a, ok := h.Store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, codeArtifactNotFound, "artifact not found")
		return
	}
	updated := *a
	updated.HostedURL = hostedURL
	updated.SnapshotAt = time.Now().UTC().Format(time.RFC3339)
	if version := strings.TrimSpace(req.Version); version != "" {
		updated.Version = version
	}
	saved, err := h.Store.Update(&updated)
	if err != nil {
		status, code, message := artifactHTTPError(err)
		writeError(w, status, code, message)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type artifactHealthGroup struct {
	Count int                     `json:"count"`
	Items []*domain.LearnArtifact `json:"items"`
}

type artifactHealthResponse struct {
	Total      int                 `json:"total"`
	Dead       artifactHealthGroup `json:"dead"`
	Unfixed    artifactHealthGroup `json:"unfixed"`
	NoProposal artifactHealthGroup `json:"no_proposal"`
}

// Health GET /admin/artifacts/health：
// 管理员托管台账，按死链（link_status=dead）、未固化（hosted_url 空）、
// 未接提案（proposal_ref 空）分组返回作品全量模型与计数。
func (h *ArtifactHandler) Health(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	rows := h.Store.ListFiltered("", "", "", "")
	resp := artifactHealthResponse{
		Total:      len(rows),
		Dead:       artifactHealthGroup{Items: []*domain.LearnArtifact{}},
		Unfixed:    artifactHealthGroup{Items: []*domain.LearnArtifact{}},
		NoProposal: artifactHealthGroup{Items: []*domain.LearnArtifact{}},
	}
	for _, a := range rows {
		if strings.EqualFold(strings.TrimSpace(a.LinkStatus), "dead") {
			resp.Dead.Items = append(resp.Dead.Items, a)
		}
		if strings.TrimSpace(a.HostedURL) == "" {
			resp.Unfixed.Items = append(resp.Unfixed.Items, a)
		}
		if strings.TrimSpace(a.ProposalRef) == "" {
			resp.NoProposal.Items = append(resp.NoProposal.Items, a)
		}
	}
	resp.Dead.Count = len(resp.Dead.Items)
	resp.Unfixed.Count = len(resp.Unfixed.Items)
	resp.NoProposal.Count = len(resp.NoProposal.Items)
	writeJSON(w, http.StatusOK, resp)
}
