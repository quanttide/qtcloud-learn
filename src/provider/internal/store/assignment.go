package store

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// ErrAssignmentNotFound 作业不存在（handler 回 404）。
var ErrAssignmentNotFound = errors.New("assignment not found")

// AssignmentStore 是 Assignment 的快照集合仓储。
type AssignmentStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Assignment]
}

func NewAssignmentStore(storages ...repo.Storage) *AssignmentStore {
	return &AssignmentStore{col: repo.NewCollection[domain.Assignment](repoStorage(storages), "assignment")}
}

func (s *AssignmentStore) List() []*domain.Assignment {
	rows := listAll(s.col)
	out := make([]*domain.Assignment, 0, len(rows))
	for _, row := range rows {
		clone := *row
		clone.Type = domain.NormalizeAssignmentType(clone.Type)
		out = append(out, &clone)
	}
	return out
}

func (s *AssignmentStore) Get(id string) (*domain.Assignment, bool) {
	row, ok := getOne(s.col, id)
	if !ok {
		return nil, false
	}
	clone := *row
	clone.Type = domain.NormalizeAssignmentType(clone.Type)
	return &clone, true
}

// Create 新建作业；id 为空自动生成，时间戳自动补。
func (s *AssignmentStore) Create(a *domain.Assignment) (*domain.Assignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *a
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.ID == "" {
		id, err := nextID(s.col, "asn")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrClassExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	if clone.Status == "" {
		clone.Status = domain.AssignmentPublished
	}
	clone.Type = domain.NormalizeAssignmentType(clone.Type)
	if clone.CreatedAt == "" {
		clone.CreatedAt = now
	}
	clone.UpdatedAt = now
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// Update 整份替换作业（handler 先 Get 再改）。
func (s *AssignmentStore) Update(a *domain.Assignment) (*domain.Assignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(a.ID); err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}
	clone := *a
	clone.Type = domain.NormalizeAssignmentType(clone.Type)
	clone.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// ListByClass 返回某班作业，按创建时间/ id 稳定排序。
func (s *AssignmentStore) ListByClass(classID string) []*domain.Assignment {
	rows := make([]*domain.Assignment, 0)
	for _, a := range listAll(s.col) {
		if a.ClassID == classID {
			clone := *a
			clone.Type = domain.NormalizeAssignmentType(clone.Type)
			rows = append(rows, &clone)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CreatedAt != rows[j].CreatedAt {
			return rows[i].CreatedAt < rows[j].CreatedAt
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}

// SubmissionStore 是 Submission 的快照集合仓储。
type SubmissionStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Submission]
}

func NewSubmissionStore(storages ...repo.Storage) *SubmissionStore {
	return &SubmissionStore{col: repo.NewCollection[domain.Submission](repoStorage(storages), "submission")}
}

func (s *SubmissionStore) List() []*domain.Submission { return listAll(s.col) }

func (s *SubmissionStore) Get(id string) (*domain.Submission, bool) {
	return getOne(s.col, id)
}

// Create 记录一条提交；id 为空自动生成，提交时间缺省取当前。
func (s *SubmissionStore) Create(sub *domain.Submission) (*domain.Submission, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *sub
	if clone.ID == "" {
		id, err := nextID(s.col, "sub")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	}
	if clone.SubmittedAt == "" {
		clone.SubmittedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// Update 整份更新提交（评审状态/备注）。
func (s *SubmissionStore) Update(sub *domain.Submission) (*domain.Submission, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(sub.ID); err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}
	clone := *sub
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// ListByAssignment 返回某次作业的全部提交（含同一学员多次），按时间排序。
func (s *SubmissionStore) ListByAssignment(assignmentID string) []*domain.Submission {
	rows := make([]*domain.Submission, 0)
	for _, sub := range listAll(s.col) {
		if sub.AssignmentID == assignmentID {
			rows = append(rows, sub)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].SubmittedAt != rows[j].SubmittedAt {
			return rows[i].SubmittedAt < rows[j].SubmittedAt
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}

// ListByLearner 返回某学员的提交（学员本人只读视图用），可按班级过滤。
func (s *SubmissionStore) ListByLearner(learnerID, classID string) []domain.Submission {
	rows := make([]domain.Submission, 0)
	for _, sub := range listAll(s.col) {
		if sub.LearnerID != learnerID {
			continue
		}
		if classID != "" && sub.ClassID != classID {
			continue
		}
		rows = append(rows, *sub)
	}
	return domain.SortedSubmissions(rows)
}

// LatestByAssignmentLearner 取某学员在某次作业的最新一条提交。
func (s *SubmissionStore) LatestByAssignmentLearner(assignmentID, learnerID string) (*domain.Submission, bool) {
	var latest *domain.Submission
	for _, sub := range s.ListByAssignment(assignmentID) {
		if sub.LearnerID != learnerID {
			continue
		}
		if latest == nil || strings.Compare(sub.SubmittedAt, latest.SubmittedAt) > 0 {
			latest = sub
		}
	}
	return latest, latest != nil
}
