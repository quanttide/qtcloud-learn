package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func TestClassStore_CRUDAndTransitions(t *testing.T) {
	s := NewClassStore()

	created, err := s.Create(&domain.Class{
		ID: "demo-1", Course: "demo", Name: "首期", Status: domain.ClassStatusRecruiting, Quota: "免费 3~5 名",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatalf("timestamps missing: %+v", created)
	}
	if _, err := s.Create(&domain.Class{ID: "demo-1", Course: "demo", Name: "重复", Status: domain.ClassStatusRecruiting}); !errors.Is(err, ErrClassExists) {
		t.Fatalf("duplicate Create err = %v, want ErrClassExists", err)
	}

	name := "首期（改）"
	updated, err := s.UpdateClass("demo-1", ClassPatch{Name: &name})
	if err != nil {
		t.Fatalf("UpdateClass partial: %v", err)
	}
	if updated.Name != "首期（改）" || updated.Course != "demo" || updated.Quota != "免费 3~5 名" || updated.Status != domain.ClassStatusRecruiting {
		t.Fatalf("partial update = %+v", updated)
	}

	// recruiting -> closed 跳级非法
	closed := "closed"
	if _, err := s.UpdateClass("demo-1", ClassPatch{Status: &closed}); err == nil {
		t.Fatal("skip transition should fail")
	} else {
		var te *ClassTransitionError
		if !errors.As(err, &te) || te.From != domain.ClassStatusRecruiting || te.To != domain.ClassStatusClosed {
			t.Fatalf("skip transition err = %v", err)
		}
	}

	// recruiting -> running 合法；同状态重试幂等
	running := "running"
	if _, err := s.UpdateClass("demo-1", ClassPatch{Status: &running}); err != nil {
		t.Fatalf("valid transition: %v", err)
	}
	if _, err := s.UpdateClass("demo-1", ClassPatch{Status: &running}); err != nil {
		t.Fatalf("same status retry: %v", err)
	}

	// running -> recruiting 回退非法
	recruiting := "recruiting"
	if _, err := s.UpdateClass("demo-1", ClassPatch{Status: &recruiting}); err == nil {
		t.Fatal("regression should fail")
	}

	invalid := "paused"
	if _, err := s.UpdateClass("demo-1", ClassPatch{Status: &invalid}); !errors.Is(err, ErrInvalidClassStatus) {
		t.Fatalf("invalid status err = %v, want ErrInvalidClassStatus", err)
	}
	empty := ""
	if _, err := s.UpdateClass("demo-1", ClassPatch{Course: &empty}); !errors.Is(err, ErrInvalidClassPatch) {
		t.Fatalf("empty course err = %v, want ErrInvalidClassPatch", err)
	}
	if _, err := s.UpdateClass("missing", ClassPatch{}); !errors.Is(err, ErrClassNotFound) {
		t.Fatalf("missing update err = %v, want ErrClassNotFound", err)
	}

	rows := s.ListSorted()
	if len(rows) != 1 || rows[0].ID != "demo-1" {
		t.Fatalf("ListSorted = %+v", rows)
	}
	if !s.Delete("demo-1") {
		t.Fatal("Delete ok = false")
	}
}

func TestClassPersistence(t *testing.T) {
	dir := t.TempDir()
	s1 := NewClassStore()
	s1.BaseStore.SetPersister(NewFilePersister(dir))
	if _, err := s1.Create(&domain.Class{ID: "demo-1", Course: "demo", Name: "首期", Status: domain.ClassStatusRecruiting}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	s2 := NewClassStore()
	s2.BaseStore.SetPersister(NewFilePersister(dir))
	if err := s2.BaseStore.Load("class.json"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	got, ok := s2.Get("demo-1")
	if !ok || got.Name != "首期" || got.Status != domain.ClassStatusRecruiting {
		t.Fatalf("restored = %+v, ok=%v", got, ok)
	}
}

func TestEnrollmentStore_IdempotentAndQueries(t *testing.T) {
	s := NewEnrollmentStore()

	row, created, err := s.Enroll(domain.Enrollment{ClassID: "c1", LearnerID: "l1", Username: "alice"})
	if err != nil || !created || row.CreatedAt == "" {
		t.Fatalf("Enroll = %+v, created=%v, err=%v", row, created, err)
	}
	again, created2, err := s.Enroll(domain.Enrollment{ClassID: "c1", LearnerID: "l1", Username: "alice"})
	if err != nil || created2 || again.CreatedAt != row.CreatedAt {
		t.Fatalf("duplicate Enroll = %+v, created=%v, err=%v", again, created2, err)
	}
	if _, _, err := s.Enroll(domain.Enrollment{ClassID: "c1", LearnerID: "l2", Username: "bob"}); err != nil {
		t.Fatalf("Enroll l2: %v", err)
	}
	if _, _, err := s.Enroll(domain.Enrollment{ClassID: "c2", LearnerID: "l1", Username: "alice"}); err != nil {
		t.Fatalf("Enroll c2: %v", err)
	}

	if got := len(s.List("c1")); got != 2 {
		t.Fatalf("List(c1) = %d, want 2", got)
	}
	if got := len(s.List("")); got != 3 {
		t.Fatalf("List(all) = %d, want 3", got)
	}
	if got := len(s.ByLearner("l1")); got != 2 {
		t.Fatalf("ByLearner(l1) = %d, want 2", got)
	}
	counts := s.Counts()
	if counts["c1"] != 2 || counts["c2"] != 1 {
		t.Fatalf("Counts = %v", counts)
	}
}

func TestEnrollmentPersistencePerRecord(t *testing.T) {
	dir := t.TempDir()
	s1 := NewEnrollmentStore()
	s1.SetPersister(NewFilePersister(dir))
	row, created, err := s1.Enroll(domain.Enrollment{ClassID: "c1", LearnerID: "l1", Username: "alice"})
	if err != nil || !created {
		t.Fatalf("Enroll = %+v, created=%v, err=%v", row, created, err)
	}
	path := filepath.Join(dir, "enr", "c1", "l1.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("enrollment object not written: %v", err)
	}

	s2 := NewEnrollmentStore()
	s2.SetPersister(NewFilePersister(dir))
	if err := s2.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	rows := s2.List("c1")
	if len(rows) != 1 || rows[0] != row {
		t.Fatalf("restored = %+v, want %+v", rows, row)
	}
	again, created2, err := s2.Enroll(domain.Enrollment{ClassID: "c1", LearnerID: "l1", Username: "alice"})
	if err != nil || created2 || again.CreatedAt != row.CreatedAt {
		t.Fatalf("replay after restart = %+v, created=%v, err=%v", again, created2, err)
	}
}
