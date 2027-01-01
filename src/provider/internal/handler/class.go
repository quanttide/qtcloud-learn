package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// ClassHandler 提供班级读写：读公开，写需身份云 role=admin。
type ClassHandler struct {
	Store       *store.ClassStore
	Enrollments *store.EnrollmentStore
	Artifacts   *store.LearnArtifactStore
	Auth        *identity.Client
}

func NewClassHandler(s *store.ClassStore, enrollments *store.EnrollmentStore, artifacts *store.LearnArtifactStore, auth *identity.Client) *ClassHandler {
	return &ClassHandler{Store: s, Enrollments: enrollments, Artifacts: artifacts, Auth: auth}
}

// List GET /classes：公开只读；支持 ?term=&phase= 过滤。
func (h *ClassHandler) List(w http.ResponseWriter, r *http.Request) {
	term := strings.TrimSpace(r.URL.Query().Get("term"))
	phase := strings.TrimSpace(r.URL.Query().Get("phase"))
	if phase != "" && !domain.IsValidClassPhase(phase) {
		writeError(w, http.StatusBadRequest, codeInvalidPhase, "invalid phase")
		return
	}
	writeJSON(w, http.StatusOK, h.Store.ListFiltered(term, phase))
}

// Get GET /classes/{id}：公开只读。
func (h *ClassHandler) Get(w http.ResponseWriter, r *http.Request) {
	class, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	writeJSON(w, http.StatusOK, class)
}

// Create POST /classes：管理员新建班级。
func (h *ClassHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}

	var class domain.Class
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&class); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	if code, msg := validateClass(&class); msg != "" {
		writeError(w, http.StatusBadRequest, code, msg)
		return
	}
	created, err := h.Store.Create(&class)
	if err != nil {
		if errors.Is(err, store.ErrClassExists) {
			writeError(w, http.StatusConflict, codeClassAlreadyExists, "class already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, codeClassNotSaved, "class not saved")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// Update PUT / PATCH /classes/{id}：管理员局部更新；状态回退或跳级返回 409。
func (h *ClassHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, codeClassIDRequired, "class id required")
		return
	}
	var patch store.ClassPatch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		return
	}
	updated, err := h.Store.UpdateClass(id, patch)
	if err != nil {
		var transitionErr *store.ClassTransitionError
		switch {
		case errors.Is(err, store.ErrClassNotFound):
			writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		case errors.Is(err, store.ErrInvalidClassStatus):
			writeError(w, http.StatusBadRequest, codeInvalidStatus, "invalid status")
		case errors.Is(err, store.ErrInvalidClassPatch):
			writeError(w, http.StatusBadRequest, codeInvalidBody, "invalid body")
		case errors.Is(err, store.ErrInvalidClassPhase):
			writeError(w, http.StatusBadRequest, codeInvalidPhase, "invalid phase")
		case errors.As(err, &transitionErr):
			writeError(w, http.StatusConflict, codeInvalidTransition,
				fmt.Sprintf("cannot transition from %s to %s", transitionErr.From, transitionErr.To))
		default:
			writeError(w, http.StatusInternalServerError, codeClassNotSaved, "class not saved")
		}
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Delete DELETE /classes/{id}：管理员删除班级；存在报名或学生作品引用时拒绝。
func (h *ClassHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticate(w, r, h.Auth)
	if !ok {
		return
	}
	if !isAdmin(user) {
		writeError(w, http.StatusForbidden, codeAdminRequired, "admin required")
		return
	}
	id := r.PathValue("id")
	if _, ok := h.Store.Get(id); !ok {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	enrollments, artifacts := h.dependencies(id)
	if enrollments > 0 || artifacts > 0 {
		writeError(w, http.StatusConflict, codeResourceInUse,
			fmt.Sprintf("class is referenced by %d enrollments and %d artifacts", enrollments, artifacts))
		return
	}
	if !h.Store.Delete(id) {
		writeError(w, http.StatusNotFound, codeClassNotFound, "class not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// dependencies 统计引用该班级的报名与学生作品数；课时完成度随报名存在，由报名覆盖。
func (h *ClassHandler) dependencies(id string) (enrollments, artifacts int) {
	if h.Enrollments != nil {
		enrollments = len(h.Enrollments.List(id))
	}
	if h.Artifacts != nil {
		artifacts = len(h.Artifacts.ListFiltered("", id, "", ""))
	}
	return enrollments, artifacts
}

func validateClass(class *domain.Class) (code, message string) {
	if strings.TrimSpace(class.ID) == "" {
		return codeIDRequired, "id is required"
	}
	if strings.TrimSpace(class.Name) == "" {
		return codeNameRequired, "name is required"
	}
	if _, ok := domain.ClassStatusRank(class.Status); !ok {
		return codeInvalidStatus, "invalid status"
	}
	if class.Phase == "" {
		class.Phase = domain.ClassPhaseTeaching
	}
	if !domain.IsValidClassPhase(class.Phase) {
		return codeInvalidPhase, "invalid phase"
	}
	return "", ""
}

// rejectArchivedClass 在班级已归档时写 409 class_archived 并返回 true；用于作业/提交/考试写操作。
func rejectArchivedClass(w http.ResponseWriter, classes *store.ClassStore, classID string) bool {
	if classes == nil {
		return false
	}
	class, ok := classes.Get(classID)
	if ok && class.Phase == domain.ClassPhaseArchived {
		writeError(w, http.StatusConflict, codeClassArchived, "class is archived")
		return true
	}
	return false
}
