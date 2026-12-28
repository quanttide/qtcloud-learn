package handler

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
)

// Content GET/HEAD /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}：
// 公开作品内容入口（流式）。按请求从 Gitea 的 proposal_ref 仓库读取 raw 文件并透传，
// 不落 OSS/CDN/函数盘、不整文件读进内存；支持 Range（视频拖动）、条件请求 304。
func (h *ArtifactHandler) Content(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, codeInvalidRequest, "method not allowed")
		return
	}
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

	up, err := client.OpenRaw(r.Context(), owner, repo, filePath, r.Header)
	if err != nil {
		if errors.Is(err, gitea.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeContentNotFound, "content not found")
			return
		}
		writeError(w, http.StatusBadGateway, codeGiteaUnavailable, "gitea is unavailable")
		return
	}
	defer up.Body.Close()

	hdr := w.Header()
	// 只透传与内容/缓存/范围相关的上游头；hop-by-hop 与鉴权类不透传。
	for _, key := range []string{
		"Content-Length", "Content-Range", "Accept-Ranges",
		"Last-Modified", "ETag", "Cache-Control",
	} {
		if v := up.Header.Get(key); v != "" {
			hdr.Set(key, v)
		}
	}
	// Content-Type 以本端扩展名映射为准（Gitea/Go 测试服务器嗅探值不稳定）；
	// 未识别类型才回退上游值，最后 octet-stream。
	ct := contentTypeForPath(filePath)
	if ct == "application/octet-stream" && up.Header.Get("Content-Type") != "" {
		ct = up.Header.Get("Content-Type")
	}
	hdr.Set("Content-Type", ct)
	if hdr.Get("ETag") == "" {
		hdr.Set("ETag", weakETag(filePath, up.Header.Get("Last-Modified"), up.Header.Get("Content-Length")))
	}
	hdr.Set("Cache-Control", cacheControlFor(filePath))
	hdr.Set("X-Content-Type-Options", "nosniff")
	// 显式 inline：FC 函数 URL 对未声明处置方式的响应会补 attachment。
	hdr.Set("Content-Disposition", "inline")
	// 公开内容允许跨源读取；Range/ETag 需暴露给前端。
	hdr.Set("Access-Control-Allow-Origin", "*")
	hdr.Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Accept-Ranges, ETag")
	if hdr.Get("Accept-Ranges") == "" {
		hdr.Set("Accept-Ranges", "bytes")
	}

	status := up.StatusCode
	if status == http.StatusNotModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if status != http.StatusPartialContent {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(w, up.Body)
}

// cacheControlFor 分类缓存：入口 HTML 短缓存（学员可能更新作品），带内容哈希/媒体资源可长缓存。
// Gitea raw 路径当前不带版本哈希，媒体与静态资源给 5 分钟、HTML 给 30 秒的折中策略。
func cacheControlFor(filePath string) string {
	switch strings.ToLower(filePathExt(filePath)) {
	case ".html", ".htm":
		return "public, max-age=30"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".mp4", ".webm", ".woff", ".woff2", ".ttf":
		return "public, max-age=300"
	default:
		return "public, max-age=60"
	}
}

func filePathExt(p string) string {
	i := strings.LastIndex(p, ".")
	if i < 0 {
		return ""
	}
	return p[i:]
}

// weakETag 在 upstream 未给 ETag 时，用路径+修改时间+长度生成弱校验值（同文件稳定）。
func weakETag(parts ...string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.Join(parts, "|")))
	return fmt.Sprintf(`W/"%x"`, h.Sum64())
}
