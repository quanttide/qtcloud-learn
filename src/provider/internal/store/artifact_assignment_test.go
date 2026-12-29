package store

import (
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func TestLearnArtifactStore_FilterByAssignment(t *testing.T) {
	s := NewLearnArtifactStore()
	for _, a := range []*domain.LearnArtifact{
		{ID: "a1", LearnerID: "l1", ClassID: "c1", AssignmentID: "assign-1", Title: "一"},
		{ID: "a2", LearnerID: "l2", ClassID: "c1", AssignmentID: "assign-2", Title: "二"},
		{ID: "a3", LearnerID: "l3", ClassID: "c2", Title: "三"},
	} {
		if _, err := s.Create(a); err != nil {
			t.Fatalf("create %s: %v", a.ID, err)
		}
	}

	byAssign := s.ListFiltered("", "c1", "", "assign-1")
	if len(byAssign) != 1 || byAssign[0].ID != "a1" {
		t.Fatalf("assignment filter = %+v", byAssign)
	}
	unassigned := s.ListFiltered("", "c1", "", "")
	if len(unassigned) != 2 {
		t.Fatalf("class filter = %d, want 2", len(unassigned))
	}
	if rows := s.ListFiltered("", "", "", "assign-2"); len(rows) != 1 || rows[0].ID != "a2" {
		t.Fatalf("assignment filter cross class = %+v", rows)
	}
}
