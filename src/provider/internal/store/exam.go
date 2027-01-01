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

var (
	ErrExamNotFound     = errors.New("exam not found")
	ErrExamExists       = errors.New("exam already exists")
	ErrExamGradeMissing = errors.New("exam grade not found")
)

// ExaminationStore 是 Examination 的快照集合仓储。
type ExaminationStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Examination]
}

func NewExaminationStore(storages ...repo.Storage) *ExaminationStore {
	return &ExaminationStore{col: repo.NewCollection[domain.Examination](repoStorage(storages), "exam")}
}

func (s *ExaminationStore) List() []*domain.Examination {
	rows := listAll(s.col)
	out := make([]*domain.Examination, 0, len(rows))
	for _, row := range rows {
		clone := *row
		out = append(out, &clone)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (s *ExaminationStore) Get(id string) (*domain.Examination, bool) {
	row, ok := getOne(s.col, id)
	if !ok {
		return nil, false
	}
	clone := *row
	return &clone, true
}

func (s *ExaminationStore) ListByClass(classID string) []*domain.Examination {
	rows := make([]*domain.Examination, 0)
	for _, row := range s.List() {
		if row.ClassID == classID {
			rows = append(rows, row)
		}
	}
	return rows
}

func (s *ExaminationStore) Create(e *domain.Examination) (*domain.Examination, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *e
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.ID == "" {
		id, err := nextID(s.col, "exam")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrExamExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	if clone.Status == "" {
		clone.Status = domain.ExamStatusDraft
	}
	if clone.CreatedAt == "" {
		clone.CreatedAt = now
	}
	clone.UpdatedAt = now
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *ExaminationStore) Update(e *domain.Examination) (*domain.Examination, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(e.ID); err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrExamNotFound
		}
		return nil, err
	}
	clone := *e
	clone.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// ExamSubmissionStore 是 ExamSubmission 的快照集合仓储；每轮独立成条，不覆盖。
type ExamSubmissionStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.ExamSubmission]
}

func NewExamSubmissionStore(storages ...repo.Storage) *ExamSubmissionStore {
	return &ExamSubmissionStore{col: repo.NewCollection[domain.ExamSubmission](repoStorage(storages), "exam_submission")}
}

func (s *ExamSubmissionStore) Create(sub *domain.ExamSubmission) (*domain.ExamSubmission, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *sub
	if clone.ID == "" {
		id, err := nextID(s.col, "es")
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

func (s *ExamSubmissionStore) ListByExam(examID string) []*domain.ExamSubmission {
	rows := make([]*domain.ExamSubmission, 0)
	for _, row := range listAll(s.col) {
		if row.ExamID == examID {
			rows = append(rows, row)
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

func (s *ExamSubmissionStore) CountByExamLearnerStep(examID, learnerID, step string) int {
	count := 0
	for _, row := range s.ListByExam(examID) {
		if row.LearnerID == learnerID && row.Step == step {
			count++
		}
	}
	return count
}

func (s *ExamSubmissionStore) RoundExists(examID, learnerID, step string, round int) bool {
	for _, row := range s.ListByExam(examID) {
		if row.LearnerID == learnerID && row.Step == step && row.Round == round {
			return true
		}
	}
	return false
}

// ExamGradeStore 是 ExamGrade 的快照集合仓储；改判时历史追加到同一条。
type ExamGradeStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.ExamGrade]
}

func NewExamGradeStore(storages ...repo.Storage) *ExamGradeStore {
	return &ExamGradeStore{col: repo.NewCollection[domain.ExamGrade](repoStorage(storages), "exam_grade")}
}

func (s *ExamGradeStore) Create(g *domain.ExamGrade) (*domain.ExamGrade, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *g
	if clone.ID == "" {
		id, err := nextID(s.col, "eg")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	}
	if clone.History == nil {
		clone.History = []domain.ExamGradeHistory{}
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *ExamGradeStore) Update(g *domain.ExamGrade) (*domain.ExamGrade, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.col.Get(g.ID); err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrExamGradeMissing
		}
		return nil, err
	}
	clone := *g
	if clone.History == nil {
		clone.History = []domain.ExamGradeHistory{}
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *ExamGradeStore) ListByExam(examID string) []*domain.ExamGrade {
	rows := make([]*domain.ExamGrade, 0)
	for _, row := range listAll(s.col) {
		if row.ExamID == examID {
			clone := *row
			if clone.History == nil {
				clone.History = []domain.ExamGradeHistory{}
			}
			rows = append(rows, &clone)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].GradedAt != rows[j].GradedAt {
			return rows[i].GradedAt < rows[j].GradedAt
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}

func (s *ExamGradeStore) FindByExamLearner(examID, learnerID string) (*domain.ExamGrade, bool) {
	for _, row := range listAll(s.col) {
		if row.ExamID == examID && row.LearnerID == learnerID {
			clone := *row
			if clone.History == nil {
				clone.History = []domain.ExamGradeHistory{}
			}
			return &clone, true
		}
	}
	return nil, false
}

// EntitlementStore 是 Entitlement 的快照集合仓储；同一 learner 同一课程只有一条有效记录。
type EntitlementStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.Entitlement]
}

func NewEntitlementStore(storages ...repo.Storage) *EntitlementStore {
	return &EntitlementStore{col: repo.NewCollection[domain.Entitlement](repoStorage(storages), "entitlement")}
}

func entitlementKey(learnerID, courseID string) string {
	return learnerID + ":" + courseID
}

func (s *EntitlementStore) List() []*domain.Entitlement {
	rows := listAll(s.col)
	out := make([]*domain.Entitlement, 0, len(rows))
	for _, row := range rows {
		clone := *row
		out = append(out, &clone)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CourseID != out[j].CourseID {
			return out[i].CourseID < out[j].CourseID
		}
		return out[i].LearnerID < out[j].LearnerID
	})
	return out
}

func (s *EntitlementStore) GetByLearnerCourse(learnerID, courseID string) (*domain.Entitlement, bool) {
	row, err := s.col.Get(entitlementKey(learnerID, courseID))
	if err != nil {
		return nil, false
	}
	clone := *row
	return &clone, true
}

// Put 覆盖同一 learner 同一课程的资格记录。
func (s *EntitlementStore) Put(e *domain.Entitlement) (*domain.Entitlement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *e
	if clone.CourseVersion == "" {
		clone.CourseVersion = ""
	}
	if err := s.col.Put(entitlementKey(clone.LearnerID, clone.CourseID), &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// ExpireOtherVersions 课程版本变更时把该课程旧版本的资格标记过期（写入 expires_at）。
func (s *EntitlementStore) ExpireOtherVersions(courseID, courseVersion, expiresAt string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := 0
	for _, row := range listAll(s.col) {
		if row.CourseID != courseID || row.CourseVersion == courseVersion || row.ExpiresAt != "" {
			continue
		}
		clone := *row
		clone.ExpiresAt = expiresAt
		if err := s.col.Put(entitlementKey(clone.LearnerID, clone.CourseID), &clone); err == nil {
			changed++
		}
	}
	return changed
}

func (s *EntitlementStore) ListByLearner(learnerID string) []*domain.Entitlement {
	rows := make([]*domain.Entitlement, 0)
	for _, row := range s.List() {
		if row.LearnerID == learnerID {
			rows = append(rows, row)
		}
	}
	return rows
}

func (s *EntitlementStore) ListByCourse(courseID string) []*domain.Entitlement {
	courseID = strings.TrimSpace(courseID)
	rows := make([]*domain.Entitlement, 0)
	for _, row := range s.List() {
		if courseID == "" || row.CourseID == courseID {
			rows = append(rows, row)
		}
	}
	return rows
}
