package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// rangeUpstream 模拟支持 Range/ETag 的 Gitea raw：10 字节内容 0..9。
func rangeUpstream(t *testing.T) *httptest.Server {
	t.Helper()
	const body = "0123456789"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/raw/video.mp4") {
			http.NotFound(w, r)
			return
		}
		etag := `W/"video-etag"`
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("ETag", etag)
		if inm := r.Header.Get("If-None-Match"); inm != "" && strings.Contains(inm, "video-etag") {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if rg := r.Header.Get("Range"); strings.HasPrefix(rg, "bytes=") {
			spec := strings.TrimPrefix(rg, "bytes=")
			parts := strings.SplitN(spec, "-", 2)
			start, _ := strconv.Atoi(parts[0])
			end := len(body) - 1
			if parts[1] != "" {
				end, _ = strconv.Atoi(parts[1])
			}
			if start < 0 || start >= len(body) || end < start {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(body)))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			if end >= len(body) {
				end = len(body) - 1
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(body)))
			w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte(body[start : end+1]))
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_ORG", "quanttide-class")
	return srv
}

func createVideoArtifact(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	createLearner(t, mux, "learner-01-lijiehan")
	createClass(t, mux, "c-1")
	body := `{"id":"learner-01-lijiehan-v","learner_id":"learner-01-lijiehan","class_id":"c-1","title":"视频","note":"视频作品","state":"已完成","url":"https://example.com/v","slug":"demo-video","proposal_ref":"quanttide-class/range-repo","content_kind":"video","entry_path":"video.mp4"}`
	assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)
}

func TestArtifactContent_RangeAndCache(t *testing.T) {
	rangeUpstream(t)
	env := newTestEnv(t)
	mux := env.mux
	createVideoArtifact(t, mux)

	// Range 请求透传并回 206 + Content-Range + 分片字节。
	req := httptest.NewRequest(http.MethodGet, "/learners/lijiehan/portfolios/demo-video/content/video.mp4", nil)
	req.Header.Set("Range", "bytes=0-3")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("range status = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "0123" {
		t.Fatalf("range body = %q want 0123", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Range"); got != "bytes 0-3/10" {
		t.Fatalf("content-range = %q", got)
	}
	if got := rec.Header().Get("Accept-Ranges"); got != "bytes" {
		t.Fatalf("accept-ranges = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("cache-control = %q want video 300", got)
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got, "Content-Range") {
		t.Fatalf("expose headers = %q", got)
	}
}

func TestArtifactContent_HeadHasNoBody(t *testing.T) {
	rangeUpstream(t)
	env := newTestEnv(t)
	mux := env.mux
	createVideoArtifact(t, mux)

	w := request(t, mux, http.MethodHead, "/learners/lijiehan/portfolios/demo-video/content/video.mp4", "")
	assertStatus(t, w, http.StatusOK)
	if w.Body.Len() != 0 {
		t.Fatalf("HEAD body length = %d want 0", w.Body.Len())
	}
	if w.Header().Get("Content-Type") != "video/mp4" {
		t.Fatalf("HEAD content-type = %q", w.Header().Get("Content-Type"))
	}
}

func TestArtifactContent_Conditional304(t *testing.T) {
	rangeUpstream(t)
	env := newTestEnv(t)
	mux := env.mux
	createVideoArtifact(t, mux)

	req := httptest.NewRequest(http.MethodGet, "/learners/lijiehan/portfolios/demo-video/content/video.mp4", nil)
	req.Header.Set("If-None-Match", `W/"video-etag"`)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("conditional status = %d want 304, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("304 body length = %d want 0", rec.Body.Len())
	}
}
