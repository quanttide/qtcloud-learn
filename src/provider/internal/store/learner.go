package store

import (
	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// LearnerStore 是 Learner 的内存存储（写后落盘）。
type LearnerStore struct {
	*BaseStore[domain.Learner]
}

func NewLearnerStore() *LearnerStore {
	return &LearnerStore{BaseStore: NewBaseStore[domain.Learner]("lea")}
}

func (s *LearnerStore) Create(l *domain.Learner) *domain.Learner {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *l
	clone.ID = s.nextID()
	s.data[clone.ID] = &clone
	s.persist()
	return &clone
}

func (s *LearnerStore) Update(l *domain.Learner) (*domain.Learner, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[l.ID]
	if !ok {
		return nil, false
	}
	existing.UserID = l.UserID
	existing.ScheduleID = l.ScheduleID
	s.persist()
	return existing, true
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
