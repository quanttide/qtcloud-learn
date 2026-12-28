package handler

import (
	"mime"
	"path"
	"strings"
)

// 内容端点的纯辅助函数；流式处理见 content_stream.go。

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
