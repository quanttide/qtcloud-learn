package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// 课时完成度的两种写入语义：done 标记完成，undo 撤销完成。
const (
	progressStatusDone = "done"
	progressStatusUndo = "undo"
)

type progressRequest struct {
	LessonSlug string `json:"lessonSlug"`
	Status     string `json:"status"`
}

type progressDoneResponse struct {
	EnrollmentID string `json:"enrollmentId"`
	LessonSlug   string `json:"lessonSlug"`
	Status       string `json:"status"`
	Created      bool   `json:"created"`
}

type progressUndoResponse struct {
	EnrollmentID string `json:"enrollmentId"`
	LessonSlug   string `json:"lessonSlug"`
	Status       string `json:"status"`
	Removed      bool   `json:"removed"`
}

type lessonProgressResponse struct {
	EnrollmentID string   `json:"enrollmentId"`
	Lessons      []string `json:"lessons"`
}

// ownEnrollment 解析路径里的报名标识并核对归属：仅报名本人可读写，
// 报名不存在回 404，非本人回 403（失败时已写好响应）。
func (h *EnrollmentHandler) ownEnrollment(w http.ResponseWriter, r *http.Request) (string, bool) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return "", false
	}
	row, found := h.Enrollments.FindByID(strings.TrimSpace(r.PathValue("enrollmentId")))
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "enrollment not found"})
		return "", false
	}
	learner, ok := h.Learners.FindByUserID(user.Sub)
	if !ok || learner.ID != row.LearnerID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "enrollment belongs to another learner"})
		return "", false
	}
	return store.EnrollmentID(row.ClassID, row.LearnerID), true
}

// RecordProgress POST /enrollments/{enrollmentId}/progress：
// 报名本人标记课时完成（status 缺省 done，幂等）或撤销完成（status=undo）。
func (h *EnrollmentHandler) RecordProgress(w http.ResponseWriter, r *http.Request) {
	enrollmentID, ok := h.ownEnrollment(w, r)
	if !ok {
		return
	}
	var req progressRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	lessonSlug := strings.TrimSpace(req.LessonSlug)
	if lessonSlug == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "lessonSlug is required"})
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = progressStatusDone
	}
	switch status {
	case progressStatusDone:
		_, created, err := h.Progress.Mark(enrollmentID, lessonSlug)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "progress not saved"})
			return
		}
		code := http.StatusOK
		if created {
			code = http.StatusCreated
		}
		writeJSON(w, code, progressDoneResponse{
			EnrollmentID: enrollmentID,
			LessonSlug:   lessonSlug,
			Status:       status,
			Created:      created,
		})
	case progressStatusUndo:
		// 撤销不新增记录：原本没有该课时完成时按幂等返回 removed=false。
		removed, err := h.Progress.Unmark(enrollmentID, lessonSlug)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "progress not saved"})
			return
		}
		writeJSON(w, http.StatusOK, progressUndoResponse{
			EnrollmentID: enrollmentID,
			LessonSlug:   lessonSlug,
			Status:       status,
			Removed:      removed,
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status must be done or undo"})
	}
}

// LessonProgress GET /enrollments/{enrollmentId}/progress：
// 报名本人读自己的已完成课时，按写入先后排序。
func (h *EnrollmentHandler) LessonProgress(w http.ResponseWriter, r *http.Request) {
	enrollmentID, ok := h.ownEnrollment(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, lessonProgressResponse{
		EnrollmentID: enrollmentID,
		Lessons:      h.Progress.Lessons(enrollmentID),
	})
}
