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
	ErrExamNotFound         = errors.New("exam not found")
	ErrExamExists           = errors.New("exam already exists")
	ErrExamGradeMissing     = errors.New("exam grade not found")
	ErrEntitlementNotFound  = errors.New("entitlement not found")
	ErrEntitlementNotActive = errors.New("entitlement not active")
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

// EntitlementStore 是资格事件账本仓储（集合 entitlement_events）；
// 对外当前有效资格由事件派生：最新 grant 且未被后续 supersede / expire / revoke。
type EntitlementStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.EntitlementEvent]
}

func NewEntitlementStore(storages ...repo.Storage) *EntitlementStore {
	return &EntitlementStore{col: repo.NewCollection[domain.EntitlementEvent](repoStorage(storages), "entitlement_events")}
}

func entitlementKey(learnerID, courseID string) string {
	return learnerID + ":" + courseID
}

func eventOrderLess(a, b *domain.EntitlementEvent) bool {
	if a.At != b.At {
		return a.At < b.At
	}
	na, oka := numericSuffix(a.ID)
	nb, okb := numericSuffix(b.ID)
	if oka && okb && na != nb {
		return na < nb
	}
	return a.ID < b.ID
}

func (s *EntitlementStore) sortedEventsLocked() []*domain.EntitlementEvent {
	rows := listAll(s.col)
	out := make([]*domain.EntitlementEvent, 0, len(rows))
	for _, row := range rows {
		clone := *row
		out = append(out, &clone)
	}
	sort.Slice(out, func(i, j int) bool { return eventOrderLess(out[i], out[j]) })
	return out
}

type activeEntitlement struct {
	Entitlement  domain.Entitlement
	GrantEventID string
}

func deriveCurrentEntitlements(events []*domain.EntitlementEvent) map[string]activeEntitlement {
	active := map[string]activeEntitlement{}
	for _, ev := range events {
		key := entitlementKey(ev.LearnerID, ev.CourseID)
		switch ev.Kind {
		case domain.EntitlementEventGrant:
			active[key] = activeEntitlement{
				Entitlement: domain.Entitlement{
					LearnerID:     ev.LearnerID,
					CourseID:      ev.CourseID,
					ExamID:        ev.ExamID,
					CourseVersion: ev.CourseVersion,
					Conclusion:    ev.Conclusion,
					GrantedAt:     ev.At,
				},
				GrantEventID: ev.ID,
			}
		case domain.EntitlementEventSupersede, domain.EntitlementEventExpire, domain.EntitlementEventRevoke:
			delete(active, key)
		}
	}
	return active
}

func currentEntitlementList(active map[string]activeEntitlement) []*domain.Entitlement {
	out := make([]*domain.Entitlement, 0, len(active))
	for _, rec := range active {
		clone := rec.Entitlement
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

func (s *EntitlementStore) appendEventLocked(ev *domain.EntitlementEvent) (*domain.EntitlementEvent, error) {
	clone := *ev
	if clone.ID == "" {
		id, err := nextID(s.col, "evt")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	}
	if clone.At == "" {
		clone.At = time.Now().UTC().Format(time.RFC3339)
	}
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func (s *EntitlementStore) List() []*domain.Entitlement {
	s.mu.Lock()
	defer s.mu.Unlock()
	return currentEntitlementList(deriveCurrentEntitlements(s.sortedEventsLocked()))
}

func (s *EntitlementStore) GetByLearnerCourse(learnerID, courseID string) (*domain.Entitlement, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := deriveCurrentEntitlements(s.sortedEventsLocked())[entitlementKey(learnerID, courseID)]
	if !ok {
		return nil, false
	}
	clone := rec.Entitlement
	return &clone, true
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

// ListEventsByLearner 返回某 learner 的资格事件（按时间升序、同秒按事件序号升序）。
func (s *EntitlementStore) ListEventsByLearner(learnerID, courseID string) []*domain.EntitlementEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	courseID = strings.TrimSpace(courseID)
	rows := make([]*domain.EntitlementEvent, 0)
	for _, ev := range s.sortedEventsLocked() {
		if ev.LearnerID != learnerID {
			continue
		}
		if courseID != "" && ev.CourseID != courseID {
			continue
		}
		rows = append(rows, ev)
	}
	return rows
}

// Grant 写签发事件：同 learner 同课程已有有效资格时先追加 supersede（旧一条）再追加 grant（新一条）。
func (s *EntitlementStore) Grant(learnerID, courseID, examID, courseVersion, conclusion, by, reason string) (*domain.Entitlement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	active := deriveCurrentEntitlements(s.sortedEventsLocked())
	key := entitlementKey(learnerID, courseID)
	if prev, ok := active[key]; ok {
		if _, err := s.appendEventLocked(&domain.EntitlementEvent{
			LearnerID: learnerID, CourseID: courseID, ExamID: prev.Entitlement.ExamID,
			CourseVersion: prev.Entitlement.CourseVersion, Kind: domain.EntitlementEventSupersede,
			Conclusion: prev.Entitlement.Conclusion, At: now, By: by, Reason: "被新考取代",
		}); err != nil {
			return nil, err
		}
	}
	if _, err := s.appendEventLocked(&domain.EntitlementEvent{
		LearnerID: learnerID, CourseID: courseID, ExamID: examID, CourseVersion: courseVersion,
		Kind: domain.EntitlementEventGrant, Conclusion: conclusion, At: now, By: by, Reason: reason,
	}); err != nil {
		return nil, err
	}
	return &domain.Entitlement{
		LearnerID: learnerID, CourseID: courseID, ExamID: examID, CourseVersion: courseVersion,
		Conclusion: conclusion, GrantedAt: now,
	}, nil
}

// ExpireCourseVersion 课程版本变更时给旧版本的有效资格写 expire 事件。
func (s *EntitlementStore) ExpireCourseVersion(courseID, courseVersion, by, reason string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if reason == "" {
		reason = "课程版本变更"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	active := deriveCurrentEntitlements(s.sortedEventsLocked())
	keys := make([]string, 0, len(active))
	for key := range active {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	changed := 0
	for _, key := range keys {
		rec := active[key]
		if rec.Entitlement.CourseID != courseID || rec.Entitlement.CourseVersion == courseVersion {
			continue
		}
		if _, err := s.appendEventLocked(&domain.EntitlementEvent{
			LearnerID: rec.Entitlement.LearnerID, CourseID: rec.Entitlement.CourseID,
			ExamID: rec.Entitlement.ExamID, CourseVersion: rec.Entitlement.CourseVersion,
			Kind: domain.EntitlementEventExpire, Conclusion: rec.Entitlement.Conclusion,
			At: now, By: by, Reason: reason,
		}); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

// Revoke 撤回当前有效资格（按当前 grant 事件 id），写 revoke 事件；要求 reason 非空。
func (s *EntitlementStore) Revoke(eventID, by, reason string) (*domain.EntitlementEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	events := s.sortedEventsLocked()
	var target *domain.EntitlementEvent
	for _, ev := range events {
		if ev.ID == eventID {
			target = ev
			break
		}
	}
	if target == nil {
		return nil, ErrEntitlementNotFound
	}
	active := deriveCurrentEntitlements(events)
	rec, ok := active[entitlementKey(target.LearnerID, target.CourseID)]
	if !ok || rec.GrantEventID != target.ID {
		return nil, ErrEntitlementNotActive
	}
	return s.appendEventLocked(&domain.EntitlementEvent{
		LearnerID: target.LearnerID, CourseID: target.CourseID, ExamID: target.ExamID,
		CourseVersion: target.CourseVersion, Kind: domain.EntitlementEventRevoke,
		Conclusion: target.Conclusion, By: by, Reason: reason,
	})
}
