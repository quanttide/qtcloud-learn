package store

import (
	"errors"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func newMembershipFixture(t *testing.T) (*MembershipStore, *ClassStore, *LearnerStore) {
	t.Helper()
	ms := NewMembershipStore()
	cs := NewClassStore()
	ls := NewLearnerStore()
	if _, err := cs.Create(&domain.Class{
		ID: "c1", Course: "production-internship", Name: "生产实习班",
		Status: domain.ClassStatusRunning,
	}); err != nil {
		t.Fatalf("class: %v", err)
	}
	if _, err := ls.Create(&domain.Learner{ID: "l1", Name: "张三", UserID: "sub-1"}); err != nil {
		t.Fatalf("learner l1: %v", err)
	}
	if _, err := ls.Create(&domain.Learner{ID: "l2", Name: "李四", UserID: "sub-2"}); err != nil {
		t.Fatalf("learner l2: %v", err)
	}
	return ms, cs, ls
}

func TestMembershipStore_CreateAndAuthorize(t *testing.T) {
	ms, _, _ := newMembershipFixture(t)

	m, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleStudyCommittee,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if m.ID == "" || m.Status != domain.MembershipActive {
		t.Fatalf("defaults not applied: %+v", m)
	}
	if len(m.Duty) == 0 {
		t.Fatal("default duties should be populated")
	}

	now := time.Now()
	if !ms.Authorize("l1", "c1", domain.ActionSubmissionReview, now) {
		t.Fatal("study committee should review submissions")
	}
	if !ms.Authorize("l1", "c1", domain.ActionAssignmentManage, now) {
		t.Fatal("study committee should manage assignments")
	}
	if ms.Authorize("l2", "c1", domain.ActionSubmissionReview, now) {
		t.Fatal("non-member must not be authorized")
	}
	if ms.Authorize("l1", "other-class", domain.ActionSubmissionReview, now) {
		t.Fatal("cross-class action must be denied")
	}
}

func TestMembershipStore_DuplicateActiveRejectedButHistoryAllowed(t *testing.T) {
	ms, _, _ := newMembershipFixture(t)

	if _, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleCommittee,
	}); err != nil {
		t.Fatalf("first active: %v", err)
	}
	if _, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleMonitor,
	}); !errors.Is(err, ErrMembershipExists) {
		t.Fatalf("second active err = %v, want ErrMembershipExists", err)
	}

	// 结束旧任期后允许新一届 active（换届）。
	rows := ms.ListByClass("c1")
	if len(rows) != 1 {
		t.Fatalf("want 1 row, got %d", len(rows))
	}
	ended := domain.MembershipEnded
	if _, err := ms.Update(rows[0].ID, MembershipPatch{Status: &ended}); err != nil {
		t.Fatalf("end term: %v", err)
	}
	if _, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleMonitor,
	}); err != nil {
		t.Fatalf("new term after handover should be allowed: %v", err)
	}
	if got := ms.CurrentForLearner("l1", time.Now()); len(got) != 1 || got[0].Role != domain.ClassRoleMonitor {
		t.Fatalf("current membership = %+v, want monitor", got)
	}
}

func TestMembershipStore_InvalidRoleAndStatus(t *testing.T) {
	ms, _, _ := newMembershipFixture(t)
	if _, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: "wizard",
	}); !errors.Is(err, ErrInvalidMembershipRole) {
		t.Fatalf("bad role err = %v, want ErrInvalidMembershipRole", err)
	}
	bad := "frozen"
	if _, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l2", Role: domain.ClassRoleMember, Status: bad,
	}); !errors.Is(err, ErrInvalidMembershipStatus) {
		t.Fatalf("bad status err = %v, want ErrInvalidMembershipStatus", err)
	}
}

func TestMembershipStore_UpdateRoleResetsDutiesUnlessProvided(t *testing.T) {
	ms, _, _ := newMembershipFixture(t)
	m, err := ms.Create(&domain.ClassMembership{
		ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleMonitor,
		Duty: []string{domain.ActionNoteManage},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	role := domain.ClassRoleRepresentative
	updated, err := ms.Update(m.ID, MembershipPatch{Role: &role})
	if err != nil {
		t.Fatalf("Update role: %v", err)
	}
	if len(updated.Duty) != 0 {
		t.Fatalf("role change without explicit duty should reset to role defaults, got %v", updated.Duty)
	}

	// 显式 Duty 覆盖。
	role2 := domain.ClassRoleCommittee
	duties := []string{domain.ActionToolUse}
	updated2, err := ms.Update(m.ID, MembershipPatch{Role: &role2, Duty: &duties})
	if err != nil {
		t.Fatalf("Update with duty: %v", err)
	}
	if len(updated2.Duty) != 1 || updated2.Duty[0] != domain.ActionToolUse {
		t.Fatalf("explicit duties = %v", updated2.Duty)
	}
}

func TestMembershipStore_PersistReload(t *testing.T) {
	dir := t.TempDir()
	p := NewFilePersister(dir)

	ms := NewMembershipStore(NewSnapshotStorage(p))
	if _, err := ms.Create(&domain.ClassMembership{
		ID: "mem-1", ClassID: "c1", LearnerID: "l1", Role: domain.ClassRoleMonitor,
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// 用同一持久化后端新建 store，模拟重启加载 membership.json。
	reloaded := NewMembershipStore(NewSnapshotStorage(p))
	got, ok := reloaded.Get("mem-1")
	if !ok {
		t.Fatal("membership should survive reload")
	}
	if got.Role != domain.ClassRoleMonitor || got.ClassID != "c1" {
		t.Fatalf("reloaded = %+v", got)
	}
	if !reloaded.Authorize("l1", "c1", domain.ActionAssignmentManage, time.Now()) {
		t.Fatal("authorization should work after reload")
	}
}
