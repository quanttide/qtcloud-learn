package handler

import (
	"net/http"
	"testing"
)

func TestArtifactHandler_SlugValidationAndSourceURL(t *testing.T) {
	mux := setupMux(t)
	createLearner(t, mux, "l-1")
	createLearner(t, mux, "l-2")
	createClass(t, mux, "c-1")

	bad := `{"id":"a-bad","learner_id":"l-1","class_id":"c-1","title":"作品","note":"说明","state":"已完成","url":"https://example.com/a","slug":"Bad_Slug"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/artifacts", bad), http.StatusBadRequest, "invalid_slug")

	first := `{"id":"a-1","learner_id":"l-1","class_id":"c-1","title":"作品","note":"说明","state":"已完成","url":"https://example.com/a","slug":"demo-work"}`
	w := adminRequest(t, mux, http.MethodPost, "/artifacts", first)
	assertStatus(t, w, http.StatusCreated)
	a := assertJSON(t, w)
	if a["source_url"] != "https://example.com/a" {
		t.Fatalf("source_url mirror on create = %v", a["source_url"])
	}

	dup := `{"id":"a-2","learner_id":"l-1","class_id":"c-1","title":"作品","note":"说明","state":"已完成","url":"https://example.com/a","slug":"demo-work"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/artifacts", dup), http.StatusConflict, "artifact_slug_conflict")

	// PATCH 改 learner_id 进入已有 slug 的 learner 也要冲突。
	other := `{"id":"a-3","learner_id":"l-2","class_id":"c-1","title":"作品","note":"说明","state":"已完成","url":"https://example.com/c","slug":"demo-work"}`
	assertStatus(t, adminRequest(t, mux, http.MethodPost, "/artifacts", other), http.StatusCreated)
	assertError(t, adminRequest(t, mux, http.MethodPatch, "/artifacts/a-3", `{"learner_id":"l-1"}`), http.StatusConflict, "artifact_slug_conflict")

	// source_url 缺失写入回退 url；显式 source_url 写入后保留；清空后再次回退 url。
	assertStatus(t, adminRequest(t, mux, http.MethodPatch, "/artifacts/a-1", `{"source_url":"https://manual.example.com"}`), http.StatusOK)
	w = adminRequest(t, mux, http.MethodPatch, "/artifacts/a-1", `{"url":"https://example.com/new"}`)
	assertStatus(t, w, http.StatusOK)
	if got := assertJSON(t, w)["source_url"]; got != "https://manual.example.com" {
		t.Fatalf("explicit source_url should be preserved: %v", got)
	}
	w = adminRequest(t, mux, http.MethodPatch, "/artifacts/a-1", `{"source_url":""}`)
	assertStatus(t, w, http.StatusOK)
	if got := assertJSON(t, w)["source_url"]; got != "https://example.com/new" {
		t.Fatalf("empty source_url should fallback to url: %v", got)
	}

	// 学习者 slug 格式校验。
	badLearner := `{"id":"lea-bad","name":"坏 slug","slug":"Bad_Slug"}`
	assertError(t, adminRequest(t, mux, http.MethodPost, "/learners", badLearner), http.StatusBadRequest, "invalid_slug")
}
