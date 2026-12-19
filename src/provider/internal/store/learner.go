package store

import (
	"errors"
	"sort"
	"sync"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// ErrLearnerExists 学习者 id 已存在（handler 回 409）。
var ErrLearnerExists = errors.New("learner already exists")

// LearnerStore 是 Learner 的仓储（core repo.Collection + 可选快照持久化）。
type LearnerStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Learner]
}

func NewLearnerStore(storages ...repo.Storage) *LearnerStore {
	return &LearnerStore{col: repo.NewCollection[domain.Learner](repoStorage(storages), "lea")}
}

func (s *LearnerStore) List() []*domain.Learner { return listAll(s.col) }

func (s *LearnerStore) Get(id string) (*domain.Learner, bool) { return getOne(s.col, id) }

func (s *LearnerStore) Delete(id string) bool { return deleteOne(s.col, id) }

// Create 新建学习者。id 为空时自动生成；调用方提供 id 时保留（迁移与导入用），重复返回 ErrLearnerExists。
func (s *LearnerStore) Create(l *domain.Learner) (*domain.Learner, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *l
	if clone.ID == "" {
		id, err := nextID(s.col, "lea")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrLearnerExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *LearnerStore) Update(l *domain.Learner) (*domain.Learner, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.col.Get(l.ID)
	if err != nil {
		return nil, false
	}
	existing.UserID = l.UserID
	existing.Name = l.Name
	existing.Badge = l.Badge
	existing.Note = l.Note
	if err := s.col.Put(l.ID, existing); err != nil {
		return nil, false
	}
	return existing, true
}

// ListSorted 按 id 排序返回全部学习者，保证接口输出稳定。
func (s *LearnerStore) ListSorted() []*domain.Learner {
	rows := listAll(s.col)
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}

// FindByUserID 按 qtcloud-auth sub 查找学习者。
func (s *LearnerStore) FindByUserID(userID string) (*domain.Learner, bool) {
	if userID == "" {
		return nil, false
	}
	for _, l := range listAll(s.col) {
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
	for _, l := range listAll(s.col) {
		if userID != "" && l.UserID == userID {
			return l
		}
	}
	id, err := nextID(s.col, "lea")
	if err != nil {
		return &domain.Learner{UserID: userID}
	}
	clone := domain.Learner{ID: id, UserID: userID}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return &domain.Learner{UserID: userID}
	}
	return &clone
}
