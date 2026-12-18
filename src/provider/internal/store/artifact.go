package store

import (
	"errors"
	"sort"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// ErrArtifactExists 作品 id 已存在（handler 回 409）。
var ErrArtifactExists = errors.New("artifact already exists")

// LearnArtifactStore 保存学生作品（公开读、管理员写）。
type LearnArtifactStore struct {
	*BaseStore[domain.LearnArtifact]
}

func NewLearnArtifactStore() *LearnArtifactStore {
	return &LearnArtifactStore{BaseStore: NewBaseStore[domain.LearnArtifact]("artifact")}
}

// Create 新建作品。id 由调用方提供（导入与管理员写入），重复返回 ErrArtifactExists。
func (s *LearnArtifactStore) Create(a *domain.LearnArtifact) (*domain.LearnArtifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[a.ID]; ok {
		return nil, ErrArtifactExists
	}
	clone := *a
	s.data[clone.ID] = &clone
	s.persist()
	return &clone, nil
}

func (s *LearnArtifactStore) Update(a *domain.LearnArtifact) (*domain.LearnArtifact, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[a.ID]
	if !ok {
		return nil, false
	}
	*existing = *a
	s.persist()
	return existing, true
}

// ListFiltered 按学员 / 班级筛选作品，按 id 排序保证输出稳定。
func (s *LearnArtifactStore) ListFiltered(learnerID, classID, className string) []*domain.LearnArtifact {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]*domain.LearnArtifact, 0, len(s.data))
	for _, a := range s.data {
		if learnerID != "" && a.LearnerID != learnerID {
			continue
		}
		if classID != "" && a.ClassID != classID {
			continue
		}
		if className != "" && a.ClassName != className {
			continue
		}
		rows = append(rows, a)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}
