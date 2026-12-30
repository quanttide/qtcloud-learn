package handler

import (
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// SharedHandler 提供本班共享资源：本班学员的作品与学员公开档案。
// 读资格由学籍确认：本班有学籍的成员、本班有效班级管理员与平台管理员可读；
// 匿名 401，非本班 403。提交记录与内部管理字段不在共享范围内。
type SharedHandler struct {
	Classes     *store.ClassStore
	Enrollments *store.EnrollmentStore
	Artifacts   *store.LearnArtifactStore
	Learners    *store.LearnerStore
	Assignments *store.AssignmentStore
	Submissions *store.SubmissionStore
	Grants      *store.GrantStore
	Auth        *identity.Client
}

func NewSharedHandler(classes *store.ClassStore, enrollments *store.EnrollmentStore,
	artifacts *store.LearnArtifactStore, learners *store.LearnerStore,
	assignments *store.AssignmentStore, submissions *store.SubmissionStore,
	grants *store.GrantStore, auth *identity.Client) *SharedHandler {
	return &SharedHandler{Classes: classes, Enrollments: enrollments, Artifacts: artifacts,
		Learners: learners, Assignments: assignments, Submissions: submissions,
		Grants: grants, Auth: auth}
}

// progressItem 是一般学员可见的班级进度：某件作业谁交了、交了几人。
// 只含已交学员标识与姓名，不含提交链接、备注、来源与处理记录。
type progressItem struct {
	AssignmentID   string        `json:"assignment_id"`
	Title          string        `json:"title"`
	Submitted      []submittedBy `json:"submitted"`
	SubmittedCount int           `json:"submitted_count"`
	RosterCount    int           `json:"roster_count"`
}

type submittedBy struct {
	LearnerID string `json:"learner_id"`
	Name      string `json:"name,omitempty"`
}

type sharedResources struct {
	ClassID   string         `json:"class_id"`
	Artifacts []any          `json:"artifacts"`
	Learners  []any          `json:"learners"`
	Progress  []progressItem `json:"progress"`
}

// ByClass GET /classes/{id}/shared：本班共享资源（作品与学员公开档案）。
func (h *SharedHandler) ByClass(w http.ResponseWriter, r *http.Request) {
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
	if !h.canReadShared(user, classID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}

	artifacts := h.Artifacts.ListFiltered("", classID, "", "")
	artifactViews := make([]any, 0, len(artifacts))
	for _, a := range artifacts {
		artifactViews = append(artifactViews, artifactView(a, false))
	}

	roster := h.Enrollments.List(classID)
	learnerViews := make([]any, 0, len(roster))
	seen := map[string]bool{}
	for _, e := range roster {
		if seen[e.LearnerID] {
			continue
		}
		seen[e.LearnerID] = true
		if learner, found := h.Learners.Get(e.LearnerID); found {
			learnerViews = append(learnerViews, learnerView(learner, false))
		}
	}
	writeJSON(w, http.StatusOK, sharedResources{ClassID: classID, Artifacts: artifactViews, Learners: learnerViews, Progress: h.progressFor(classID, seen)})
}

// canReadShared 判定当前用户能否读本班共享资源：
// 平台管理员、本班有效班级管理员，或本班有学籍的成员。
func (h *SharedHandler) canReadShared(user identity.User, classID string) bool {
	if isAdmin(user) {
		return true
	}
	learner, found := h.Learners.FindByUserID(user.Sub)
	if !found {
		return false
	}
	if h.Grants != nil && h.Grants.Authorize(learner.ID, classID) {
		return true
	}
	for _, e := range h.Enrollments.ByLearner(learner.ID) {
		if e.ClassID == classID {
			return true
		}
	}
	return false
}

// progressFor 用本班作业与本班提交事实推出班级进度：每件作业的已交学员与计数。
// 同一学员多次提交只算一次；补录与本人提交一样算已交；不暴露提交内容与来源。
func (h *SharedHandler) progressFor(classID string, rosterIDs map[string]bool) []progressItem {
	items := make([]progressItem, 0)
	if h.Assignments == nil || h.Submissions == nil {
		return items
	}
	rosterCount := len(rosterIDs)
	for _, a := range h.Assignments.ListByClass(classID) {
		submittedIDs := map[string]bool{}
		for _, sub := range h.Submissions.ListByAssignment(a.ID) {
			if rosterIDs[sub.LearnerID] && !submittedIDs[sub.LearnerID] {
				submittedIDs[sub.LearnerID] = true
			}
		}
		names := h.learnerNames(classID)
		list := make([]submittedBy, 0, len(submittedIDs))
		for _, e := range h.Enrollments.List(classID) {
			if !submittedIDs[e.LearnerID] {
				continue
			}
			name := names[e.LearnerID]
			if name == "" {
				name = e.Username
			}
			list = append(list, submittedBy{LearnerID: e.LearnerID, Name: name})
		}
		items = append(items, progressItem{
			AssignmentID:   a.ID,
			Title:          a.Title,
			Submitted:      list,
			SubmittedCount: len(list),
			RosterCount:    rosterCount,
		})
	}
	return items
}

func (h *SharedHandler) learnerNames(classID string) map[string]string {
	names := map[string]string{}
	for _, e := range h.Enrollments.List(classID) {
		if learner, found := h.Learners.Get(e.LearnerID); found {
			names[e.LearnerID] = learner.Name
		}
	}
	return names
}
