package store

import (
	"sort"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
)

// ExceptionStore 是例外处理留痕的快照集合仓储（追加记录，不覆盖历史）。
type ExceptionStore struct {
	col *repo.Collection[domain.ExceptionRecord]
}

func NewExceptionStore(storages ...repo.Storage) *ExceptionStore {
	return &ExceptionStore{col: repo.NewCollection[domain.ExceptionRecord](repoStorage(storages), "exception")}
}

// ListByAssignment 返回某次作业的全部例外处理记录，按处理时间/id 升序。
func (s *ExceptionStore) ListByAssignment(assignmentID string) []*domain.ExceptionRecord {
	rows := make([]*domain.ExceptionRecord, 0)
	for _, rec := range listAll(s.col) {
		if rec.AssignmentID == assignmentID {
			rows = append(rows, rec)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].HandledAt != rows[j].HandledAt {
			return rows[i].HandledAt < rows[j].HandledAt
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}

// Create 追加一条例外处理记录；id 为空自动生成，处理时间缺省取当前。
func (s *ExceptionStore) Create(rec *domain.ExceptionRecord) (*domain.ExceptionRecord, error) {
	clone := *rec
	if clone.ID == "" {
		id, err := nextID(s.col, "exc")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	}
	if clone.HandledAt == "" {
		clone.HandledAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}
