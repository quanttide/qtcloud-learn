package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/artifacthealth"
)

func TestArtifactHandler_CheckLinks(t *testing.T) {
	env := newTestEnv(t)
	mux := env.mux
	createLearner(t, mux, "l-1")
	createClass(t, mux, "c-1")

	create := func(id, url, extra string) {
		t.Helper()
		body := fmt.Sprintf(`{"id":%q,"learner_id":"l-1","class_id":"c-1","title":"作品 %s","note":"说明","state":"已完成","url":%q%s}`,
			id, id, url, extra)
		assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)
	}
	create("a-alive", "https://alive.example.com", "")
	create("a-dead", "https://dead.example.com", "")
	create("a-fallback", "https://alive.example.com", "")
	create("a-source", "https://alive.example.com", `,"source_url":"https://dead-source.example.com"`)
	create("a-relative", "/works/x.jpg", "")

	env.artifacth.Checker.Probe = func(_ context.Context, rawURL string) (string, string) {
		switch rawURL {
		case "https://alive.example.com":
			return artifacthealth.StatusAlive, "http 200"
		case "https://dead.example.com", "https://dead-source.example.com":
			return artifacthealth.StatusDead, "http 404"
		case "/works/x.jpg":
			return artifacthealth.StatusUnknown, "skipped: relative or invalid url"
		default:
			return artifacthealth.StatusUnknown, "unexpected url"
		}
	}

	assertError(t, request(t, mux, http.MethodPost, "/admin/artifacts/check-links", ""), http.StatusUnauthorized, "authorization_required")
	assertError(t, authRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", "user-token", ""), http.StatusForbidden, "admin_required")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{invalid`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"extra":1}`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"ids":"x"}`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"ids":["nope"]}`), http.StatusNotFound, "artifact_not_found")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"ids":[""]}`), http.StatusBadRequest, "id_required")

	// 全量巡检：body 为空等价于全部作品。
	w := adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", "")
	assertStatus(t, w, http.StatusOK)
	counts := assertJSON(t, w)
	if int(counts["total"].(float64)) != 5 || int(counts["alive"].(float64)) != 2 ||
		int(counts["dead"].(float64)) != 2 || int(counts["unknown"].(float64)) != 1 {
		t.Fatalf("check-links counts = %v", counts)
	}

	checkArtifact := func(id string) map[string]any {
		t.Helper()
		w := adminRequest(t, mux, http.MethodGet, "/artifacts/"+id, "")
		assertStatus(t, w, http.StatusOK)
		return assertJSON(t, w)
	}
	alive := checkArtifact("a-alive")
	if alive["link_status"] != "alive" || alive["check_detail"] != "http 200" {
		t.Fatalf("alive artifact = %v", alive)
	}
	if ts, ok := alive["last_checked_at"].(string); !ok || ts == "" {
		t.Fatalf("last_checked_at missing: %v", alive)
	} else if _, err := time.Parse(time.RFC3339, ts); err != nil {
		t.Fatalf("last_checked_at not RFC3339: %q", ts)
	}
	source := checkArtifact("a-source")
	if source["link_status"] != "dead" || source["check_detail"] != "http 404" {
		t.Fatalf("source_url should take precedence: %v", source)
	}
	rel := checkArtifact("a-relative")
	if rel["link_status"] != "unknown" || rel["check_detail"] != "skipped: relative or invalid url" {
		t.Fatalf("relative artifact = %v", rel)
	}

	// 指定 ids 只更新选中作品。
	assertStatus(t, adminRequest(t, mux, http.MethodPatch, "/artifacts/a-fallback", `{"link_status":"unknown"}`), http.StatusOK)
	w = adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"ids":["a-alive","a-dead"]}`)
	assertStatus(t, w, http.StatusOK)
	filtered := assertJSON(t, w)
	if int(filtered["total"].(float64)) != 2 || int(filtered["alive"].(float64)) != 1 || int(filtered["dead"].(float64)) != 1 {
		t.Fatalf("filtered counts = %v", filtered)
	}
	if got := checkArtifact("a-fallback")["link_status"]; got != "unknown" {
		t.Fatalf("unselected artifact was updated: %v", got)
	}

	// 进程内防重入：第一轮进行中时第二轮返回 409。
	started := make(chan struct{})
	release := make(chan struct{})
	env.artifacth.Checker.Probe = func(_ context.Context, _ string) (string, string) {
		close(started)
		<-release
		return artifacthealth.StatusAlive, "http 200"
	}
	done := make(chan int, 1)
	go func() {
		r := httptest.NewRequest(http.MethodPost, "/admin/artifacts/check-links", strings.NewReader(`{"ids":["a-alive"]}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer admin-token")
		rec := httptest.NewRecorder()
		env.mux.ServeHTTP(rec, r)
		done <- rec.Code
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first check-links did not start")
	}
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/check-links", `{"ids":["a-alive"]}`), http.StatusConflict, "check_links_in_progress")
	close(release)
	select {
	case code := <-done:
		if code != http.StatusOK {
			t.Fatalf("first check-links = %d, want 200", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first check-links did not finish")
	}
}
