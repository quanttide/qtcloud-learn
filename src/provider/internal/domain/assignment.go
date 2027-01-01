package domain

import (
	"sort"
	"strings"
	"time"
)

// 作业状态。
const (
	AssignmentDraft     = "draft"
	AssignmentPublished = "published"
	AssignmentClosed    = "closed"
)

// 提交来源：学员本人提交 / 管理员补录。
const (
	SubmissionSourceSelf  = "self"
	SubmissionSourceAdmin = "admin"
)

// 作业类型：练习 / 考试。type 是状态机路由键，缺省「练习」。
const (
	AssignmentTypePractice = "练习"
	AssignmentTypeExam     = "考试"
)

// IsValidAssignmentType 判定作业类型是否合法。
func IsValidAssignmentType(t string) bool {
	return t == AssignmentTypePractice || t == AssignmentTypeExam
}

// NormalizeAssignmentType 空缺省「练习」，其余原值返回。
func NormalizeAssignmentType(t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return AssignmentTypePractice
	}
	return t
}

// Assignment 是一次班级作业（布置）。
type Assignment struct {
	ID        string `json:"id"`
	ClassID   string `json:"class_id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	Brief     string `json:"brief,omitempty"`
	DueAt     string `json:"due_at,omitempty"`
	Status    string `json:"status"`
	CreatedBy string `json:"created_by,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// Submission 是一名学员对一次作业的提交。同一学员可多次提交（保留记录），
// 核对时以 LatestAt 最新一条为准。
type Submission struct {
	ID             string `json:"id"`
	AssignmentID   string `json:"assignment_id"`
	ClassID        string `json:"class_id"`
	LearnerID      string `json:"learner_id"`
	LearnerName    string `json:"learner_name,omitempty"`
	URL            string `json:"url,omitempty"`
	Note           string `json:"note,omitempty"`
	Source         string `json:"source,omitempty"`
	RecordedBy     string `json:"recorded_by,omitempty"`
	RecordedByName string `json:"recorded_by_name,omitempty"`
	SubmittedAt    string `json:"submitted_at,omitempty"`
}

// NormalizeName 归一化学员姓名用于名单核对：去首尾/内部多余空白、全角空格转半角、
// 常见全角字母数字转半角，并转小写。中文不受大小写转换影响。
func NormalizeName(s string) string {
	s = strings.ReplaceAll(s, "　", " ")
	s = strings.TrimSpace(s)
	// 折叠连续空白。
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if !prevSpace && b.Len() > 0 {
				b.WriteRune(' ')
			}
			prevSpace = true
			continue
		}
		prevSpace = false
		// 全角 ASCII（！～ 对应 U+FF01..U+FF5E）转半角。
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		}
		b.WriteRune(r)
	}
	return strings.ToLower(strings.TrimSpace(b.String()))
}

// RosterEntry 是名单中的一个人（可带 learner id；手动粘贴名单通常只有姓名）。
type RosterEntry struct {
	LearnerID string
	Name      string
}

// SubmissionInput 是核对用的一条提交（来自粘贴的提交记录）。
type SubmissionInput struct {
	LearnerID   string
	Name        string
	URL         string
	SubmittedAt string
}

// ReconcileRow 是核对结果中的一个学员行。
type ReconcileRow struct {
	LearnerID     string `json:"learner_id,omitempty"`
	Name          string `json:"name"`
	NormalizedKey string `json:"normalized_key"`
	Status        string `json:"status"` // submitted / missing / outside_roster
	Duplicate     bool   `json:"duplicate,omitempty"`
	Count         int    `json:"count"`
	LatestURL     string `json:"latest_url,omitempty"`
	LatestAt      string `json:"latest_at,omitempty"`
}

// ReconcileSummary 是一次名单核对的汇总。
type ReconcileSummary struct {
	TotalRoster    int            `json:"total_roster"`
	Submitted      int            `json:"submitted"`
	Missing        int            `json:"missing"`
	OutsideRoster  int            `json:"outside_roster"`
	DuplicateNames int            `json:"duplicate_names"`
	Rows           []ReconcileRow `json:"rows"`
}

// Reconcile 把班级名单与提交记录对齐：
//   - 名单中每人：有提交→submitted（同一人多条标 duplicate、Count 为条数，取最新一条 URL/时间）；
//     无提交→missing。
//   - 提交里出现但名单没有的姓名/ID：outside_roster（不并入 missing）。
//
// 匹配优先用非空 LearnerID，其次用 NormalizeName 后的姓名键。
func Reconcile(roster []RosterEntry, submissions []SubmissionInput) ReconcileSummary {
	// 名单键：learner id 与归一姓名都建索引指向行。
	type rosterPerson struct {
		row ReconcileRow
	}
	byID := map[string]int{}   // learner id -> roster 行下标
	byName := map[string]int{} // normalized name -> roster 行下标
	rows := make([]ReconcileRow, 0, len(roster)+len(submissions))

	for _, r := range roster {
		name := strings.TrimSpace(r.Name)
		key := NormalizeName(name)
		idx := len(rows)
		rows = append(rows, ReconcileRow{
			LearnerID:     strings.TrimSpace(r.LearnerID),
			Name:          name,
			NormalizedKey: key,
			Status:        "missing",
		})
		if id := strings.TrimSpace(r.LearnerID); id != "" {
			byID[id] = idx
		}
		if key != "" {
			byName[key] = idx
		}
	}

	// 汇总提交到匹配的名单行，或暂存为名单外。
	type agg struct {
		count  int
		latest SubmissionInput
		has    bool
	}
	matched := map[int]*agg{}
	var outside []ReconcileRow
	outsideIndex := map[string]int{} // key -> outside 下标

	matchIndex := func(s SubmissionInput) (int, bool) {
		if id := strings.TrimSpace(s.LearnerID); id != "" {
			if idx, ok := byID[id]; ok {
				return idx, true
			}
		}
		key := NormalizeName(s.Name)
		if key != "" {
			if idx, ok := byName[key]; ok {
				return idx, true
			}
		}
		return 0, false
	}

	for _, s := range submissions {
		if idx, ok := matchIndex(s); ok {
			a := matched[idx]
			if a == nil {
				a = &agg{}
				matched[idx] = a
			}
			a.count++
			if !a.has || laterThan(s.SubmittedAt, a.latest.SubmittedAt) {
				a.latest = s
				a.has = true
			}
			continue
		}
		// 名单外：按 id/姓名归并。
		id := strings.TrimSpace(s.LearnerID)
		key := NormalizeName(s.Name)
		mapKey := "name:" + key
		if id != "" {
			mapKey = "id:" + id
		}
		if oi, ok := outsideIndex[mapKey]; ok {
			row := &outside[oi]
			row.Count++
			row.Duplicate = row.Count > 1
			if laterThan(s.SubmittedAt, row.LatestAt) || row.LatestAt == "" {
				row.LatestURL = s.URL
				row.LatestAt = s.SubmittedAt
			}
			continue
		}
		outsideIndex[mapKey] = len(outside)
		outside = append(outside, ReconcileRow{
			LearnerID:     id,
			Name:          strings.TrimSpace(s.Name),
			NormalizedKey: key,
			Status:        "outside_roster",
			Count:         1,
			LatestURL:     s.URL,
			LatestAt:      s.SubmittedAt,
		})
	}

	summary := ReconcileSummary{TotalRoster: len(roster)}
	for i := range rows {
		if a, ok := matched[i]; ok {
			rows[i].Status = "submitted"
			rows[i].Count = a.count
			rows[i].Duplicate = a.count > 1
			rows[i].LatestURL = a.latest.URL
			rows[i].LatestAt = a.latest.SubmittedAt
		}
		switch rows[i].Status {
		case "submitted":
			summary.Submitted++
		case "missing":
			summary.Missing++
		}
		if rows[i].Duplicate {
			summary.DuplicateNames++
		}
	}
	for i := range outside {
		if outside[i].Duplicate {
			summary.DuplicateNames++
		}
	}
	rows = append(rows, outside...)
	summary.OutsideRoster = len(outside)
	summary.Rows = rows
	return summary
}

// laterThan 比较两个时间字符串；无法解析时按 RFC3339 字符串/日期比较，
// 空时间视为最早。
func laterThan(a, b string) bool {
	ta, oka := parseTimeFlex(a)
	tb, okb := parseTimeFlex(b)
	if oka && okb {
		return ta.After(tb)
	}
	if a == "" {
		return false
	}
	if b == "" {
		return true
	}
	return a > b
}

func parseTimeFlex(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// SortedSubmissions 按提交时间排序（存储层可用）。
func SortedSubmissions(rows []Submission) []Submission {
	out := append([]Submission(nil), rows...)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SubmittedAt < out[j].SubmittedAt
	})
	return out
}
