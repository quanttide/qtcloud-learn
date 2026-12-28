package handler

import (
	"errors"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
)

// Content GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}：
// 公开作品内容入口。按请求从 Gitea 的 proposal_ref 仓库读取 raw 文件并返回，
// 不落 OSS/CDN/函数盘；默认入口为 entry_path（缺省 index.html）。
// 只允许该作品仓内的文件，README.md / SOURCE.txt 不通过内容端点暴露。
func (h *ArtifactHandler) Content(w http.ResponseWriter, r *http.Request) {
	learnerSlug := r.PathValue("learnerSlug")
	workSlug := r.PathValue("workSlug")
	learner, ok := h.Learners.FindBySlug(learnerSlug)
	if !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	a, ok := h.Store.FindBySlug(learner.ID, workSlug)
	if !ok {
		writeError(w, http.StatusNotFound, codePortfolioNotFound, "portfolio not found")
		return
	}
	client := gitea.NewFromEnv()
	if client == nil {
		writeError(w, http.StatusServiceUnavailable, codeGiteaNotConfigured, "gitea is not configured")
		return
	}
	owner, repo, ok := parseRepoRef(a.ProposalRef)
	if !ok || owner != client.Org {
		writeError(w, http.StatusNotFound, codeContentNotFound, "content not found")
		return
	}

	rawPath := strings.TrimSpace(r.PathValue("path"))
	if rawPath == "" {
		rawPath = strings.TrimSpace(a.EntryPath)
		if rawPath == "" {
			rawPath = "index.html"
		}
	}
	filePath, ok := cleanContentPath(rawPath)
	if !ok {
		writeError(w, http.StatusNotFound, codeContentNotFound, "content not found")
		return
	}

	data, err := client.RawFile(r.Context(), owner, repo, filePath)
	if err != nil {
		if errors.Is(err, gitea.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeContentNotFound, "content not found")
			return
		}
		writeError(w, http.StatusBadGateway, codeGiteaUnavailable, "gitea is unavailable")
		return
	}
	w.Header().Set("Content-Type", contentTypeForPath(filePath))
	w.Header().Set("Cache-Control", "public, max-age=30")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// 显式 inline：FC 函数 URL 对未声明处置方式的响应会补 attachment，浏览器 iframe 会变成下载。
	w.Header().Set("Content-Disposition", "inline")
	// lite 需 fetch 作品 HTML 后用 iframe srcdoc 渲染（绕开 FC 默认域名的 attachment），故公开内容允许跨源读取。
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// parseRepoRef 解析 proposal_ref 的 owner/repo；不合法的坐标不尝试访问 Gitea。
func parseRepoRef(ref string) (owner, repo string, ok bool) {
	ref = strings.TrimSpace(ref)
	parts := strings.Split(ref, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || strings.ContainsAny(ref, " \t\r\n") {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// cleanContentPath 聚类路径并拒绝穿越、空路径与元文件；返回清理后的仓内相对路径。
func cleanContentPath(raw string) (string, bool) {
	raw = strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	raw = strings.TrimPrefix(raw, "/")
	if raw == "" {
		return "", false
	}
	for _, part := range strings.Split(raw, "/") {
		if part == ".." {
			return "", false
		}
	}
	clean := path.Clean(raw)
	if clean == "" || clean == "." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	base := strings.ToLower(path.Base(clean))
	if base == "readme.md" || base == "source.txt" {
		return "", false
	}
	return clean, true
}

func contentTypeForPath(filePath string) string {
	switch strings.ToLower(path.Ext(filePath)) {
	case ".html", ".htm":
		// 必须严格为 text/html（不带 charset）：FC 默认域名仅在此精确值时不再强制补 attachment。
		return "text/html"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ico":
		return "image/x-icon"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	if ct := mime.TypeByExtension(path.Ext(filePath)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
