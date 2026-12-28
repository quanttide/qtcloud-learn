package store

import (
	"errors"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func TestLearnerStore_SlugLookupAndConflict(t *testing.T) {
	s := NewLearnerStore()
	legacy, err := s.Create(&domain.Learner{ID: "learner-01-lijiehan", Name: "李婕菡"})
	if err != nil {
		t.Fatalf("create legacy: %v", err)
	}
	got, ok := s.FindBySlug("lijiehan")
	if !ok || got.ID != legacy.ID {
		t.Fatalf("FindBySlug(lijiehan) = %+v, %v", got, ok)
	}
	if _, ok := s.FindBySlug("learner-01-lijiehan"); ok {
		t.Fatal("internal id must not resolve as slug")
	}

	explicit, err := s.Create(&domain.Learner{ID: "lea-9", Name: "kza Yang", Slug: "kza"})
	if err != nil {
		t.Fatalf("create explicit: %v", err)
	}
	if got, ok := s.FindBySlug("kza"); !ok || got.ID != explicit.ID {
		t.Fatalf("FindBySlug(kza) = %+v, %v", got, ok)
	}
	if _, err := s.Create(&domain.Learner{ID: "lea-10", Name: "冲突", Slug: "kza"}); !errors.Is(err, ErrLearnerSlugExists) {
		t.Fatalf("create slug conflict err = %v", err)
	}
	if _, err := s.Update(&domain.Learner{ID: explicit.ID, Name: "kza", Slug: "lijiehan"}); !errors.Is(err, ErrLearnerSlugExists) {
		t.Fatalf("update slug conflict err = %v", err)
	}
}

func TestArtifactStore_FindBySlug(t *testing.T) {
	s := NewLearnArtifactStore()
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-1", LearnerID: "l-1", Slug: "demo-work"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, ok := s.FindBySlug("l-1", "demo-work")
	if !ok || got.ID != "a-1" {
		t.Fatalf("FindBySlug = %+v, %v", got, ok)
	}
	if _, ok := s.FindBySlug("l-2", "demo-work"); ok {
		t.Fatal("artifact must belong to requested learner")
	}
	if _, ok := s.FindBySlug("l-1", ""); ok {
		t.Fatal("empty slug must not match")
	}
}

func TestArtifactStore_SlugConflict(t *testing.T) {
	s := NewLearnArtifactStore()
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-1", LearnerID: "l-1", Slug: "demo-work"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-2", LearnerID: "l-1", Slug: "demo-work"}); !errors.Is(err, ErrArtifactSlugExists) {
		t.Fatalf("create conflict err = %v", err)
	}
	// 同一 slug 可以在不同 learner 下复用。
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-3", LearnerID: "l-2", Slug: "demo-work"}); err != nil {
		t.Fatalf("create other learner: %v", err)
	}
	if _, err := s.Create(&domain.LearnArtifact{ID: "a-4", LearnerID: "l-1", Slug: "other-work"}); err != nil {
		t.Fatalf("create other slug: %v", err)
	}
	if _, err := s.Update(&domain.LearnArtifact{ID: "a-4", LearnerID: "l-1", Slug: "demo-work"}); !errors.Is(err, ErrArtifactSlugExists) {
		t.Fatalf("update conflict err = %v", err)
	}
	if _, err := s.Update(&domain.LearnArtifact{ID: "a-4", LearnerID: "l-2", Slug: "demo-work"}); !errors.Is(err, ErrArtifactSlugExists) {
		t.Fatalf("update learner change conflict err = %v", err)
	}
	if _, err := s.Update(&domain.LearnArtifact{ID: "a-1", LearnerID: "l-1", Slug: "demo-work"}); err != nil {
		t.Fatalf("update own slug: %v", err)
	}
}
