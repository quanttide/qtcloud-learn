// Package migrate 提供存量快照的一次性迁移与数据体检，供 cmd/migrate 调用。
package migrate

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// ArtifactRefsReport 汇总 artifact_ref → artifact_refs 的迁移结果。
type ArtifactRefsReport struct {
	Records     int // 快照内作品总数
	Changed     int // 本次改写为列表的记录数
	AlreadyList int // 已是 artifact_refs 列表、无需迁移的记录数
	WithoutRef  int // 没有办公产物引用的记录数
}

// MigrateArtifactRefs 把快照中单值 artifact_ref 迁移为 artifact_refs 列表。
// 幂等：已有 artifact_refs 的记录原样保留，无引用的记录不动；未发生改写时返回原始字节。
func MigrateArtifactRefs(raw []byte) ([]byte, ArtifactRefsReport, error) {
	var report ArtifactRefsReport
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return nil, report, err
	}
	report.Records = len(data)
	for id, record := range data {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(record, &fields); err != nil {
			return nil, report, fmt.Errorf("artifact %s: %w", id, err)
		}
		if _, ok := fields["artifact_refs"]; ok {
			report.AlreadyList++
			continue
		}
		refRaw, ok := fields["artifact_ref"]
		if !ok {
			report.WithoutRef++
			continue
		}
		var ref string
		if err := json.Unmarshal(refRaw, &ref); err != nil {
			return nil, report, fmt.Errorf("artifact %s: artifact_ref: %w", id, err)
		}
		if strings.TrimSpace(ref) == "" {
			report.WithoutRef++
			continue
		}
		refs, err := json.Marshal([]string{ref})
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: encode refs: %w", id, err)
		}
		fields["artifact_refs"] = refs
		delete(fields, "artifact_ref")
		encoded, err := json.Marshal(fields)
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: encode record: %w", id, err)
		}
		data[id] = encoded
		report.Changed++
	}
	if report.Changed == 0 {
		return raw, report, nil
	}
	out, err := store.EncodeSnapshot(data)
	if err != nil {
		return nil, report, err
	}
	return out, report, nil
}
