package handler

import (
	"encoding/json"
	"net/http"
	"testing"
)

// 列表端点即使为空也必须返回 JSON 数组，不能是 null。
func TestEmptyListEndpointsReturnArrays(t *testing.T) {
	mux := setupMux(t)

	w := adminRequest(t, mux, http.MethodGet, "/classes", "")
	assertStatus(t, w, http.StatusOK)
	assertJSONArray(t, w)

	createClass(t, mux, "empty-class")

	w = adminRequest(t, mux, http.MethodGet, "/classes/empty-class/assignments", "")
	assertStatus(t, w, http.StatusOK)
	assertJSONArray(t, w)

	w = adminRequest(t, mux, http.MethodGet, "/classes/empty-class/memberships", "")
	assertStatus(t, w, http.StatusOK)
	assertJSONArray(t, w)

	w = adminRequest(t, mux, http.MethodPost, "/classes/empty-class/assignments", `{"title":"空提交作业"}`)
	assertStatus(t, w, http.StatusCreated)
	var a map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatalf("invalid assignment response: %v", err)
	}
	assignmentID, _ := a["id"].(string)
	if assignmentID == "" {
		t.Fatalf("assignment id missing: %s", w.Body.String())
	}

	w = adminRequest(t, mux, http.MethodGet, "/assignments/"+assignmentID+"/submissions", "")
	assertStatus(t, w, http.StatusOK)
	assertJSONArray(t, w)
}
