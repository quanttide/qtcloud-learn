package gitea

import (
	"path"
	"regexp"
	"strings"
)

// 静态依赖提取：把作品入口 HTML / JS / CSS 里引用的仓内相对资源列出来，
// 供 check-content 对照 Gitea 文件树判断“文件不完整”（如 index.html 引用了漏推的 engine.mjs）。
// 只做文本匹配，不执行脚本；外部协议、锚点、协议相对地址一律跳过。
var (
	reHTMLAttr    = regexp.MustCompile(`(?i)<(?:script|img|link|iframe|source|audio|video)[^>]*?\b(?:src|href)\s*=\s*["']([^"']+)["']`)
	reJSImport    = regexp.MustCompile(`(?i)\b(?:import|export)\s+(?:[^'"]*?\s+from\s+)?["']([^"']+)["']`)
	reJSDynImport = regexp.MustCompile(`(?i)\bimport\s*\(\s*["']([^"']+)["']\s*\)`)
	reJSFetch     = regexp.MustCompile("(?i)\\bfetch\\s*\\(\\s*[\"'`]([^\"'`]+)[\"'`]")
	reCSSURL      = regexp.MustCompile(`(?i)url\(\s*["']?([^"')]+)["']?\s*\)`)
	reCSSImport   = regexp.MustCompile(`(?i)@import\s+(?:url\()?\s*["']?([^"');\s]+)["']?\s*\)?`)
	reScheme      = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// ExtractDependencies 从文件内容（HTML / JS / CSS）提取仓内相对依赖，
// 返回相对仓库根的规范路径（去重保序、剥离 query 与 hash、解析 ./ 与 ../）。
// entryPath 是被解析文件自身在仓内的路径；缺失或解析出仓外的引用丢弃。
func ExtractDependencies(entryPath string, content []byte) []string {
	text := string(content)
	matches := make([]string, 0, 16)
	for _, re := range []*regexp.Regexp{reHTMLAttr, reJSImport, reJSDynImport, reJSFetch, reCSSURL, reCSSImport} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if len(m) > 1 {
				matches = append(matches, m[1])
			}
		}
	}
	seen := make(map[string]struct{}, len(matches))
	deps := make([]string, 0, len(matches))
	for _, raw := range matches {
		dep := ResolveDependency(entryPath, raw)
		if dep == "" {
			continue
		}
		if _, dup := seen[dep]; dup {
			continue
		}
		seen[dep] = struct{}{}
		deps = append(deps, dep)
	}
	return deps
}

// ResolveDependency 把引用解析成仓内相对路径；外部地址、锚点与越界路径返回空串。
func ResolveDependency(entryPath, raw string) string {
	ref := strings.TrimSpace(raw)
	if ref == "" {
		return ""
	}
	// 先剥 query 与 hash，再做协议/绝对地址判断。
	if cut := strings.IndexAny(ref, "?#"); cut >= 0 {
		ref = ref[:cut]
	}
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "//") || strings.HasPrefix(ref, "#") {
		return ""
	}
	if reScheme.MatchString(ref) {
		// http: / https: / data: / mailto: / blob: / javascript: 等一律视为外部依赖。
		return ""
	}
	ref = strings.ReplaceAll(ref, "\\", "/")
	if strings.HasPrefix(ref, "/") {
		clean := path.Clean(strings.TrimLeft(ref, "/"))
		if clean == "." || clean == "" || strings.HasPrefix(clean, "..") {
			return ""
		}
		return clean
	}
	base := path.Dir(strings.TrimPrefix(strings.TrimSpace(entryPath), "/"))
	joined := path.Clean(path.Join(base, ref))
	if joined == "." || joined == "" || strings.HasPrefix(joined, "..") || strings.HasPrefix(joined, "/") {
		return ""
	}
	return joined
}

// IsScriptOrStylePath 判断解析出的依赖是否需要继续向下解析（HTML/JS/CSS）。
func IsScriptOrStylePath(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".js", ".mjs", ".cjs", ".css", ".html", ".htm":
		return true
	default:
		return false
	}
}
