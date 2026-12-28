// Package artifacthealth 对外链作品做 HTTP 外壳探测。
// 探测只判断 HTTP 外壳可达性，不代表作品在浏览器中可玩；
// 相对 URL/非法 URL、内网地址与探测超时统一标记 unknown。
package artifacthealth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	StatusAlive   = "alive"
	StatusDead    = "dead"
	StatusUnknown = "unknown"

	defaultTimeout     = 4 * time.Second
	defaultConcurrency = 5
	defaultBudget      = 45 * time.Second
	maxRedirects       = 5
	maxDetailLength    = 200
)

var (
	errBlockedAddress   = errors.New("blocked address")
	errTooManyRedirects = errors.New("too many redirects")
)

// Config 控制本轮探测的超时、并发与整体预算。
type Config struct {
	Timeout     time.Duration
	Concurrency int
	Budget      time.Duration
	// AllowPrivate 仅用于测试；生产保持 false 以拒绝回环/链路本地/RFC1918 地址。
	AllowPrivate bool
}

// DefaultConfig 返回符合 FC/网关 60 秒限制的默认探测配置。
func DefaultConfig() Config {
	return Config{
		Timeout:     defaultTimeout,
		Concurrency: defaultConcurrency,
		Budget:      defaultBudget,
	}
}

// ConfigFromEnv 从环境变量读取探测配置：
// CHECK_LINKS_TIMEOUT_MS、CHECK_LINKS_CONCURRENCY、CHECK_LINKS_BUDGET_MS。
func ConfigFromEnv() Config {
	cfg := DefaultConfig()
	if v := envPositiveInt("CHECK_LINKS_TIMEOUT_MS"); v > 0 {
		cfg.Timeout = time.Duration(v) * time.Millisecond
	}
	if v := envPositiveInt("CHECK_LINKS_CONCURRENCY"); v > 0 {
		cfg.Concurrency = v
	}
	if v := envPositiveInt("CHECK_LINKS_BUDGET_MS"); v > 0 {
		cfg.Budget = time.Duration(v) * time.Millisecond
	}
	return cfg
}

func envPositiveInt(name string) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0
	}
	return v
}

func (c Config) withDefaults() Config {
	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
	if c.Concurrency <= 0 {
		c.Concurrency = defaultConcurrency
	}
	if c.Budget <= 0 {
		c.Budget = defaultBudget
	}
	return c
}

// Target 是一条待探测作品的最小输入。
type Target struct {
	ID  string
	URL string
}

// Result 是一条作品的探测结果。
type Result struct {
	ID     string
	Status string
	Detail string
}

// ProbeFunc 是探测函数；测试可注入假探测避免真实网络。
type ProbeFunc func(ctx context.Context, rawURL string) (status, detail string)

// Checker 并发探测一组外链。
type Checker struct {
	cfg    Config
	Probe  ProbeFunc
	client *http.Client
}

// NewChecker 创建探测器；未设置 Probe 时使用带 SSRF 防护的 HTTP 客户端。
func NewChecker(cfg Config) *Checker {
	cfg = cfg.withDefaults()
	c := &Checker{cfg: cfg}
	c.client = newHTTPClient(cfg)
	return c
}

// Config 返回生效配置。
func (c *Checker) Config() Config { return c.cfg }

// Check 并发探测所有目标，受整体预算、并发上限与单请求超时约束。
func (c *Checker) Check(ctx context.Context, targets []Target) []Result {
	results := make([]Result, len(targets))
	if len(targets) == 0 {
		return results
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Budget)
	defer cancel()

	workers := c.cfg.Concurrency
	if workers > len(targets) {
		workers = len(targets)
	}
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		go func(i int, target Target) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[i] = Result{ID: target.ID, Status: StatusUnknown, Detail: "budget exceeded"}
				return
			}
			probeCtx, cancelProbe := context.WithTimeout(ctx, c.cfg.Timeout)
			defer cancelProbe()
			status, detail := c.probe(probeCtx, target.URL)
			if status != StatusAlive && status != StatusDead {
				status = StatusUnknown
			}
			if detail == "" {
				detail = status
			}
			results[i] = Result{ID: target.ID, Status: status, Detail: truncate(detail, maxDetailLength)}
		}(i, target)
	}
	wg.Wait()
	return results
}

func (c *Checker) probe(ctx context.Context, rawURL string) (string, string) {
	if c.Probe != nil {
		return c.Probe(ctx, rawURL)
	}
	return c.probeHTTP(ctx, rawURL)
}

func (c *Checker) probeHTTP(ctx context.Context, rawURL string) (string, string) {
	target := strings.TrimSpace(rawURL)
	u, err := url.Parse(target)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return StatusUnknown, "skipped: relative or invalid url"
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return StatusUnknown, "skipped: unsupported scheme"
	}
	if !c.cfg.AllowPrivate {
		if ip := net.ParseIP(u.Hostname()); ip != nil && !IsPublicIP(ip) {
			return StatusUnknown, "blocked: private address"
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return StatusUnknown, "invalid request"
	}
	req.Header.Set("User-Agent", "qtcloud-learn-linkcheck/1.0")
	resp, err := c.client.Do(req)
	if err != nil {
		return StatusUnknown, classifyError(ctx, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32<<10))
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return StatusAlive, fmt.Sprintf("http %d", resp.StatusCode)
	}
	return StatusDead, fmt.Sprintf("http %d", resp.StatusCode)
}

func classifyError(ctx context.Context, err error) string {
	switch {
	case errors.Is(err, errBlockedAddress):
		return "blocked: private address"
	case errors.Is(err, errTooManyRedirects):
		return "too many redirects"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled), errors.Is(ctx.Err(), context.Canceled):
		return "canceled"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	msg := err.Error()
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		msg = urlErr.Err.Error()
	}
	return "error: " + truncate(msg, 120)
}

func newHTTPClient(cfg Config) *http.Client {
	dialer := &net.Dialer{Timeout: cfg.Timeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("no address for %s", host)
			}
			for _, ip := range ips {
				if !cfg.AllowPrivate && !IsPublicIP(ip.IP) {
					return nil, errBlockedAddress
				}
			}
			var lastErr error
			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("no dialable address for %s", host)
		},
		TLSHandshakeTimeout:   cfg.Timeout,
		ResponseHeaderTimeout: cfg.Timeout,
		ExpectContinueTimeout: time.Second,
		IdleConnTimeout:       30 * time.Second,
		ForceAttemptHTTP2:     true,
	}
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errTooManyRedirects
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("unsupported redirect scheme %q", req.URL.Scheme)
			}
			return nil
		},
	}
}

// IsPublicIP 判断 IP 是否可作为公开外链目标；拒绝回环、私网、链路本地、未指定、多播与 CGNAT。
func IsPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 0 || v4[0] == 255 {
			return false
		}
		// 100.64.0.0/10 CGNAT
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return false
		}
	}
	return true
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
