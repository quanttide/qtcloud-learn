package domain

// 结业结论。
const (
	GraduationConclusionPassed = "通过"
	GraduationConclusionFailed = "不通过"
)

// Graduation 是班级结业记录：与 Entitlement 分开存，结业不自动改资格。
type Graduation struct {
	ID         string `json:"id"`
	ClassID    string `json:"class_id"`
	LearnerID  string `json:"learner_id"`
	Conclusion string `json:"conclusion"`
	Note       string `json:"note,omitempty"`
	RecordedBy string `json:"recorded_by,omitempty"`
	RecordedAt string `json:"recorded_at,omitempty"`
}

// IsValidGraduationConclusion 判定结业结论是否合法。
func IsValidGraduationConclusion(s string) bool {
	return s == GraduationConclusionPassed || s == GraduationConclusionFailed
}
