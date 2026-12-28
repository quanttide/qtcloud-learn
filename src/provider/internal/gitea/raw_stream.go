package gitea

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OpenRawResult 是流式 raw 响应：Body 必须由调用方 Close；Header/StatusCode 来自上游。
type OpenRawResult struct {
	Body       io.ReadCloser
	Header     http.Header
	StatusCode int
}

// streamClient 只约束响应头到达时间；响应体是流，不能设整体读超时（视频可能很长）。
var streamClient = &http.Client{Timeout: 30 * time.Second}

// OpenRaw 流式读取仓库文件：透传 Range / If-None-Match / If-Modified-Since 条件头，
// 不把文件读进内存。404 返回 ErrNotFound（Body 已关闭）；其它非 2xx 关闭 Body 并返回错误。
func (c *Client) OpenRaw(ctx context.Context, owner, repo, filePath string, reqHeader http.Header) (*OpenRawResult, error) {
	filePath = strings.TrimPrefix(strings.TrimSpace(filePath), "/")
	if filePath == "" {
		return nil, ErrNotFound
	}
	p := fmt.Sprintf("/api/v1/repos/%s/%s/raw/%s",
		url.PathEscape(owner), url.PathEscape(repo), escapeRepoPath(filePath))
	u := strings.TrimRight(c.BaseURL, "/") + p

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("gitea request: %w", err)
	}
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "*/*")
	for _, key := range []string{"Range", "If-None-Match", "If-Modified-Since"} {
		if v := reqHeader.Get(key); v != "" {
			req.Header.Set(key, v)
		}
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = streamClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gitea open raw: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		_ = resp.Body.Close()
		return nil, fmt.Errorf("gitea open raw %s: status %d: %s", filePath, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return &OpenRawResult{Body: resp.Body, Header: resp.Header.Clone(), StatusCode: resp.StatusCode}, nil
}
