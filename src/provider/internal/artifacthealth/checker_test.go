package artifacthealth

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsPublicIP(t *testing.T) {
	public := []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"}
	for _, raw := range public {
		if !IsPublicIP(net.ParseIP(raw)) {
			t.Errorf("IsPublicIP(%s) = false, want true", raw)
		}
	}
	blocked := []string{
		"127.0.0.1", "10.0.0.1", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "255.255.255.255",
		"::1", "fe80::1", "fc00::1", "::",
	}
	for _, raw := range blocked {
		if IsPublicIP(net.ParseIP(raw)) {
			t.Errorf("IsPublicIP(%s) = true, want false", raw)
		}
	}
}

func TestChecker_CheckStatusesAndConcurrency(t *testing.T) {
	var active, maxActive int32
	c := NewChecker(Config{Timeout: time.Second, Concurrency: 2, Budget: 2 * time.Second})
	c.Probe = func(_ context.Context, rawURL string) (string, string) {
		cur := atomic.AddInt32(&active, 1)
		for {
			old := atomic.LoadInt32(&maxActive)
			if cur <= old || atomic.CompareAndSwapInt32(&maxActive, old, cur) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		switch rawURL {
		case "alive":
			return StatusAlive, "http 200"
		case "dead":
			return StatusDead, "http 404"
		default:
			return StatusUnknown, "timeout"
		}
	}
	targets := []Target{
		{ID: "1", URL: "alive"}, {ID: "2", URL: "dead"}, {ID: "3", URL: "bad"},
		{ID: "4", URL: "alive"}, {ID: "5", URL: "dead"},
	}
	results := c.Check(context.Background(), targets)
	if len(results) != len(targets) {
		t.Fatalf("results = %d, want %d", len(results), len(targets))
	}
	want := []string{StatusAlive, StatusDead, StatusUnknown, StatusAlive, StatusDead}
	for i, r := range results {
		if r.ID != targets[i].ID || r.Status != want[i] {
			t.Errorf("result[%d] = %+v, want status %s", i, r, want[i])
		}
	}
	if maxActive > 2 {
		t.Fatalf("max concurrent probes = %d, want <= 2", maxActive)
	}
}

func TestChecker_Budget(t *testing.T) {
	c := NewChecker(Config{Timeout: time.Second, Concurrency: 1, Budget: 40 * time.Millisecond})
	c.Probe = func(ctx context.Context, _ string) (string, string) {
		<-ctx.Done()
		return StatusUnknown, "timeout"
	}
	start := time.Now()
	results := c.Check(context.Background(), []Target{{ID: "a", URL: "x"}, {ID: "b", URL: "y"}})
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("budget not honored; elapsed=%v", elapsed)
	}
	for _, r := range results {
		if r.Status != StatusUnknown {
			t.Errorf("budget result = %+v, want unknown", r)
		}
	}
}

func TestChecker_ProbeHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/alive":
			w.WriteHeader(http.StatusOK)
		case "/dead":
			w.WriteHeader(http.StatusNotFound)
		case "/redirect":
			http.Redirect(w, r, "/alive", http.StatusFound)
		case "/slow":
			time.Sleep(300 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	c := NewChecker(Config{Timeout: 120 * time.Millisecond, Concurrency: 3, Budget: 2 * time.Second, AllowPrivate: true})
	targets := []Target{
		{ID: "alive", URL: srv.URL + "/alive"},
		{ID: "dead", URL: srv.URL + "/dead"},
		{ID: "redirect", URL: srv.URL + "/redirect"},
		{ID: "slow", URL: srv.URL + "/slow"},
		{ID: "relative", URL: "/works/x.jpg"},
	}
	results := c.Check(context.Background(), targets)
	byID := map[string]Result{}
	for _, r := range results {
		byID[r.ID] = r
	}
	if got := byID["alive"]; got.Status != StatusAlive || got.Detail != "http 200" {
		t.Errorf("alive result = %+v", got)
	}
	if got := byID["dead"]; got.Status != StatusDead || got.Detail != "http 404" {
		t.Errorf("dead result = %+v", got)
	}
	if got := byID["redirect"]; got.Status != StatusAlive {
		t.Errorf("redirect result = %+v", got)
	}
	if got := byID["slow"]; got.Status != StatusUnknown || got.Detail != "timeout" {
		t.Errorf("slow result = %+v", got)
	}
	if got := byID["relative"]; got.Status != StatusUnknown || got.Detail != "skipped: relative or invalid url" {
		t.Errorf("relative result = %+v", got)
	}
}

func TestChecker_BlocksPrivateAddress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewChecker(Config{Timeout: time.Second, Concurrency: 1, Budget: time.Second})
	results := c.Check(context.Background(), []Target{{ID: "local", URL: srv.URL}})
	if len(results) != 1 {
		t.Fatalf("results = %d", len(results))
	}
	if results[0].Status != StatusUnknown || results[0].Detail != "blocked: private address" {
		t.Fatalf("private address result = %+v", results[0])
	}
}
