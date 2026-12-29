package handler

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestArtifactAdmin_AuthArchiveAndHealth(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "l-1")
	createClass(t, mux, "c-1")

	create := func(id, extra string) {
		t.Helper()
		body := fmt.Sprintf(`{"id":%q,"learner_id":"l-1","class_id":"c-1","title":"作品 %s","note":"说明","state":"已完成","url":"https://example.com/%s"%s}`,
			id, id, id, extra)
		assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)
	}

	create("a-1", `,"link_status":"unknown"`)
	create("a-2", `,"link_status":"dead"`)
	create("a-3", `,"link_status":"alive","hosted_url":"/works/l-1/a-3/"`)
	create("a-4", `,"link_status":"dead","hosted_url":"/works/l-1/a-4/","proposal_ref":"learn-lab/a-4"`)

	// 鉴权：匿名 401，普通用户 403。
	assertError(t, request(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{"hosted_url":"/works/x"}`), http.StatusUnauthorized, "authorization_required")
	assertError(t, authRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", "user-token", `{"hosted_url":"/works/x"}`), http.StatusForbidden, "admin_required")
	assertError(t, request(t, mux, http.MethodGet, "/admin/artifacts/health", ""), http.StatusUnauthorized, "authorization_required")
	assertError(t, authRequest(t, mux, http.MethodGet, "/admin/artifacts/health", "user-token", ""), http.StatusForbidden, "admin_required")

	// archive 请求校验。
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{}`), http.StatusBadRequest, "hosted_url_required")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{invalid`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{"hosted_url":"/works/x","extra":1}`), http.StatusBadRequest, "invalid_body")
	assertError(t, adminRequest(t, mux, http.MethodPost, "/admin/artifacts/missing/archive", `{"hosted_url":"/works/x"}`), http.StatusNotFound, "artifact_not_found")

	// 登记成功：写入 hosted_url/version/snapshot_at，link_status 不变。
	w := adminRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{"hosted_url":"/works/l-1/a-1/","version":"v1"}`)
	assertStatus(t, w, http.StatusOK)
	a := assertJSON(t, w)
	if a["hosted_url"] != "/works/l-1/a-1/" || a["version"] != "v1" {
		t.Fatalf("archive response = %v", a)
	}
	if got := a["snapshot_at"].(string); got == "" {
		t.Fatal("snapshot_at empty")
	} else if _, err := time.Parse(time.RFC3339, got); err != nil {
		t.Fatalf("snapshot_at not RFC3339: %q (%v)", got, err)
	}
	if a["link_status"] != "unknown" {
		t.Fatalf("archive should not change link_status: %v", a["link_status"])
	}

	// 未提供 version 时保留已有版本。
	w = adminRequest(t, mux, http.MethodPost, "/admin/artifacts/a-1/archive", `{"hosted_url":"/works/l-1/a-1/"}`)
	assertStatus(t, w, http.StatusOK)
	if got := assertJSON(t, w)["version"]; got != "v1" {
		t.Fatalf("archive without version changed version: %v", got)
	}

	// 健康台账分组与计数。
	w = adminRequest(t, mux, http.MethodGet, "/admin/artifacts/health", "")
	assertStatus(t, w, http.StatusOK)
	health := assertJSON(t, w)
	if total := int(health["total"].(float64)); total != 4 {
		t.Fatalf("health total = %d", total)
	}
	assertHealthIDs(t, health["dead"], 2, []string{"a-2", "a-4"})
	assertHealthIDs(t, health["unfixed"], 1, []string{"a-2"})
	assertHealthIDs(t, health["no_proposal"], 3, []string{"a-1", "a-2", "a-3"})
}

func assertHealthIDs(t *testing.T, group any, wantCount int, wantIDs []string) {
	t.Helper()
	m, ok := group.(map[string]any)
	if !ok {
		t.Fatalf("health group = %v", group)
	}
	if got := int(m["count"].(float64)); got != wantCount {
		t.Fatalf("health count = %d, want %d; group = %v", got, wantCount, m)
	}
	items, ok := m["items"].([]any)
	if !ok || len(items) != wantCount {
		t.Fatalf("health items = %v, want %d items", m["items"], wantCount)
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("health item = %v", item)
		}
		ids = append(ids, obj["id"].(string))
	}
	for i := range wantIDs {
		if i >= len(ids) || ids[i] != wantIDs[i] {
			t.Fatalf("health ids = %v, want %v", ids, wantIDs)
		}
	}
}

func TestArtifactList_FilterByAssignment(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "l-1")
	createClass(t, mux, "c-1")
	for _, body := range []string{
		`{"id":"a-1","learner_id":"l-1","class_id":"c-1","assignment_id":"asn-1","title":"作品一","note":"说明","state":"已完成","url":"https://example.com/1"}`,
		`{"id":"a-2","learner_id":"l-1","class_id":"c-1","assignment_id":"asn-2","title":"作品二","note":"说明","state":"已完成","url":"https://example.com/2"}`,
	} {
		assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", body), http.StatusCreated)
	}
	w := request(t, mux, http.MethodGet, "/artifacts?assignment_id=asn-1", "")
	assertStatus(t, w, http.StatusOK)
	rows := assertJSONArray(t, w)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != "a-1" || rows[0].(map[string]any)["assignment_id"] != "asn-1" {
		t.Fatalf("filtered artifacts = %v", rows)
	}
}
