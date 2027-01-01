package store

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

var (
	ErrGraduationNotFound = errors.New("graduation not found")
	ErrGraduationExists   = errors.New("graduation already exists")
	ErrGraduationInvalid  = errors.New("invalid graduation")
)

// GraduationStore 是班级结业记录的快照集合仓储（集合 graduations），与资格分开存。
type GraduationStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Graduation]
}

func NewGraduationStore(storages ...repo.Storage) *GraduationStore {
	return &GraduationStore{col: repo.NewCollection[domain.Graduation](repoStorage(storages), "graduations")}
}

func (s *GraduationStore) Create(g *domain.Graduation) (*domain.Graduation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *g
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.ID == "" {
		id, err := nextID(s.col, "grad")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrGraduationExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	if clone.RecordedAt == "" {
		clone.RecordedAt = now
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *GraduationStore) ListByClass(classID string) []*domain.Graduation {
	rows := make([]*domain.Graduation, 0)
	for _, row := range listAll(s.col) {
		if row.ClassID == classID {
			clone := *row
			rows = append(rows, &clone)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].RecordedAt != rows[j].RecordedAt {
			return rows[i].RecordedAt < rows[j].RecordedAt
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}
