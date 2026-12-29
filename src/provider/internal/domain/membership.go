package domain

import "time"

// 班级内角色（区别于身份云的平台角色 admin/空）。
const (
	ClassRoleMonitor        = "monitor"         // 班长
	ClassRoleViceMonitor    = "vice_monitor"    // 副班长
	ClassRoleStudyCommittee = "study_committee" // 学习委员
	ClassRoleCommittee      = "committee"       // 其他委员
	ClassRoleAssistant      = "assistant"       // 班助（班主任助理）
	ClassRoleRepresentative = "representative"  // 班级代表大会代表
	ClassRoleMember         = "member"          // 普通学员
)

// 成员任期状态。
const (
	MembershipAppointed = "appointed" // 已任命（任期未开始也可用）
	MembershipActive    = "active"    // 在任
	MembershipEnded     = "ended"     // 任期结束（正常换届）
	MembershipRevoked   = "revoked"   // 被提前收回
)

// 班委动作域。班委写操作按「所属班级 + 动作域」授权；
// 任命/改角色/跨班等管理动作不在此列，仍需平台 admin。
const (
	ActionAssignmentManage = "assignment:manage" // 布置/维护作业
	ActionSubmissionReview = "submission:review" // 核对/评审提交
	ActionNoteManage       = "note:manage"       // 周会纪要与待办
	ActionToolUse          = "tool:use"          // 班务工具
)

// classRoleDuties 是各班级角色的默认可执行动作域。
// member / representative 不含班委写动作；assistant 承担总结与纪要。
var classRoleDuties = map[string][]string{
	ClassRoleMonitor: {
		ActionAssignmentManage, ActionSubmissionReview, ActionNoteManage, ActionToolUse,
	},
	ClassRoleViceMonitor: {
		ActionAssignmentManage, ActionSubmissionReview, ActionNoteManage, ActionToolUse,
	},
	ClassRoleStudyCommittee: {
		ActionAssignmentManage, ActionSubmissionReview, ActionNoteManage, ActionToolUse,
	},
	ClassRoleCommittee: {
		ActionSubmissionReview, ActionNoteManage, ActionToolUse,
	},
	ClassRoleAssistant: {
		ActionNoteManage, ActionToolUse,
	},
	ClassRoleRepresentative: {},
	ClassRoleMember:         {},
}

// ClassMembership 是学员在某个班级的角色与任期（独立于 Enrollment 学籍）。
// 同一学员在同一班级可保留历史任期记录（换届后旧记录 ended、新建 active），
// 因此唯一性只约束「当前在任」，由 store 守卫。
type ClassMembership struct {
	ID          string   `json:"id"`
	ClassID     string   `json:"class_id"`
	LearnerID   string   `json:"learner_id"`
	Role        string   `json:"role"`
	Duty        []string `json:"duty,omitempty"`
	TermStart   string   `json:"term_start,omitempty"`
	TermEnd     string   `json:"term_end,omitempty"`
	Status      string   `json:"status"`
	AppointedBy string   `json:"appointed_by,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

// ValidClassRole 判断角色是否在枚举内。
func ValidClassRole(role string) bool {
	_, ok := classRoleDuties[role]
	return ok
}

// DefaultDuties 返回角色的默认动作域副本；未知角色返回 nil。
func DefaultDuties(role string) []string {
	src, ok := classRoleDuties[role]
	if !ok {
		return nil
	}
	return append([]string(nil), src...)
}

// EffectiveDuties 返回实际动作域：显式 Duty 非空时以它为准，否则取角色默认。
func (m ClassMembership) EffectiveDuties() []string {
	if len(m.Duty) > 0 {
		return append([]string(nil), m.Duty...)
	}
	return DefaultDuties(m.Role)
}

// IsCurrent 判断该任期在 at 时刻是否当前有效：
// 状态为 appointed/active，且（若设置了任期）当前时间落在 [TermStart, TermEnd] 内。
// 时间字段使用 RFC3339 或日期（YYYY-MM-DD）；解析失败的边界按「不限制」处理，
// 非法格式由 store/handler 校验拦截。
func (m ClassMembership) IsCurrent(at time.Time) bool {
	if m.Status != MembershipAppointed && m.Status != MembershipActive {
		return false
	}
	if start, ok := parseTermBoundary(m.TermStart); ok && at.Before(start) {
		return false
	}
	if end, ok := parseTermBoundary(m.TermEnd); ok && at.After(end) {
		return false
	}
	return true
}

// Allows 判断在 at 时刻该成员是否可执行某动作。
func (m ClassMembership) Allows(action string, at time.Time) bool {
	if !m.IsCurrent(at) {
		return false
	}
	for _, d := range m.EffectiveDuties() {
		if d == action {
			return true
		}
	}
	return false
}

// parseTermBoundary 解析 RFC3339 或 YYYY-MM-DD；空串返回 ok=false（表示无此边界）。
func parseTermBoundary(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		// 日期型 TermEnd 视为当天结束，TermStart 视为当天开始。
		return t, true
	}
	return time.Time{}, false
}
