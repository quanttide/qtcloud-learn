package store

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

var (
	// ErrClassNotFound 班级不存在（handler 回 404）。
	ErrClassNotFound = errors.New("class not found")
	// ErrClassExists 班级 id 已存在（handler 回 409）。
	ErrClassExists = errors.New("class already exists")
	// ErrInvalidClassStatus 状态不在 recruiting / running / closed 三值内（handler 回 400）。
	ErrInvalidClassStatus = errors.New("invalid class status")
	// ErrInvalidClassPatch 必填字段传空等非法载荷（handler 回 400）。
	ErrInvalidClassPatch = errors.New("invalid class patch")
	// ErrInvalidClassPhase 班级阶段不在 teaching / closed / archived 内（handler 回 400）。
	ErrInvalidClassPhase = errors.New("invalid class phase")
)

// ClassTransitionError 状态迁移非法（回退或跳级）；From 是当前状态。
type ClassTransitionError struct {
	From domain.ClassStatus
	To   domain.ClassStatus
}

func (e *ClassTransitionError) Error() string {
	return fmt.Sprintf("invalid status transition: %s -> %s", e.From, e.To)
}

// ClassPatch 是班级局部更新载荷：nil 表示不改该字段；
// 可选字段（start / quota / window / apply）传空串表示清空。
type ClassPatch struct {
	Name   *string `json:"name"`
	Status *string `json:"status"`
	Term   *string `json:"term"`
	Phase  *string `json:"phase"`
	Start  *string `json:"start"`
	Quota  *string `json:"quota"`
	Window *string `json:"window"`
	Apply  *string `json:"apply"`
}

// ClassStore 是 Class 的仓储（core repo.Collection + 可选快照持久化）。
type ClassStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Class]
}

func NewClassStore(storages ...repo.Storage) *ClassStore {
	return &ClassStore{col: repo.NewCollection[domain.Class](repoStorage(storages), "class")}
}

func (s *ClassStore) List() []*domain.Class { return listAll(s.col) }

func (s *ClassStore) Get(id string) (*domain.Class, bool) { return getOne(s.col, id) }

func (s *ClassStore) Delete(id string) bool { return deleteOne(s.col, id) }

// Create 新建班级。班级 id 由调用方提供（与迁移来源保持一致），重复返回 ErrClassExists。
func (s *ClassStore) Create(c *domain.Class) (*domain.Class, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ID != "" {
		if _, err := s.col.Get(c.ID); err == nil {
			return nil, ErrClassExists
		} else if !errors.Is(err, corestorage.ErrNotFound) {
			return nil, err
		}
	}
	clone := *c
	if clone.Phase == "" {
		clone.Phase = domain.ClassPhaseTeaching
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.CreatedAt == "" {
		clone.CreatedAt = now
	}
	clone.UpdatedAt = now
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// UpdateClass 局部更新一个班级，状态三态只进不退、逐级迁移由本方法守卫。
func (s *ClassStore) UpdateClass(id string, patch ClassPatch) (*domain.Class, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.col.Get(id)
	if err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}
	if patch.Name != nil && strings.TrimSpace(*patch.Name) == "" {
		return nil, ErrInvalidClassPatch
	}
	updated := *existing
	if patch.Name != nil {
		updated.Name = *patch.Name
	}
	if patch.Term != nil {
		updated.Term = strings.TrimSpace(*patch.Term)
	}
	if patch.Phase != nil {
		nextPhase := strings.TrimSpace(*patch.Phase)
		if !domain.IsValidClassPhase(nextPhase) {
			return nil, ErrInvalidClassPhase
		}
		updated.Phase = nextPhase
	}
	if patch.Status != nil {
		next := domain.ClassStatus(*patch.Status)
		nextRank, ok := domain.ClassStatusRank(next)
		if !ok {
			return nil, ErrInvalidClassStatus
		}
		if currentRank, ok := domain.ClassStatusRank(existing.Status); ok {
			if nextRank < currentRank || nextRank > currentRank+1 {
				return nil, &ClassTransitionError{From: existing.Status, To: next}
			}
		}
		updated.Status = next
	}
	setOptional := func(dst *string, value *string) {
		if value != nil {
			*dst = *value
		}
	}
	setOptional(&updated.Start, patch.Start)
	setOptional(&updated.Quota, patch.Quota)
	setOptional(&updated.Window, patch.Window)
	setOptional(&updated.Apply, patch.Apply)

	updated.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.col.Put(id, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// ListSorted 按 id 排序返回全部班级，保证接口输出稳定。
func (s *ClassStore) ListSorted() []*domain.Class {
	rows := listAll(s.col)
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}

// ListFiltered 按 term / phase 过滤班级（空值不过滤），按 id 排序。
func (s *ClassStore) ListFiltered(term, phase string) []*domain.Class {
	term = strings.TrimSpace(term)
	phase = strings.TrimSpace(phase)
	rows := s.ListSorted()
	if term == "" && phase == "" {
		return rows
	}
	out := make([]*domain.Class, 0, len(rows))
	for _, row := range rows {
		if term != "" && row.Term != term {
			continue
		}
		if phase != "" && row.Phase != phase {
			continue
		}
		out = append(out, row)
	}
	return out
}
