// Package gitea 提供对量潮课堂社区 Gitea 组织的只读访问客户端。
//
// 定位：qtcloud-learn 只需读取组织仓库坐标用于作品对齐，不创建/修改仓库；
// 因此这里只实现 GET 接口，凭据由 FC 环境变量 GITEA_API_BASE / GITEA_TOKEN /
// GITEA_ORG 注入（GITEA_ORG 默认 quanttide-class）。
// 适配层 qtcloud-gitea 落地前这是显式临时缺口：直连上游 Gitea REST。
package gitea

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrNotFound 表示 Gitea 目标仓库/文件不存在（HTTP 404）。
	ErrNotFound = errors.New("gitea not found")
)

const (
	envAPIBase = "GITEA_API_BASE"
	envToken   = "GITEA_TOKEN"
	envOrg     = "GITEA_ORG"

	defaultOrg = "quanttide-class"
)

// Client 是只读 Gitea 客户端。
type Client struct {
	BaseURL string
	Org     string
	Token   string
	HTTP    *http.Client
}

// User 是 GET /api/v1/user 的最小投影，用于核对凭据身份。
type User struct {
	Login   string `json:"login"`
	IsAdmin bool   `json:"is_admin"`
}

// Repo 是 Gitea 仓库的只读投影；对齐只需要坐标与更新时间。
type Repo struct {
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	HTMLURL       string `json:"html_url"`
	CloneURL      string `json:"clone_url"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	UpdatedAt     string `json:"updated_at"`
}

// NewFromEnv 从环境变量读取配置；未同时配置 API 基址与 token 时返回 nil（未启用）。
func NewFromEnv() *Client {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv(envAPIBase)), "/")
	token := strings.TrimSpace(os.Getenv(envToken))
	if base == "" || token == "" {
		return nil
	}
	org := strings.TrimSpace(os.Getenv(envOrg))
	if org == "" {
		org = defaultOrg
	}
	return &Client{
		BaseURL: base,
		Org:     org,
		Token:   token,
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

// CurrentUser 返回当前凭据对应的 Gitea 用户，用于确认接入身份。
func (c *Client) CurrentUser(ctx context.Context) (User, error) {
	var u User
	if err := c.getJSON(ctx, "/api/v1/user", nil, &u); err != nil {
		return User{}, err
	}
	return u, nil
}

// ListOrgRepos 列出组织下全部仓库（分页拉取）。
func (c *Client) ListOrgRepos(ctx context.Context) ([]Repo, error) {
	if strings.TrimSpace(c.Org) == "" {
		return nil, fmt.Errorf("gitea org is empty")
	}
	const pageSize = 100
	var all []Repo
	for page := 1; page <= 100; page++ {
		q := url.Values{}
		q.Set("limit", strconv.Itoa(pageSize))
		q.Set("page", strconv.Itoa(page))
		var batch []Repo
		if err := c.getJSON(ctx, "/api/v1/orgs/"+url.PathEscape(c.Org)+"/repos", q, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < pageSize {
			break
		}
	}
	return all, nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("gitea request: %w", err)
	}
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/json")
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gitea request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("gitea response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return fmt.Errorf("gitea GET %s: status %d: %s", path, resp.StatusCode, msg)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("gitea decode %s: %w", path, err)
	}
	return nil
}

// TreeEntry 是 git tree 的一个条目（文件/目录）。
type TreeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

// ListRepoTree 读取仓库指定 ref（缺省 main）的递归文件树。
func (c *Client) ListRepoTree(ctx context.Context, owner, repo, ref string) ([]TreeEntry, error) {
	if strings.TrimSpace(ref) == "" {
		ref = "main"
	}
	p := fmt.Sprintf("/api/v1/repos/%s/%s/git/trees/%s",
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(ref))
	q := url.Values{}
	q.Set("recursive", "1")
	var resp struct {
		Tree []TreeEntry `json:"tree"`
	}
	if err := c.getJSON(ctx, p, q, &resp); err != nil {
		return nil, err
	}
	return resp.Tree, nil
}

// RawFile 读取仓库内文件内容（只读，走 raw API）；文件不存在返回 ErrNotFound。
// Gitea FC 冷启动或瞬时网关错误时，对 5xx 做有限重试；路径与内容不变，GET 可安全重试。
func (c *Client) RawFile(ctx context.Context, owner, repo, filePath string) ([]byte, error) {
	filePath = strings.TrimPrefix(strings.TrimSpace(filePath), "/")
	if filePath == "" {
		return nil, ErrNotFound
	}
	p := fmt.Sprintf("/api/v1/repos/%s/%s/raw/%s",
		url.PathEscape(owner), url.PathEscape(repo), escapeRepoPath(filePath))
	u := c.BaseURL + p

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt*300) * time.Millisecond):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, fmt.Errorf("gitea request: %w", err)
		}
		req.Header.Set("Authorization", "token "+c.Token)
		httpClient := c.HTTP
		if httpClient == nil {
			httpClient = &http.Client{Timeout: 15 * time.Second}
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("gitea request: %w", err)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("gitea response: %w", readErr)
			continue
		}
		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrNotFound
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := strings.TrimSpace(string(body))
			if len(msg) > 300 {
				msg = msg[:300]
			}
			lastErr = fmt.Errorf("gitea GET raw %s: status %d: %s", filePath, resp.StatusCode, msg)
			if resp.StatusCode >= 500 && resp.StatusCode <= 599 {
				continue
			}
			return nil, lastErr
		}
		return body, nil
	}
	return nil, lastErr
}

func escapeRepoPath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
