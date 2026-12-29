package store

import (
	"errors"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

func TestLearnerStore_CRUD(t *testing.T) {
	s := NewLearnerStore()

	if got := s.List(); len(got) != 0 {
		t.Fatalf("List() = %d", len(got))
	}
	if _, ok := s.Get("x"); ok {
		t.Fatal("Get() nonexistent ok = true")
	}

	l, err := s.Create(&domain.Learner{UserID: "user-123", Name: "张三"})
	if err != nil || l.ID == "" || l.UserID != "user-123" || l.Name != "张三" {
		t.Fatalf("Create() = %+v, err=%v", l, err)
	}

	explicit, err := s.Create(&domain.Learner{ID: "learner-1", Name: "李四"})
	if err != nil || explicit.ID != "learner-1" {
		t.Fatalf("Create explicit id = %+v, err=%v", explicit, err)
	}
	if _, err := s.Create(&domain.Learner{ID: "learner-1", Name: "重复"}); !errors.Is(err, ErrLearnerExists) {
		t.Fatalf("duplicate Create err = %v, want ErrLearnerExists", err)
	}

	updated, err := s.Update(&domain.Learner{ID: l.ID, UserID: "user-456", Name: "张三丰", Badge: "b", Bio: "bio", Note: "n"})
	if err != nil || updated.UserID != "user-456" || updated.Name != "张三丰" || updated.Badge != "b" || updated.Bio != "bio" || updated.Note != "n" {
		t.Fatalf("Update() = %+v, err=%v", updated, err)
	}
	if _, err := s.Update(&domain.Learner{ID: "x"}); err == nil {
		t.Fatal("Update() nonexistent err = nil")
	}
	if _, err := s.Create(&domain.Learner{UserID: "user-456", Name: "冲突账号"}); !errors.Is(err, ErrLearnerUserIDExists) {
		t.Fatalf("Create duplicate user_id err = %v, want ErrLearnerUserIDExists", err)
	}
	if _, err := s.Update(&domain.Learner{ID: explicit.ID, UserID: "user-456", Name: "李四"}); !errors.Is(err, ErrLearnerUserIDExists) {
		t.Fatalf("Update duplicate user_id err = %v, want ErrLearnerUserIDExists", err)
	}
	if rows := s.ListSorted(); len(rows) != 2 || rows[0].ID > rows[1].ID {
		t.Fatalf("ListSorted() = %+v", rows)
	}

	if ok := s.Delete(l.ID); !ok {
		t.Fatal("Delete() ok = false")
	}
	if ok := s.Delete(l.ID); ok {
		t.Fatal("Delete() again ok = true")
	}
	if ok := s.Delete("x"); ok {
		t.Fatal("Delete() nonexistent ok = true")
	}
}

func TestArtifactStore_CRUDAndFilters(t *testing.T) {
	s := NewLearnArtifactStore()

	if rows := s.ListFiltered("", "", "", ""); len(rows) != 0 {
		t.Fatalf("ListFiltered() = %d", len(rows))
	}

	first, err := s.Create(&domain.LearnArtifact{
		ID: "a-1", LearnerID: "l-1", ClassID: "c-1", ClassName: "AI编程班",
		Title: "作品一", Note: "说明", State: "已完成", URL: "https://example.com/1",
	})
	if err != nil || first.ID != "a-1" {
		t.Fatalf("Create = %+v, err=%v", first, err)
	}
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-1"}); !errors.Is(err, ErrArtifactExists) {
		t.Fatalf("duplicate err = %v", err)
	}
	if _, err := s.Create(&domain.LearnArtifact{
		ID: "a-2", LearnerID: "l-2", ClassID: "c-2", ClassName: "AI创意班",
		Title: "作品二", Note: "说明", State: "进行中", URL: "https://example.com/2",
	}); err != nil {
		t.Fatalf("Create second: %v", err)
	}

	if rows := s.ListFiltered("l-1", "", "", ""); len(rows) != 1 || rows[0].ID != "a-1" {
		t.Fatalf("filter learner = %+v", rows)
	}
	if rows := s.ListFiltered("", "c-2", "", ""); len(rows) != 1 || rows[0].ID != "a-2" {
		t.Fatalf("filter class = %+v", rows)
	}
	if rows := s.ListFiltered("", "", "AI编程班", ""); len(rows) != 1 || rows[0].ID != "a-1" {
		t.Fatalf("filter class name = %+v", rows)
	}
	if rows := s.ListFiltered("", "", "", ""); len(rows) != 2 || rows[0].ID != "a-1" || rows[1].ID != "a-2" {
		t.Fatalf("list sorted = %+v", rows)
	}

	updated, err := s.Update(&domain.LearnArtifact{
		ID: "a-1", LearnerID: "l-1", ClassID: "c-1", ClassName: "AI编程班",
		Title: "作品一（改）", Note: "新说明", State: "已封版", URL: "https://example.com/1",
	})
	if err != nil || updated.Title != "作品一（改）" || updated.State != "已封版" {
		t.Fatalf("Update = %+v, err=%v", updated, err)
	}
	if _, err := s.Update(&domain.LearnArtifact{ID: "missing"}); !errors.Is(err, corestorage.ErrNotFound) {
		t.Fatalf("Update nonexistent err = %v, want not found", err)
	}
	if !s.Delete("a-1") {
		t.Fatal("Delete ok = false")
	}
	if s.Delete("a-1") {
		t.Fatal("Delete again ok = true")
	}
}
