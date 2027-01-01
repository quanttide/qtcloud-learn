package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// EnrollmentHandler 处理学籍名单：平台管理员与本班有效班级管理员查看名单与计数、导入既有学籍。
type EnrollmentHandler struct {
	Classes     *store.ClassStore
	Learners    *store.LearnerStore
	Enrollments *store.EnrollmentStore
	Grants      *store.GrantStore
	Auth        *identity.Client
}

func NewEnrollmentHandler(classes *store.ClassStore, learners *store.LearnerStore, enrollments *store.EnrollmentStore, grants *store.GrantStore, auth *identity.Client) *EnrollmentHandler {
	return &EnrollmentHandler{Classes: classes, Learners: learners, Enrollments: enrollments, Grants: grants, Auth: auth}
}

// enrollmentView 是学籍的对外表示：在领域模型之外补一个对外标识 id（{class_id}:{learner_id}）。
type enrollmentView struct {
	ID string `json:"id"`
	domain.Enrollment
}

func viewEnrollment(e domain.Enrollment) enrollmentView {
	return enrollmentView{ID: store.EnrollmentID(e.ClassID, e.LearnerID), Enrollment: e}
}

func viewEnrollments(rows []domain.Enrollment) []enrollmentView {
	views := make([]enrollmentView, 0, len(rows))
	for _, row := range rows {
		views = append(views, viewEnrollment(row))
	}
	return views
}

// ListByClass GET /classes/{id}/enrollments：本班有效班级管理员、平台管理员可读学籍名单（唯一权威名单）。
// 返回 learner_id / 姓名等最小字段；不返回 user_id 等内部标识。
func (h *EnrollmentHandler) ListByClass(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if classID == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class id required")
		return
	}
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if !isAdmin(user) {
		learner, found := h.Learners.FindByUserID(user.Sub)
		if !found {
			writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
			return
		}
		authorized := h.Grants != nil && h.Grants.Authorize(learner.ID, classID)
		if !authorized {
			writeError(w, http.StatusForbidden, codeClassForbidden, "action not permitted in this class")
			return
		}
	}
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	if statusFilter != "" && !domain.IsValidEnrollmentStatus(statusFilter) {
		writeError(w, http.StatusBadRequest, codeInvalidEnrollmentStatus, "invalid enrollment status")
		return
	}
	rows := h.Enrollments.ListFiltered(classID, statusFilter)
	views := make([]classEnrollmentView, 0, len(rows))
	for _, row := range rows {
		v := classEnrollmentView{
			ID:        store.EnrollmentID(row.ClassID, row.LearnerID),
			LearnerID: row.LearnerID,
			Username:  row.Username,
			Source:    row.Source,
			Status:    row.Status,
			CreatedAt: row.CreatedAt,
		}
		if learner, found := h.Learners.Get(row.LearnerID); found {
			v.Name = learner.Name
		}
		views = append(views, v)
	}
	writeJSON(w, http.StatusOK, classEnrollmentListResponse{Enrollments: views})
}

type classEnrollmentView struct {
	ID        string `json:"id"`
	LearnerID string `json:"learner_id"`
	Name      string `json:"name,omitempty"`
	Username  string `json:"username,omitempty"`
	Source    string `json:"source,omitempty"`
	Status    string `json:"status,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

type classEnrollmentListResponse struct {
	Enrollments []classEnrollmentView `json:"enrollments"`
}

type enrollResponse struct {
	Enrollment enrollmentView `json:"enrollment"`
	Created    bool           `json:"created"`
}

// List GET /enrollments：普通用户看自己的报名；管理员可按 class_id 查看名单与计数。
func (h *EnrollmentHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if isAdmin(user) {
		classID := strings.TrimSpace(r.URL.Query().Get("class_id"))
		writeJSON(w, http.StatusOK, adminEnrollmentListResponse{
			Enrollments: viewEnrollments(h.Enrollments.List(classID)),
			Counts:      h.Enrollments.Counts(),
		})
		return
	}
	learner, ok := h.Learners.FindByUserID(user.Sub)
	if !ok {
		writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: []enrollmentView{}})
		return
	}
	writeJSON(w, http.StatusOK, enrollmentListResponse{Enrollments: viewEnrollments(h.Enrollments.ByLearner(learner.ID))})
}

type adminEnrollmentListResponse struct {
	Enrollments []enrollmentView `json:"enrollments"`
	Counts      any              `json:"counts,omitempty"`
}

type enrollmentListResponse struct {
	Enrollments []enrollmentView `json:"enrollments"`
}

// SelfEnroll POST /classes/{id}/enrollments：登录学员本人报名入班（登录即报名、报名即学籍）。
// 身份只取令牌里的 sub 与 username，请求体只接受空 JSON `{}`；只有招生中（recruiting）的班可报名。
// 学籍写入与 AdminImport 同一段：EnsureByUserID 解析学习者，再 Enroll 记学籍（幂等）。
func (h *EnrollmentHandler) SelfEnroll(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if classID == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class id required")
		return
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var empty struct{}
	if err := dec.Decode(&empty); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	class, exists := h.Classes.Get(classID)
	if !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if class.Status != domain.ClassStatusRecruiting {
		writeError(w, http.StatusConflict, codeClassNotOpen,
			fmt.Sprintf("class is %s, not open for enrollment", class.Status))
		return
	}
	learner := h.ensureSelfLearner(user)
	if learner == nil || learner.ID == "" {
		writeError(w, http.StatusInternalServerError, codeEnrollmentNotSaved, "enrollment not saved")
		return
	}
	row, created, err := h.Enrollments.Enroll(domain.Enrollment{
		ClassID:   classID,
		LearnerID: learner.ID,
		Username:  user.Username,
		Source:    domain.EnrollmentSourceClass,
		Status:    domain.EnrollmentStatusLearning,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeEnrollmentNotSaved, "enrollment not saved")
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, enrollResponse{Enrollment: viewEnrollment(row), Created: created})
}

// ensureSelfLearner 按登录身份解析学习者并补齐展示信息：name 为空时用账号名补，
// slug 为空时按 slug 规则用账号名生成（已被占用就留空，不覆盖别人）。
func (h *EnrollmentHandler) ensureSelfLearner(user identity.User) *domain.Learner {
	learner := h.Learners.EnsureByUserID(user.Sub)
	if learner == nil || learner.ID == "" {
		return learner
	}
	changed := false
	updated := *learner
	if strings.TrimSpace(updated.Name) == "" && strings.TrimSpace(user.Username) != "" {
		updated.Name = strings.TrimSpace(user.Username)
		changed = true
	}
	if strings.TrimSpace(updated.Slug) == "" {
		slug := learnerSlugFromUsername(user.Username)
		if slug != "" && !h.slugInUse(slug, learner.ID) {
			updated.Slug = slug
			changed = true
		}
	}
	if !changed {
		return learner
	}
	saved, err := h.Learners.Update(&updated)
	if err == nil {
		return saved
	}
	if errors.Is(err, store.ErrLearnerSlugExists) {
		// 生成出来的 slug 已被占用：留空重试，不动别人已占用的 slug。
		updated.Slug = ""
		if saved, retry := h.Learners.Update(&updated); retry == nil {
			return saved
		}
	}
	return learner
}

// slugInUse 判断公开 slug 是否已被别的学习者占用。
func (h *EnrollmentHandler) slugInUse(slug, learnerID string) bool {
	for _, row := range h.Learners.ListSorted() {
		if row.ID != learnerID && row.EffectiveSlug() == slug {
			return true
		}
	}
	return false
}

// learnerSlugFromUsername 按现有 slug 规则把账号名转成公开 slug：
// 小写字母、数字与连字符，不能以连字符开头或结尾；转不出合法 slug 时返回空串。
func learnerSlugFromUsername(username string) string {
	raw := strings.ToLower(strings.TrimSpace(username))
	if raw == "" {
		return ""
	}
	var b strings.Builder
	prevHyphen := true
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			b.WriteByte(c)
			prevHyphen = false
		case c == '-', c == '_', c == '.', c == ' ':
			if !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		default:
			// 其它字符（含非 ASCII）不参与 slug。
		}
	}
	slug := strings.Trim(b.String(), "-")
	if !domain.IsValidSlug(slug) {
		return ""
	}
	return slug
}

type adminEnrollRequest struct {
	ClassID   string `json:"class_id"`
	UserID    string `json:"user_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
	Source    string `json:"source"`
	Status    string `json:"status"`
}

// AdminImport POST /admin/enrollments：管理员导入既有报名（迁移用，幂等，不受招生状态限制）。
func (h *EnrollmentHandler) AdminImport(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}
	var req adminEnrollRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	if strings.TrimSpace(req.ClassID) == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class_id is required")
		return
	}
	if strings.TrimSpace(req.UserID) == "" && strings.TrimSpace(req.LearnerID) == "" {
		writeError(w, http.StatusBadRequest, codeLearnerOrUserNeeded, "learner_id or user_id is required")
		return
	}
	if _, ok := h.Classes.Get(req.ClassID); !ok {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = domain.EnrollmentSourceAdmin
	}
	if !domain.IsValidEnrollmentSource(source) {
		writeError(w, http.StatusBadRequest, codeInvalidEnrollmentSource, "invalid enrollment source")
		return
	}
	enrollStatus := strings.TrimSpace(req.Status)
	if enrollStatus == "" {
		enrollStatus = domain.EnrollmentStatusLearning
	}
	if !domain.IsValidEnrollmentStatus(enrollStatus) {
		writeError(w, http.StatusBadRequest, codeInvalidEnrollmentStatus, "invalid enrollment status")
		return
	}
	var learner *domain.Learner
	if id := strings.TrimSpace(req.LearnerID); id != "" {
		found, ok := h.Learners.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
			return
		}
		learner = found
	} else {
		learner = h.Learners.EnsureByUserID(req.UserID)
	}
	row, created, err := h.Enrollments.Enroll(domain.Enrollment{
		ClassID:   req.ClassID,
		LearnerID: learner.ID,
		Username:  req.Username,
		Source:    source,
		Status:    enrollStatus,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeEnrollmentNotSaved, "enrollment not saved")
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, enrollResponse{Enrollment: viewEnrollment(row), Created: created})
}
