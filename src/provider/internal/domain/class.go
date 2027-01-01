package domain

// 班级阶段：教学中 / 已结业 / 已归档。
const (
	ClassPhaseTeaching = "teaching"
	ClassPhaseClosed   = "closed"
	ClassPhaseArchived = "archived"
)

// IsValidClassPhase 判定班级阶段是否合法。
func IsValidClassPhase(p string) bool {
	return p == ClassPhaseTeaching || p == ClassPhaseClosed || p == ClassPhaseArchived
}

// ClassStatusRank returns the lifecycle step of a class status.
// recruiting = 0, running = 1, closed = 2; ok is false for unknown values.
func ClassStatusRank(status ClassStatus) (int, bool) {
	switch status {
	case ClassStatusRecruiting:
		return 0, true
	case ClassStatusRunning:
		return 1, true
	case ClassStatusClosed:
		return 2, true
	default:
		return 0, false
	}
}
