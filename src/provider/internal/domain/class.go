package domain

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
