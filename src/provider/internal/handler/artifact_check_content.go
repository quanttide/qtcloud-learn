package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
)

// check-content：管理员触发仓内作品依赖完整性巡检。
// 对每个带 proposal_ref 的作品：列 Gitea 路径集合 → 校验入口文件 → 从入口 HTML/JS/CSS
// 静态解析相对依赖并逐层验证（引擎模块里的 import 也查），产出 ok / missing_entry /
// missing_dependency / unreadable，并回写到可选字段 content_check（不进匿名投影）。

const (
	contentCheckStatusOK                = "ok"
	contentCheckStatusMissingEntry      = "missing_entry"
	contentCheckStatusMissingDependency = "missing_dependency"
	contentCheckStatusUnreadable        = "unreadable"
	contentCheckStatusSkipped           = "skipped"

	contentCheckMaxFiles   = 40
	contentCheckMaxMissing = 5
	contentCheckWorkers    = 4
	contentCheckTimeout    = 55 * time.Second
)

type checkContentItem struct {
	ID      string   `json:"id"`
	Status  string   `json:"status"`
	Missing []string `json:"missing,omitempty"`
	Detail  string   `json:"detail,omitempty"`
}

type checkContentResponse struct {
	Total             int                `json:"total"`
	OK                int                `json:"ok"`
	MissingEntry      int                `json:"missing_entry"`
	MissingDependency int                `json:"missing_dependency"`
	Unreadable        int                `json:"unreadable"`
	Skipped           int                `json:"skipped"`
	Items             []checkContentItem `json:"items,omitempty"`
}

// CheckContent POST /admin/artifacts/check-content：
// 管理员触发一轮作品仓内依赖完整性巡检；空 body/空 ids 巡检全部作品，{"ids":[...]} 限定。
func (h *ArtifactHandler) CheckContent(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	if !h.checkContentMu.TryLock() {
		writeError(w, http.StatusConflict, codeCheckContentInProgress, "check content already in progress")
		return
	}
	defer h.checkContentMu.Unlock()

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
	client := gitea.NewFromEnv()
	if client == nil {
		writeError(w, http.StatusServiceUnavailable, codeGiteaNotConfigured, "gitea is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), contentCheckTimeout)
	defer cancel()

	resp := checkContentResponse{Total: len(rows)}
	updated := make([]*domain.LearnArtifact, 0, len(rows))
	var mu sync.Mutex
	sem := make(chan struct{}, contentCheckWorkers)
	var wg sync.WaitGroup
	for _, a := range rows {
		wg.Add(1)
		go func(a *domain.LearnArtifact) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			item := checkArtifactContent(ctx, client, a)

			mu.Lock()
			defer mu.Unlock()
			switch item.Status {
			case contentCheckStatusOK:
				resp.OK++
			case contentCheckStatusMissingEntry:
				resp.MissingEntry++
			case contentCheckStatusMissingDependency:
				resp.MissingDependency++
			case contentCheckStatusSkipped:
				resp.Skipped++
			default:
				resp.Unreadable++
			}
			if item.Status != contentCheckStatusOK && item.Status != contentCheckStatusSkipped {
				resp.Items = append(resp.Items, item)
			}
			copy := *a
			copy.ContentCheck = formatContentCheck(item)
			updated = append(updated, &copy)
		}(a)
	}
	wg.Wait()

	if len(updated) > 0 {
		if err := h.Store.UpdateMany(updated); err != nil {
			status, code, message := artifactHTTPError(err)
			writeError(w, status, code, message)
			return
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// checkArtifactContent 巡检单个作品；返回结论与缺失清单。
func checkArtifactContent(ctx context.Context, client *gitea.Client, a *domain.LearnArtifact) checkContentItem {
	item := checkContentItem{ID: a.ID}
	ref := strings.TrimSpace(a.ProposalRef)
	if ref == "" {
		item.Status = contentCheckStatusSkipped
		return item
	}
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		item.Status = contentCheckStatusUnreadable
		item.Detail = "invalid proposal_ref"
		return item
	}
	owner, repo := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

	if err := ctx.Err(); err != nil {
		item.Status = contentCheckStatusUnreadable
		item.Detail = "timeout"
		return item
	}
	tree, err := client.ListRepoTree(ctx, owner, repo, "")
	if err != nil {
		item.Status = contentCheckStatusUnreadable
		item.Detail = "list tree: " + describeContentCheckErr(ctx, err)
		return item
	}
	files := make(map[string]struct{}, len(tree))
	for _, e := range tree {
		if e.Type == "blob" || e.Type == "file" {
			files[strings.TrimPrefix(strings.TrimSpace(e.Path), "/")] = struct{}{}
		}
	}

	entry := strings.TrimPrefix(strings.TrimSpace(a.EntryPath), "/")
	if entry == "" {
		entry = "index.html"
	}
	if _, exists := files[entry]; !exists {
		item.Status = contentCheckStatusMissingEntry
		item.Missing = []string{entry}
		item.Detail = entry
		return item
	}

	visited := make(map[string]bool)
	queue := []string{entry}
	missing := make([]string, 0, 4)
	missingSeen := make(map[string]bool)
	addMissing := func(p string) {
		if missingSeen[p] || len(missing) >= contentCheckMaxMissing {
			return
		}
		missingSeen[p] = true
		missing = append(missing, p)
	}

	for len(queue) > 0 && len(visited) < contentCheckMaxFiles {
		p := queue[0]
		queue = queue[1:]
		if visited[p] {
			continue
		}
		visited[p] = true
		if err := ctx.Err(); err != nil {
			item.Status = contentCheckStatusUnreadable
			item.Detail = "timeout"
			return item
		}
		data, err := client.RawFile(ctx, owner, repo, p)
		if err != nil {
			if errors.Is(err, gitea.ErrNotFound) {
				addMissing(p)
				continue
			}
			item.Status = contentCheckStatusUnreadable
			item.Detail = "read " + p + ": " + describeContentCheckErr(ctx, err)
			return item
		}
		for _, dep := range gitea.ExtractDependencies(p, data) {
			if _, exists := files[dep]; !exists {
				addMissing(dep)
				continue
			}
			if gitea.IsScriptOrStylePath(dep) && !visited[dep] {
				queue = append(queue, dep)
			}
		}
	}

	if len(missing) > 0 {
		item.Status = contentCheckStatusMissingDependency
		item.Missing = missing
		item.Detail = strings.Join(missing, ", ")
		return item
	}
	item.Status = contentCheckStatusOK
	return item
}

func describeContentCheckErr(ctx context.Context, err error) string {
	if ctx.Err() != nil {
		return "timeout"
	}
	msg := err.Error()
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return msg
}

// formatContentCheck 把巡检结论压成可选字段 content_check 的字符串值。
func formatContentCheck(item checkContentItem) string {
	switch item.Status {
	case contentCheckStatusOK, contentCheckStatusSkipped:
		return item.Status
	case contentCheckStatusMissingEntry, contentCheckStatusMissingDependency:
		return fmt.Sprintf("%s: %s (n=%s)", item.Status, item.Detail, strconv.Itoa(len(item.Missing)))
	default:
		if item.Detail == "" {
			return contentCheckStatusUnreadable
		}
		return contentCheckStatusUnreadable + ": " + item.Detail
	}
}
