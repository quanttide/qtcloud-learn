package migrate

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// DuplicateUserIDsReport 汇总学习者快照中的 user_id 重复映射。
// 规格要求 user_id 非空时与学习者一一对应，重复项须在启用唯一性校验前清理。
type DuplicateUserIDsReport struct {
	Learners   int                 // 快照内学习者总数
	Bound      int                 // 带非空 user_id 的学习者数
	Duplicates map[string][]string // user_id → 学习者 id 列表（仅重复项，id 升序）
}

// DuplicateUserIDs 找出快照中同一个 user_id 绑定到多个学习者的情况；空 user_id 不参与比对。
func DuplicateUserIDs(raw []byte) (DuplicateUserIDsReport, error) {
	report := DuplicateUserIDsReport{Duplicates: map[string][]string{}}
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return report, err
	}
	report.Learners = len(data)
	byUserID := make(map[string][]string)
	for id, record := range data {
		var fields struct {
			ID     string `json:"id"`
			UserID string `json:"user_id"`
		}
		if err := json.Unmarshal(record, &fields); err != nil {
			return report, fmt.Errorf("learner %s: %w", id, err)
		}
		if fields.UserID == "" {
			continue
		}
		learnerID := fields.ID
		if learnerID == "" {
			learnerID = id
		}
		report.Bound++
		byUserID[fields.UserID] = append(byUserID[fields.UserID], learnerID)
	}
	for userID, ids := range byUserID {
		if len(ids) < 2 {
			continue
		}
		sort.Strings(ids)
		report.Duplicates[userID] = ids
	}
	return report, nil
}
