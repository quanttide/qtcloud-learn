package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/artifacthealth"
	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

type checkLinksRequest struct {
	IDs []string `json:"ids,omitempty"`
}

type checkLinksResponse struct {
	Total   int `json:"total"`
	Alive   int `json:"alive"`
	Dead    int `json:"dead"`
	Unknown int `json:"unknown"`
}

// CheckLinks POST /admin/artifacts/check-links：
// 管理员触发一轮外链 HTTP 外壳探测。空 body/空 ids 探测全部作品；
// 请求体 {"ids":["a-1",...]} 仅探测指定作品。回写 link_status/last_checked_at/check_detail。
func (h *ArtifactHandler) CheckLinks(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	if !h.checkLinksMu.TryLock() {
		writeError(w, http.StatusConflict, codeCheckLinksInProgress, "check links already in progress")
		return
	}
	defer h.checkLinksMu.Unlock()

	var req checkLinksRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	rows, ok := h.selectCheckTargets(w, req.IDs)
	if !ok {
		return
	}
	if h.Checker == nil {
		h.Checker = artifacthealth.NewChecker(artifacthealth.ConfigFromEnv())
	}
	targets := make([]artifacthealth.Target, 0, len(rows))
	for _, a := range rows {
		targetURL := strings.TrimSpace(a.SourceURL)
		if targetURL == "" {
			targetURL = strings.TrimSpace(a.URL)
		}
		targets = append(targets, artifacthealth.Target{ID: a.ID, URL: targetURL})
	}
	results := h.Checker.Check(r.Context(), targets)

	byID := make(map[string]*domain.LearnArtifact, len(rows))
	for _, a := range rows {
		byID[a.ID] = a
	}
	now := time.Now().UTC().Format(time.RFC3339)
	updated := make([]*domain.LearnArtifact, 0, len(results))
	resp := checkLinksResponse{}
	for _, res := range results {
		a, ok := byID[res.ID]
		if !ok {
			continue
		}
		copy := *a
		copy.LinkStatus = res.Status
		copy.LastCheckedAt = now
		copy.CheckDetail = res.Detail
		updated = append(updated, &copy)
		switch res.Status {
		case artifacthealth.StatusAlive:
			resp.Alive++
		case artifacthealth.StatusDead:
			resp.Dead++
		default:
			resp.Unknown++
		}
	}
	resp.Total = len(updated)
	if err := h.Store.UpdateMany(updated); err != nil {
		status, code, message := artifactHTTPError(err)
		writeError(w, status, code, message)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ArtifactHandler) selectCheckTargets(w http.ResponseWriter, ids []string) ([]*domain.LearnArtifact, bool) {
	if len(ids) == 0 {
		return h.Store.ListFiltered("", "", "", ""), true
	}
	rows := make([]*domain.LearnArtifact, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" {
			writeError(w, http.StatusBadRequest, codeIDRequired, "id is required")
			return nil, false
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		a, ok := h.Store.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, codeArtifactNotFound, "artifact not found")
			return nil, false
		}
		rows = append(rows, a)
	}
	return rows, true
}
