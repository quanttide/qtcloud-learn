package store

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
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
	Course *string `json:"course"`
	Name   *string `json:"name"`
	Status *string `json:"status"`
	Start  *string `json:"start"`
	Quota  *string `json:"quota"`
	Window *string `json:"window"`
	Apply  *string `json:"apply"`
}

// ClassStore 是 Class 的内存存储（写后落盘）。
type ClassStore struct {
	*BaseStore[domain.Class]
}

func NewClassStore() *ClassStore {
	return &ClassStore{BaseStore: NewBaseStore[domain.Class]("class")}
}

// Create 新建班级。班级 id 由调用方提供（与迁移来源保持一致），重复返回 ErrClassExists。
func (s *ClassStore) Create(c *domain.Class) (*domain.Class, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[c.ID]; ok {
		return nil, ErrClassExists
	}
	clone := *c
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.CreatedAt == "" {
		clone.CreatedAt = now
	}
	clone.UpdatedAt = now
	s.data[clone.ID] = &clone
	s.persist()
	return &clone, nil
}

// UpdateClass 局部更新一个班级，状态三态只进不退、逐级迁移由本方法守卫。
func (s *ClassStore) UpdateClass(id string, patch ClassPatch) (*domain.Class, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return nil, ErrClassNotFound
	}
	if patch.Course != nil && strings.TrimSpace(*patch.Course) == "" {
		return nil, ErrInvalidClassPatch
	}
	if patch.Name != nil && strings.TrimSpace(*patch.Name) == "" {
		return nil, ErrInvalidClassPatch
	}

	updated := *existing
	if patch.Course != nil {
		updated.Course = *patch.Course
	}
	if patch.Name != nil {
		updated.Name = *patch.Name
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
	*existing = updated
	s.persist()
	return existing, nil
}

// ListSorted 按 id 排序返回全部班级，保证接口输出稳定。
func (s *ClassStore) ListSorted() []*domain.Class {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]*domain.Class, 0, len(s.data))
	for _, c := range s.data {
		rows = append(rows, c)
	}
	// 小规模数据直接插入排序，避免引入额外依赖。
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].ID < rows[j-1].ID; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	return rows
}
