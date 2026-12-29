package domain

import (
	"testing"
	"time"
)

func TestClassMembership_RoleDuties(t *testing.T) {
	if !ValidClassRole(ClassRoleMonitor) || !ValidClassRole(ClassRoleStudyCommittee) {
		t.Fatal("built-in roles should be valid")
	}
	if ValidClassRole("not-a-role") {
		t.Fatal("unknown role should be invalid")
	}
	monitor := ClassMembership{Role: ClassRoleMonitor, Status: MembershipActive}
	if !monitor.Allows(ActionAssignmentManage, time.Now()) {
		t.Fatal("monitor should manage assignments by default")
	}
	rep := ClassMembership{Role: ClassRoleRepresentative, Status: MembershipActive}
	if rep.Allows(ActionAssignmentManage, time.Now()) {
		t.Fatal("representative should have no committee write duties")
	}
}

func TestClassMembership_ExplicitDutyOverridesDefault(t *testing.T) {
	m := ClassMembership{Role: ClassRoleMonitor, Status: MembershipActive, Duty: []string{ActionNoteManage}}
	if m.Allows(ActionAssignmentManage, time.Now()) {
		t.Fatal("explicit Duty should replace default role duties")
	}
	if !m.Allows(ActionNoteManage, time.Now()) {
		t.Fatal("explicit duty should be allowed")
	}
}

func TestClassMembership_TermWindow(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

	// 未开始
	future := ClassMembership{Role: ClassRoleCommittee, Status: MembershipActive,
		TermStart: "2027-01-05"}
	if future.IsCurrent(now) || future.Allows(ActionToolUse, now) {
		t.Fatal("membership before term start must be inactive")
	}

	// 已结束
	past := ClassMembership{Role: ClassRoleCommittee, Status: MembershipActive,
		TermStart: "2026-09-01", TermEnd: "2026-12-20"}
	if past.IsCurrent(now) {
		t.Fatal("membership after term end must be inactive")
	}

	// 任期内（日期型边界）
	inside := ClassMembership{Role: ClassRoleCommittee, Status: MembershipActive,
		TermStart: "2026-12-01", TermEnd: "2026-12-31"}
	if !inside.IsCurrent(now) || !inside.Allows(ActionToolUse, now) {
		t.Fatal("membership inside date window should be active")
	}

	// 状态被回收
	revoked := ClassMembership{Role: ClassRoleMonitor, Status: MembershipRevoked}
	if revoked.Allows(ActionAssignmentManage, now) {
		t.Fatal("revoked membership must not authorize")
	}
}

func TestClassMembership_EndedStatusInactiveEvenWithoutWindow(t *testing.T) {
	m := ClassMembership{Role: ClassRoleMonitor, Status: MembershipEnded}
	if m.IsCurrent(time.Now()) {
		t.Fatal("ended status must be inactive")
	}
}
