package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// MembershipHandler 提供班级成员角色/任期管理与「我的班级角色」查询。
type MembershipHandler struct {
	Store    *store.MembershipStore
	Classes  *store.ClassStore
	Learners *store.LearnerStore
	Auth     *identity.Client
}

func NewMembershipHandler(m *store.MembershipStore, classes *store.ClassStore,
	learners *store.LearnerStore, auth *identity.Client) *MembershipHandler {
	return &MembershipHandler{Store: m, Classes: classes, Learners: learners, Auth: auth}
}

// ListByClass GET /classes/{id}/memberships：
// 平台管理员或本班成员可看名单；其余已登录用户 403，匿名 401。
func (h *MembershipHandler) ListByClass(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	if !h.canViewRoster(user, classID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}
	writeJSON(w, http.StatusOK, h.Store.ListByClass(classID))
}

// Create POST /classes/{id}/memberships：平台管理员（教师/运营）任命班级角色。
func (h *MembershipHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required to appoint class roles")
		return
	}
	classID := strings.TrimSpace(r.PathValue("id"))
	if _, exists := h.Classes.Get(classID); !exists {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}

	var m domain.ClassMembership
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	m.ClassID = classID
	m.AppointedBy = user.Sub

	created, err := h.Store.Create(&m)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// Update PATCH /memberships/{id}：平台管理员改角色/任期/状态（含换届回收）。
func (h *MembershipHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required to change class roles")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))

	var patch store.MembershipPatch
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	updated, err := h.Store.Update(id, patch)
	if err != nil {
		h.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Me GET /me/memberships：当前身份在各班级的在任角色（供 Studio 路由）。
// 未绑定 learner 的账号（如平台 admin）返回空数组 [] 而非 null——
// 前端按 List 解析，字面 null 会触发类型转换崩溃。
func (h *MembershipHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeJSON(w, http.StatusOK, []*domain.ClassMembership{})
		return
	}
	rows := h.Store.CurrentForLearner(learner.ID, time.Now())
	if rows == nil {
		rows = []*domain.ClassMembership{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// AuthorizeClassAction 是班委业务写端点（T2 起）复用的班级级鉴权：
// 匿名→401；平台 admin 放行；否则要求该身份对应 learner 在本班有允许 action 的在任角色。
// 返回的 learner 可能为 nil（admin 或未绑定场景由调用方按需处理）。
func (h *MembershipHandler) AuthorizeClassAction(w http.ResponseWriter, r *http.Request,
	classID, action string) (*identity.User, *domain.Learner, bool) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return nil, nil, false
	}
	if isAdmin(user) {
		return &user, nil, true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		writeError(w, http.StatusForbidden, codeClassForbidden, "learner profile not bound")
		return &user, nil, false
	}
	if !h.Store.Authorize(learner.ID, classID, action, time.Now()) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "action not permitted in this class")
		return &user, learner, false
	}
	return &user, learner, true
}

// canViewRoster 判定用户能否查看班级成员名单：admin 或本班在任成员。
func (h *MembershipHandler) canViewRoster(user identity.User, classID string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		return false
	}
	for _, m := range h.Store.CurrentForLearner(learner.ID, time.Now()) {
		if m.ClassID == classID {
			return true
		}
	}
	return false
}

func (h *MembershipHandler) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrMembershipNotFound):
		writeError(w, http.StatusNotFound, codeMembershipNotFound, "membership not found")
	case errors.Is(err, store.ErrMembershipExists):
		writeError(w, http.StatusConflict, codeMembershipExists, "active membership already exists")
	case errors.Is(err, store.ErrInvalidMembershipRole):
		writeError(w, http.StatusBadRequest, codeMembershipRoleInvalid, "invalid role")
	case errors.Is(err, store.ErrInvalidMembershipStatus):
		writeError(w, http.StatusBadRequest, codeMembershipStatusInvalid, "invalid status")
	default:
		writeError(w, http.StatusInternalServerError, codeClassNotSaved, "membership not saved")
	}
}
