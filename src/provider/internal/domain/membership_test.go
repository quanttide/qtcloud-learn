package domain

import (
	"testing"
	"time"
)

func TestClassMembership_SimpleStudentAndAdmin(t *testing.T) {
	if !ValidClassRole(ClassRoleAdmin) || !ValidClassRole(ClassRoleMember) {
		t.Fatal("admin and member roles should be valid")
	}
	if ValidClassRole("not-a-role") {
		t.Fatal("unknown role should be invalid")
	}

	admin := ClassMembership{Role: ClassRoleAdmin, Status: MembershipActive}
	if !admin.Allows(ActionAssignmentManage, time.Now()) ||
		!admin.Allows(ActionSubmissionReview, time.Now()) {
		t.Fatal("class admin should manage assignments and review submissions")
	}

	student := ClassMembership{Role: ClassRoleMember, Status: MembershipActive}
	if student.Allows(ActionAssignmentManage, time.Now()) ||
		student.Allows(ActionSubmissionReview, time.Now()) {
		t.Fatal("student should not have class management permissions")
	}
}

func TestClassMembership_LegacyCommitteeRolesRemainManagers(t *testing.T) {
	for _, role := range []string{
		ClassRoleMonitor,
		ClassRoleViceMonitor,
		ClassRoleStudyCommittee,
		ClassRoleCommittee,
		ClassRoleAssistant,
	} {
		m := ClassMembership{Role: role, Status: MembershipActive}
		if !m.Allows(ActionSubmissionReview, time.Now()) {
			t.Fatalf("legacy role %s should be authorized as class manager", role)
		}
	}

	rep := ClassMembership{Role: ClassRoleRepresentative, Status: MembershipActive}
	if rep.Allows(ActionAssignmentManage, time.Now()) {
		t.Fatal("representative should remain a non-manager historical role")
	}
}

func TestClassMembership_TermWindow(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

	// 未开始
	future := ClassMembership{Role: ClassRoleAdmin, Status: MembershipActive,
		TermStart: "2027-01-05"}
	if future.IsCurrent(now) || future.Allows(ActionAssignmentManage, now) {
		t.Fatal("membership before term start must be inactive")
	}

	// 已结束
	past := ClassMembership{Role: ClassRoleAdmin, Status: MembershipActive,
		TermStart: "2026-09-01", TermEnd: "2026-12-20"}
	if past.IsCurrent(now) {
		t.Fatal("membership after term end must be inactive")
	}

	// 任期内（日期型边界）
	inside := ClassMembership{Role: ClassRoleAdmin, Status: MembershipActive,
		TermStart: "2026-12-01", TermEnd: "2026-12-31"}
	if !inside.IsCurrent(now) || !inside.Allows(ActionAssignmentManage, now) {
		t.Fatal("membership inside date window should be active")
	}

	// 状态被回收
	revoked := ClassMembership{Role: ClassRoleAdmin, Status: MembershipRevoked}
	if revoked.Allows(ActionAssignmentManage, now) {
		t.Fatal("revoked membership must not authorize")
	}
}

func TestClassMembership_EndedStatusInactiveEvenWithoutWindow(t *testing.T) {
	m := ClassMembership{Role: ClassRoleAdmin, Status: MembershipEnded}
	if m.IsCurrent(time.Now()) {
		t.Fatal("ended status must be inactive")
	}
}
