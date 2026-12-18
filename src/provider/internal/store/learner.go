package store

import (
	"errors"
	"sort"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// ErrLearnerExists 学习者 id 已存在（handler 回 409）。
var ErrLearnerExists = errors.New("learner already exists")

// LearnerStore 是 Learner 的内存存储（写后落盘）。
type LearnerStore struct {
	*BaseStore[domain.Learner]
}

func NewLearnerStore() *LearnerStore {
	return &LearnerStore{BaseStore: NewBaseStore[domain.Learner]("lea")}
}

// Create 新建学习者。id 为空时自动生成；调用方提供 id 时保留（迁移与导入用），重复返回 ErrLearnerExists。
func (s *LearnerStore) Create(l *domain.Learner) (*domain.Learner, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *l
	if clone.ID == "" {
		clone.ID = s.nextID()
	} else if _, ok := s.data[clone.ID]; ok {
		return nil, ErrLearnerExists
	}
	s.data[clone.ID] = &clone
	s.persist()
	return &clone, nil
}

func (s *LearnerStore) Update(l *domain.Learner) (*domain.Learner, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[l.ID]
	if !ok {
		return nil, false
	}
	existing.UserID = l.UserID
	existing.Name = l.Name
	existing.Badge = l.Badge
	existing.Note = l.Note
	s.persist()
	return existing, true
}

// ListSorted 按 id 排序返回全部学习者，保证接口输出稳定。
func (s *LearnerStore) ListSorted() []*domain.Learner {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]*domain.Learner, 0, len(s.data))
	for _, l := range s.data {
		rows = append(rows, l)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}

// FindByUserID 按 qtcloud-auth sub 查找学习者。
func (s *LearnerStore) FindByUserID(userID string) (*domain.Learner, bool) {
	if userID == "" {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.data {
		if l.UserID == userID {
			return l, true
		}
	}
	return nil, false
}

// EnsureByUserID 按 qtcloud-auth sub 解析学习者，没有则建立。
func (s *LearnerStore) EnsureByUserID(userID string) *domain.Learner {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.data {
		if userID != "" && l.UserID == userID {
			return l
		}
	}
	clone := domain.Learner{ID: s.nextID(), UserID: userID}
	s.data[clone.ID] = &clone
	s.persist()
	return &clone
}
