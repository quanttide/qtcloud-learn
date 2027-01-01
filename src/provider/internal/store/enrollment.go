package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

const enrollmentPrefix = "enr/"

// EnrollmentStore 保存班级学员归属。一条记录一个持久化对象
// （enr/{class_id}/{learner_id}.json），避免整份快照并发覆盖。
type EnrollmentStore struct {
	mu        sync.RWMutex
	data      map[string]*domain.Enrollment
	persister Persister
}

func NewEnrollmentStore() *EnrollmentStore {
	return &EnrollmentStore{data: make(map[string]*domain.Enrollment)}
}

func (s *EnrollmentStore) SetPersister(p Persister) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.persister = p
}

func enrollmentKey(classID, learnerID string) string {
	return classID + "\x00" + learnerID
}

// EnrollmentID 返回报名的对外标识：{class_id}:{learner_id}。
// 两个 id 都是不含冒号的 slug / 自动编号，路径里可直接使用。
func EnrollmentID(classID, learnerID string) string {
	return classID + ":" + learnerID
}

// FindByID 按对外标识（{class_id}:{learner_id}）取报名，供课时进度等按报名寻址的接口用。
func (s *EnrollmentStore) FindByID(id string) (domain.Enrollment, bool) {
	classID, learnerID, ok := strings.Cut(strings.TrimSpace(id), ":")
	if !ok || classID == "" || learnerID == "" {
		return domain.Enrollment{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	row, ok := s.data[enrollmentKey(classID, learnerID)]
	if !ok {
		return domain.Enrollment{}, false
	}
	return *row, true
}

func enrollmentObjectKey(classID, learnerID string) string {
	return enrollmentPrefix + url.PathEscape(classID) + "/" + url.PathEscape(learnerID) + ".json"
}

// Load 从持久化后端恢复全部报名记录（按前缀列举后逐条读取）。
func (s *EnrollmentStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persister == nil {
		return nil
	}
	lister, ok := s.persister.(PrefixLister)
	if !ok {
		return errors.New("store: persister does not support prefix listing")
	}
	keys, err := lister.List(enrollmentPrefix)
	if err != nil {
		return err
	}
	for _, key := range keys {
		raw, err := s.persister.Load(key)
		if err != nil {
			return err
		}
		if len(raw) == 0 {
			continue
		}
		var row domain.Enrollment
		if err := json.Unmarshal(raw, &row); err != nil {
			return fmt.Errorf("restore %s: %w", key, err)
		}
		if row.ClassID == "" || row.LearnerID == "" {
			continue
		}
		row.Source = domain.NormalizeEnrollmentSource(row.Source)
		row.Status = domain.NormalizeEnrollmentStatus(row.Status)
		clone := row
		s.data[enrollmentKey(row.ClassID, row.LearnerID)] = &clone
	}
	return nil
}

// Enroll 记一条报名。同一班级同一学员重复提交返回既有记录，created=false。
func (s *EnrollmentStore) Enroll(e domain.Enrollment) (domain.Enrollment, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := enrollmentKey(e.ClassID, e.LearnerID)
	if existing, ok := s.data[key]; ok {
		return *existing, false, nil
	}
	e.Source = domain.NormalizeEnrollmentSource(e.Source)
	e.Status = domain.NormalizeEnrollmentStatus(e.Status)
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if s.persister != nil {
		raw, err := json.Marshal(e)
		if err != nil {
			return domain.Enrollment{}, false, err
		}
		if err := s.persister.Store(enrollmentObjectKey(e.ClassID, e.LearnerID), raw); err != nil {
			return domain.Enrollment{}, false, err
		}
	}
	row := e
	s.data[key] = &row
	return row, true, nil
}

// List 按班级筛选报名（classID 为空返回全部），按报名时间排序。
func (s *EnrollmentStore) List(classID string) []domain.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]domain.Enrollment, 0, len(s.data))
	for _, e := range s.data {
		if classID == "" || e.ClassID == classID {
			rows = append(rows, *e)
		}
	}
	sortEnrollments(rows)
	return rows
}

// ListFiltered 按班级与状态筛选报名（status 空则不过滤）。
func (s *EnrollmentStore) ListFiltered(classID, status string) []domain.Enrollment {
	rows := s.List(classID)
	status = strings.TrimSpace(status)
	if status == "" {
		return rows
	}
	out := make([]domain.Enrollment, 0, len(rows))
	for _, row := range rows {
		if row.Status == status {
			out = append(out, row)
		}
	}
	return out
}

// ByLearner 返回某位学习者的全部报名，按报名时间排序。
func (s *EnrollmentStore) ByLearner(learnerID string) []domain.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]domain.Enrollment, 0, len(s.data))
	for _, e := range s.data {
		if e.LearnerID == learnerID {
			rows = append(rows, *e)
		}
	}
	sortEnrollments(rows)
	return rows
}

// Counts 返回各班报名数（班级 id → 条数）。
func (s *EnrollmentStore) Counts() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := make(map[string]int)
	for _, e := range s.data {
		counts[e.ClassID]++
	}
	return counts
}

func sortEnrollments(rows []domain.Enrollment) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CreatedAt != rows[j].CreatedAt {
			return rows[i].CreatedAt < rows[j].CreatedAt
		}
		if rows[i].ClassID != rows[j].ClassID {
			return rows[i].ClassID < rows[j].ClassID
		}
		return rows[i].LearnerID < rows[j].LearnerID
	})
}
