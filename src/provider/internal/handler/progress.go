package handler

import (
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// ProgressHandler 提供班级进度：按 learner 统计练习类作业应交/已交与最近提交时间，
// 考试类作业单列考试状态（exam_id 与最近提交 step），不计入练习进度。
type ProgressHandler struct {
	Classes         *store.ClassStore
	Enrollments     *store.EnrollmentStore
	Learners        *store.LearnerStore
	Assignments     *store.AssignmentStore
	Submissions     *store.SubmissionStore
	Exams           *store.ExaminationStore
	ExamSubmissions *store.ExamSubmissionStore
	Grants          *store.GrantStore
	Auth            *identity.Client
}

func NewProgressHandler(classes *store.ClassStore, enrollments *store.EnrollmentStore,
	learners *store.LearnerStore, assignments *store.AssignmentStore, submissions *store.SubmissionStore,
	exams *store.ExaminationStore, examSubmissions *store.ExamSubmissionStore,
	grants *store.GrantStore, auth *identity.Client) *ProgressHandler {
	return &ProgressHandler{
		Classes: classes, Enrollments: enrollments, Learners: learners,
		Assignments: assignments, Submissions: submissions,
		Exams: exams, ExamSubmissions: examSubmissions, Grants: grants, Auth: auth,
	}
}

type learnerProgressView struct {
	LearnerID         string `json:"learner_id"`
	Name              string `json:"name,omitempty"`
	PracticeTotal     int    `json:"practice_total"`
	PracticeSubmitted int    `json:"practice_submitted"`
	LastSubmittedAt   string `json:"last_submitted_at,omitempty"`
	ExamID            string `json:"exam_id"`
	LatestStep        string `json:"latest_step"`
}

type classProgressResponse struct {
	ClassID  string                `json:"class_id"`
	Learners []learnerProgressView `json:"learners"`
}

// ByClass GET /classes/{id}/progress。
func (h *ProgressHandler) ByClass(w http.ResponseWriter, r *http.Request) {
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
	if !h.canReadClass(user, classID) {
		writeError(w, http.StatusForbidden, codeClassForbidden, "not a member of this class")
		return
	}

	practiceIDs := make([]string, 0)
	for _, a := range h.Assignments.ListByClass(classID) {
		if domain.NormalizeAssignmentType(a.Type) == domain.AssignmentTypePractice {
			practiceIDs = append(practiceIDs, a.ID)
		}
	}
	practiceSet := map[string]bool{}
	for _, id := range practiceIDs {
		practiceSet[id] = true
	}

	roster := h.Enrollments.List(classID)
	seen := map[string]bool{}
	learners := make([]string, 0, len(roster))
	for _, e := range roster {
		if seen[e.LearnerID] {
			continue
		}
		seen[e.LearnerID] = true
		learners = append(learners, e.LearnerID)
	}
	sort.Strings(learners)

	// 考试状态取本班最新一场考试（无考试则 exam_id / latest_step 为空）。
	var exam *domain.Examination
	if h.Exams != nil {
		exams := h.Exams.ListByClass(classID)
		if len(exams) > 0 {
			exam = exams[len(exams)-1]
		}
	}

	views := make([]learnerProgressView, 0, len(learners))
	for _, learnerID := range learners {
		view := learnerProgressView{
			LearnerID:     learnerID,
			PracticeTotal: len(practiceIDs),
		}
		if l, found := h.Learners.Get(learnerID); found {
			view.Name = l.Name
		}
		submittedPractice := map[string]bool{}
		latestAt := ""
		for _, id := range practiceIDs {
			subs := h.Submissions.ListByAssignment(id)
			for _, sub := range subs {
				if sub.LearnerID != learnerID || !practiceSet[id] {
					continue
				}
				submittedPractice[id] = true
				if sub.SubmittedAt > latestAt {
					latestAt = sub.SubmittedAt
				}
			}
		}
		view.PracticeSubmitted = len(submittedPractice)
		view.LastSubmittedAt = latestAt

		if exam != nil {
			view.ExamID = exam.ID
			latestStep := ""
			latestAt = ""
			for _, sub := range h.ExamSubmissions.ListByExam(exam.ID) {
				if sub.LearnerID != learnerID {
					continue
				}
				if sub.SubmittedAt >= latestAt {
					latestStep = sub.Step
					latestAt = sub.SubmittedAt
				}
			}
			view.LatestStep = latestStep
		}
		views = append(views, view)
	}
	writeJSON(w, http.StatusOK, classProgressResponse{ClassID: classID, Learners: views})
}

func (h *ProgressHandler) canReadClass(user identity.User, classID string) bool {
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
