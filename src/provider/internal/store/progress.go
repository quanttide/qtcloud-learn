package store

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// LessonProgress 是一条课时完成记录：某条报名的某个课时已完成。
// 键为报名标识 + 课时 slug（内部以 NUL 分隔，避免分隔符歧义）；
// seq 记同一报名内的写入先后，读取时按它排序。
type LessonProgress struct {
	EnrollmentID string `json:"enrollment_id"`
	LessonSlug   string `json:"lesson_slug"`
	Seq          int    `json:"seq"`
	DoneAt       string `json:"done_at"`
}

// ProgressStore 保存报名级别的课时完成度（core repo.Collection + 可选快照持久化）。
// 一条（报名，课时）一条记录，撤销完成即删除该记录。
type ProgressStore struct {
	mu  sync.Mutex
	col *repo.Collection[LessonProgress]
}

func NewProgressStore(storages ...repo.Storage) *ProgressStore {
	return &ProgressStore{col: repo.NewCollection[LessonProgress](repoStorage(storages), "progress")}
}

func progressID(enrollmentID, lessonSlug string) string {
	return enrollmentID + "\x00" + lessonSlug
}

// Mark 标记某条报名的某个课时已完成。重复标记同一课时幂等，返回既有记录且 created=false。
func (s *ProgressStore) Mark(enrollmentID, lessonSlug string) (LessonProgress, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := progressID(enrollmentID, lessonSlug)
	if existing, err := s.col.Get(id); err == nil {
		return *existing, false, nil
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return LessonProgress{}, false, err
	}
	row := LessonProgress{
		EnrollmentID: enrollmentID,
		LessonSlug:   lessonSlug,
		Seq:          s.nextSeq(enrollmentID),
		DoneAt:       time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.col.Put(id, &row); err != nil {
		return LessonProgress{}, false, err
	}
	return row, true, nil
}

// Unmark 撤销课时完成。记录本就不存在时返回 removed=false（幂等）。
func (s *ProgressStore) Unmark(enrollmentID, lessonSlug string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.col.Delete(progressID(enrollmentID, lessonSlug))
	if errors.Is(err, corestorage.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Lessons 返回该报名已完成的课时 slug，按写入先后排序。
func (s *ProgressStore) Lessons(enrollmentID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := s.rows(enrollmentID)
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seq < rows[j].Seq })
	slugs := make([]string, 0, len(rows))
	for _, row := range rows {
		slugs = append(slugs, row.LessonSlug)
	}
	return slugs
}

// rows 取某条报名的全部完成记录。调用方须持 s.mu。
func (s *ProgressStore) rows(enrollmentID string) []LessonProgress {
	all := listAll(s.col)
	rows := make([]LessonProgress, 0, len(all))
	for _, row := range all {
		if row.EnrollmentID == enrollmentID {
			rows = append(rows, *row)
		}
	}
	return rows
}

// nextSeq 取该报名内的下一个写入序号。调用方须持 s.mu。
func (s *ProgressStore) nextSeq(enrollmentID string) int {
	max := 0
	for _, row := range s.rows(enrollmentID) {
		if row.Seq > max {
			max = row.Seq
		}
	}
	return max + 1
}
