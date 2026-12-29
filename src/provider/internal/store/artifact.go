package store

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// ErrArtifactExists 作品 id 已存在（handler 回 409）。
var ErrArtifactExists = errors.New("artifact already exists")

// ErrArtifactSlugExists 同一学习者下作品 slug 已存在（handler 回 409）。
var ErrArtifactSlugExists = errors.New("artifact slug already exists")

// LearnArtifactStore 保存学生作品（公开读、管理员写）。
type LearnArtifactStore struct {
	mu   sync.Mutex
	col  *repo.Collection[domain.LearnArtifact]
	snap *SnapshotStorage
}

func NewLearnArtifactStore(storages ...repo.Storage) *LearnArtifactStore {
	st := repoStorage(storages)
	s := &LearnArtifactStore{col: repo.NewCollection[domain.LearnArtifact](st, "artifact")}
	if snap, ok := st.(*SnapshotStorage); ok {
		s.snap = snap
	}
	return s
}

func (s *LearnArtifactStore) List() []*domain.LearnArtifact { return listAll(s.col) }

func (s *LearnArtifactStore) Get(id string) (*domain.LearnArtifact, bool) {
	return getOne(s.col, id)
}

func (s *LearnArtifactStore) Delete(id string) bool { return deleteOne(s.col, id) }

// Create 新建作品。id 由调用方提供（导入与管理员写入），重复返回 ErrArtifactExists。
func (s *LearnArtifactStore) Create(a *domain.LearnArtifact) (*domain.LearnArtifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(a.ID); err == nil {
		return nil, ErrArtifactExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	clone := *a
	clone.Slug = strings.TrimSpace(clone.Slug)
	if clone.Slug != "" {
		for _, row := range listAll(s.col) {
			if row.LearnerID == clone.LearnerID && strings.TrimSpace(row.Slug) == clone.Slug {
				return nil, ErrArtifactSlugExists
			}
		}
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *LearnArtifactStore) Update(a *domain.LearnArtifact) (*domain.LearnArtifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(a.ID); err != nil {
		return nil, err
	}
	clone := *a
	clone.Slug = strings.TrimSpace(clone.Slug)
	if clone.Slug != "" {
		for _, row := range listAll(s.col) {
			if row.ID != clone.ID && row.LearnerID == clone.LearnerID && strings.TrimSpace(row.Slug) == clone.Slug {
				return nil, ErrArtifactSlugExists
			}
		}
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// UpdateMany 批量更新已存在作品；同一集合只持久化一次快照。
func (s *LearnArtifactStore) UpdateMany(updates []*domain.LearnArtifact) error {
	if len(updates) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	records := make(map[string][]byte, len(updates))
	for _, a := range updates {
		if _, err := s.col.Get(a.ID); err != nil {
			return err
		}
		clone := *a
		clone.Slug = strings.TrimSpace(clone.Slug)
		raw, err := json.Marshal(&clone)
		if err != nil {
			return err
		}
		records[a.ID] = raw
	}
	if s.snap != nil {
		return s.snap.PutMany("artifact", records)
	}
	for _, a := range updates {
		if err := s.col.Put(a.ID, a); err != nil {
			return err
		}
	}
	return nil
}

// FindBySlug 在指定学员的作品中按公开 URL slug 查找；slug 为空时不匹配。
func (s *LearnArtifactStore) FindBySlug(learnerID, slug string) (*domain.LearnArtifact, bool) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, false
	}
	for _, a := range s.ListFiltered(learnerID, "", "", "") {
		if strings.TrimSpace(a.Slug) == slug {
			return a, true
		}
	}
	return nil, false
}

// ListFiltered 按学员 / 班级 / 作业筛选作品，按 id 排序保证输出稳定。
func (s *LearnArtifactStore) ListFiltered(learnerID, classID, className, assignmentID string) []*domain.LearnArtifact {
	rows := make([]*domain.LearnArtifact, 0)
	for _, a := range listAll(s.col) {
		if learnerID != "" && a.LearnerID != learnerID {
			continue
		}
		if classID != "" && a.ClassID != classID {
			continue
		}
		if className != "" && a.ClassName != className {
			continue
		}
		if assignmentID != "" && a.AssignmentID != assignmentID {
			continue
		}
		rows = append(rows, a)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}
