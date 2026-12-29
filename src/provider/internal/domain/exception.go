package domain

// 例外类型：对账后需要班委人工处理的非「已交」情况。
const (
	ExceptionKindMissing       = "missing"
	ExceptionKindOutsideRoster = "outside_roster"
	ExceptionKindUnbound       = "unbound"
)

// 例外处理状态。
const (
	ExceptionStatusOpen    = "open"
	ExceptionStatusHandled = "handled"
)

// 例外处理结论（班委逐条选择）。
const (
	ExceptionResolutionConfirmed = "confirmed"
	ExceptionResolutionWaived    = "waived"
	ExceptionResolutionNoted     = "noted"
)

// ExceptionRecord 是一条例外处理留痕：谁、何时、以什么结论/备注处理了
// 某次作业的某个 learner 的例外。同一例外可多次处理，记录追加保存。
type ExceptionRecord struct {
	ID            string `json:"id"`
	AssignmentID  string `json:"assignment_id"`
	ClassID       string `json:"class_id"`
	LearnerID     string `json:"learner_id"`
	LearnerName   string `json:"learner_name,omitempty"`
	Kind          string `json:"kind"`
	Resolution    string `json:"resolution"`
	Note          string `json:"note,omitempty"`
	HandledBy     string `json:"handled_by"`
	HandledByName string `json:"handled_by_name,omitempty"`
	HandledAt     string `json:"handled_at"`
}
