package domain

import (
	"strings"
	"time"
)

// 考试状态。
const (
	ExamStatusDraft  = "draft"
	ExamStatusOpen   = "open"
	ExamStatusClosed = "closed"
)

// 期末考四步。
const (
	ExamStepProposal = "提案"
	ExamStepMidterm  = "中期"
	ExamStepDelivery = "交付"
	ExamStepRetro    = "复盘"
)

// 判定结论。
const (
	ExamConclusionPassed = "passed"
	ExamConclusionFailed = "failed"
)

// ExamWindow 是考试窗口（RFC3339 时间）。
type ExamWindow struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

// Examination 是一次课程考试，锚定现有班级。
type Examination struct {
	ID             string     `json:"id"`
	ClassID        string     `json:"class_id"`
	AssignmentID   string     `json:"assignment_id,omitempty"`
	CourseID       string     `json:"course_id"`
	CourseVersion  string     `json:"course_version,omitempty"`
	CriteriaSource string     `json:"criteria_source,omitempty"`
	LessonIDs      []string   `json:"lesson_ids"`
	AttemptsLimit  int        `json:"attempts_limit"`
	Window         ExamWindow `json:"window"`
	Status         string     `json:"status"`
	CreatedAt      string     `json:"created_at,omitempty"`
	UpdatedAt      string     `json:"updated_at,omitempty"`
}

// ExamSubmission 是考试某一步某轮的一次提交；每轮留档不覆盖。
type ExamSubmission struct {
	ID          string      `json:"id"`
	ExamID      string      `json:"exam_id"`
	LearnerID   string      `json:"learner_id"`
	Step        string      `json:"step"`
	Round       int         `json:"round"`
	Payload     ExamPayload `json:"payload"`
	SubmittedAt string      `json:"submitted_at,omitempty"`
}

// ExamPayload 是提交的作答内容。
type ExamPayload struct {
	URL  string `json:"url,omitempty"`
	Note string `json:"note,omitempty"`
}

// ExamCheck 是逐条 criterion 的判定。
type ExamCheck struct {
	CriterionID string `json:"criterion_id"`
	Passed      bool   `json:"passed"`
	Note        string `json:"note,omitempty"`
}

// ExamGradeHistory 保存改判前的判定快照。
type ExamGradeHistory struct {
	Checks     []ExamCheck `json:"checks"`
	Conclusion string      `json:"conclusion"`
	Grader     string      `json:"grader"`
	GradedAt   string      `json:"graded_at"`
}

// ExamGrade 是某学员在某次考试的逐条判定与结论。
type ExamGrade struct {
	ID         string             `json:"id"`
	ExamID     string             `json:"exam_id"`
	LearnerID  string             `json:"learner_id"`
	Checks     []ExamCheck        `json:"checks"`
	Conclusion string             `json:"conclusion"`
	Grader     string             `json:"grader"`
	GradedAt   string             `json:"graded_at,omitempty"`
	History    []ExamGradeHistory `json:"history"`
}

// Entitlement 是考试通过后派生的当前有效资格；对外只读这一条。
type Entitlement struct {
	LearnerID     string `json:"learner_id"`
	CourseID      string `json:"course_id"`
	ExamID        string `json:"exam_id"`
	CourseVersion string `json:"course_version,omitempty"`
	Conclusion    string `json:"conclusion"`
	GrantedAt     string `json:"granted_at,omitempty"`
	ExpiresAt     string `json:"expires_at,omitempty"`
}

// 资格事件类型：签发 / 被新考取代 / 课程版本变更过期 / 撤回。
const (
	EntitlementEventGrant     = "grant"
	EntitlementEventSupersede = "supersede"
	EntitlementEventExpire    = "expire"
	EntitlementEventRevoke    = "revoke"
)

// EntitlementEvent 是资格账本的一条追加式事件（写入只加不删）。
type EntitlementEvent struct {
	ID            string `json:"id"`
	LearnerID     string `json:"learner_id"`
	CourseID      string `json:"course_id"`
	ExamID        string `json:"exam_id,omitempty"`
	CourseVersion string `json:"course_version,omitempty"`
	Kind          string `json:"kind"`
	Conclusion    string `json:"conclusion,omitempty"`
	At            string `json:"at,omitempty"`
	By            string `json:"by,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// IsValidExamStatus 判定考试状态是否合法。
func IsValidExamStatus(s string) bool {
	return s == ExamStatusDraft || s == ExamStatusOpen || s == ExamStatusClosed
}

// IsValidExamStep 判定期末考步骤是否合法。
func IsValidExamStep(s string) bool {
	return s == ExamStepProposal || s == ExamStepMidterm || s == ExamStepDelivery || s == ExamStepRetro
}

// ValidateExamWindow 校验考试窗口：两个时间均为 RFC3339 且 open < close。
func ValidateExamWindow(w ExamWindow) bool {
	open, err := time.Parse(time.RFC3339, strings.TrimSpace(w.Open))
	if err != nil {
		return false
	}
	closeAt, err := time.Parse(time.RFC3339, strings.TrimSpace(w.Close))
	if err != nil {
		return false
	}
	return open.Before(closeAt)
}

// ValidateExamGrade 校验判定：至少一条 check、结论合法、有未过项不得 passed。
func ValidateExamGrade(checks []ExamCheck, conclusion string) bool {
	if len(checks) == 0 {
		return false
	}
	if conclusion != ExamConclusionPassed && conclusion != ExamConclusionFailed {
		return false
	}
	allPassed := true
	for _, c := range checks {
		if strings.TrimSpace(c.CriterionID) == "" {
			return false
		}
		if !c.Passed {
			allPassed = false
		}
	}
	if conclusion == ExamConclusionPassed && !allPassed {
		return false
	}
	return true
}
