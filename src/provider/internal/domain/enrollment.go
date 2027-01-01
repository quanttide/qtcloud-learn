package domain

// 学籍来源。
const (
	EnrollmentSourceClass   = "课堂报名"
	EnrollmentSourceRecruit = "招聘应试"
	EnrollmentSourceAdmin   = "管理导入"
)

// 学籍状态。
const (
	EnrollmentStatusLearning  = "学习中"
	EnrollmentStatusPreparing = "备考"
	EnrollmentStatusCandidate = "候选"
	EnrollmentStatusGraduated = "已结业"
)

// Enrollment 是学籍记录：保留 toolkit 核心字段并增加来源与状态。
type Enrollment struct {
	ClassID   string `json:"class_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
	Source    string `json:"source,omitempty"`
	Status    string `json:"status,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// IsValidEnrollmentSource 判定学籍来源是否合法。
func IsValidEnrollmentSource(s string) bool {
	return s == EnrollmentSourceClass || s == EnrollmentSourceRecruit || s == EnrollmentSourceAdmin
}

// IsValidEnrollmentStatus 判定学籍状态是否合法。
func IsValidEnrollmentStatus(s string) bool {
	return s == EnrollmentStatusLearning || s == EnrollmentStatusPreparing ||
		s == EnrollmentStatusCandidate || s == EnrollmentStatusGraduated
}

// NormalizeEnrollmentSource 空缺省「管理导入」。
func NormalizeEnrollmentSource(s string) string {
	if s == "" {
		return EnrollmentSourceAdmin
	}
	return s
}

// NormalizeEnrollmentStatus 空缺省「学习中」。
func NormalizeEnrollmentStatus(s string) string {
	if s == "" {
		return EnrollmentStatusLearning
	}
	return s
}
