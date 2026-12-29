package handler

import (
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
)

type giteaHealthResponse struct {
	Configured bool   `json:"configured"`
	Org        string `json:"org,omitempty"`
	Login      string `json:"login,omitempty"`
	IsAdmin    bool   `json:"is_admin"`
	RepoCount  int    `json:"repo_count"`
}

// GiteaHealth GET /admin/artifacts/gitea/health：
// 管理员核对只读 Gitea 接入是否已配置、凭据是谁、组织仓库是否可读。
func (h *ArtifactHandler) GiteaHealth(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	client := gitea.NewFromEnv()
	if client == nil {
		writeError(w, http.StatusServiceUnavailable, codeGiteaNotConfigured, "gitea is not configured")
		return
	}
	user, err := client.CurrentUser(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, codeGiteaUnavailable, "gitea is unavailable")
		return
	}
	repos, err := client.ListOrgRepos(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, codeGiteaUnavailable, "gitea is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, giteaHealthResponse{
		Configured: true,
		Org:        client.Org,
		Login:      user.Login,
		IsAdmin:    user.IsAdmin,
		RepoCount:  len(repos),
	})
}

type alignGiteaResponse struct {
	Org           string   `json:"org"`
	Repos         int      `json:"repos"`
	Updated       int      `json:"updated"`
	AlreadyLinked int      `json:"already_linked"`
	Preserved     []string `json:"preserved,omitempty"`
	RepoMissing   []string `json:"repo_missing,omitempty"`
	Unmapped      []string `json:"unmapped,omitempty"`
}

// AlignGitea POST /admin/artifacts/align-gitea：
// 管理员按作品 id → 仓库名对照表，把 Gitea 组织仓库坐标（org/repo）写入
// proposal_ref。只读取 Gitea，不改远端；已有非空 proposal_ref 一律保留。
func (h *ArtifactHandler) AlignGitea(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	client := gitea.NewFromEnv()
	if client == nil {
		writeError(w, http.StatusServiceUnavailable, codeGiteaNotConfigured, "gitea is not configured")
		return
	}
	repos, err := client.ListOrgRepos(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, codeGiteaUnavailable, "gitea is unavailable")
		return
	}
	repoSet := migrate.RepoSet(repos)
	resp := alignGiteaResponse{Org: client.Org, Repos: len(repos)}

	for _, a := range h.Store.ListFiltered("", "", "", "") {
		repoName, ok := gitea.LegacyRepoForArtifact(a.ID)
		if !ok {
			resp.Unmapped = append(resp.Unmapped, a.ID)
			continue
		}
		if !repoSet[repoName] {
			resp.RepoMissing = append(resp.RepoMissing, a.ID)
			continue
		}
		ref := client.Org + "/" + repoName
		if existing := strings.TrimSpace(a.ProposalRef); existing != "" {
			if existing == ref {
				resp.AlreadyLinked++
			} else {
				resp.Preserved = append(resp.Preserved, a.ID)
			}
			continue
		}
		updated := *a
		updated.ProposalRef = ref
		if _, err := h.Store.Update(&updated); err != nil {
			status, code, message := artifactHTTPError(err)
			writeError(w, status, code, message)
			return
		}
		resp.Updated++
	}
	writeJSON(w, http.StatusOK, resp)
}
