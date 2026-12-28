package handler

import (
	"net/http"
	"testing"
)

func TestPortfolioHandler_PublicAndAdminProjection(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "learner-01-lijiehan")
	createClass(t, mux, "c-1")

	body := `{
		"id": "art-1",
		"learner_id": "learner-01-lijiehan",
		"class_id": "c-1",
		"class_name": "AI编程班",
		"title": "连连看 ONET",
		"note": "宝石版连连看",
		"state": "已完成",
		"url": "https://example.com/w",
		"action": "打开作品 →",
		"artifact_refs": ["office-1"],
		"slug": "lianliankan-onet",
		"hosted_url": "/works/lijiehan/lianliankan-onet/",
		"source_url": "https://example.com/source",
		"snapshot_at": "2026-12-28T00:00:00Z",
		"version": "v1",
		"link_status": "alive",
		"last_checked_at": "2026-12-28T01:00:00Z",
		"check_detail": "http 200",
		"proposal_ref": "learn-lab/lijiehan-onet",
		"publish_ref": "https://github.com/quanttide/lijiehan-onet"
	}`
	if w := adminRequest(t, mux, http.MethodPost, "/artifacts", body); w.Code != http.StatusCreated {
		t.Fatalf("create artifact = %d; body=%s", w.Code, w.Body.String())
	}

	// 公开端口按两级 slug 读取，仅返回公开字段。
	w := request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/lianliankan-onet", "")
	assertStatus(t, w, http.StatusOK)
	if got := w.Header().Get("Vary"); got != "Authorization" {
		t.Fatalf("Vary = %q, want Authorization", got)
	}
	pub := assertJSON(t, w)
	for _, field := range []string{"title", "slug", "hosted_url", "snapshot_at", "version", "link_status", "last_checked_at"} {
		if _, ok := pub[field]; !ok {
			t.Errorf("public portfolio missing %s: %v", field, pub)
		}
	}
	for _, hidden := range []string{"artifact_refs", "source_url", "check_detail", "proposal_ref", "publish_ref", "note"} {
		if _, leaked := pub[hidden]; leaked {
			t.Errorf("public portfolio leaked %s: %v", hidden, pub)
		}
	}

	// 管理员带有效 Bearer 返回全量模型。
	w = adminRequest(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/lianliankan-onet", "")
	assertStatus(t, w, http.StatusOK)
	full := assertJSON(t, w)
	for _, field := range []string{"artifact_refs", "source_url", "check_detail", "proposal_ref", "publish_ref"} {
		if _, ok := full[field]; !ok {
			t.Errorf("admin portfolio missing %s: %v", field, full)
		}
	}

	// 未知 learner / 未知 work / 内部 id 不能作为 slug。
	assertError(t, request(t, mux, http.MethodGet, "/learners/nobody/portfolios/lianliankan-onet", ""), http.StatusNotFound, "learner_not_found")
	assertError(t, request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/nope", ""), http.StatusNotFound, "portfolio_not_found")
	assertError(t, request(t, mux, http.MethodGet, "/learners/learner-01-lijiehan/portfolios/lianliankan-onet", ""), http.StatusNotFound, "learner_not_found")

	// 作品不属于该学员时不能通过其他学员的 slug 命中。
	createLearner(t, mux, "learner-02-liuyueyun")
	other := `{"id":"art-2","learner_id":"learner-02-liuyueyun","class_id":"c-1","title":"展示而非告知","note":"漫画","state":"已完成","url":"/works/x.jpg","slug":"show-not-tell"}`
	if w := adminRequest(t, mux, http.MethodPost, "/artifacts", other); w.Code != http.StatusCreated {
		t.Fatalf("create other artifact = %d; body=%s", w.Code, w.Body.String())
	}
	assertError(t, request(t, mux, http.MethodGet, "/learners/lijiehan/portfolios/show-not-tell", ""), http.StatusNotFound, "portfolio_not_found")
	assertStatus(t, request(t, mux, http.MethodGet, "/learners/liuyueyun/portfolios/show-not-tell", ""), http.StatusOK)
}

func TestLearnerHandler_Slug(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "learner-01-lijiehan")

	w := request(t, mux, http.MethodGet, "/learners", "")
	assertStatus(t, w, http.StatusOK)
	rows := assertJSONArray(t, w)
	if len(rows) != 1 {
		t.Fatalf("GET /learners = %v", rows)
	}
	first := rows[0].(map[string]any)
	if first["slug"] != "lijiehan" {
		t.Fatalf("legacy learner public slug = %v", first["slug"])
	}
	if _, leaked := first["user_id"]; leaked {
		t.Fatalf("public learner leaked user_id: %v", first)
	}

	// 显式 slug 与既有派生 slug 冲突时返回 409。
	conflict := `{"id":"lea-2","name":"冲突","slug":"lijiehan"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/learners", conflict), http.StatusConflict, "learner_slug_conflict")

	ok := `{"id":"lea-3","name":"kza Yang","slug":"kza"}`
	w = adminRequest(t, mux, http.MethodPost, "/learners", ok)
	assertStatus(t, w, http.StatusCreated)
	if got := assertJSON(t, w)["slug"]; got != "kza" {
		t.Fatalf("explicit learner slug = %v", got)
	}
}
