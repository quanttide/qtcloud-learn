package migrate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// GiteaRefsRow 是单条作品的 Gitea 对齐摘要。
type GiteaRefsRow struct {
	ID     string
	Repo   string
	Ref    string
	Action string // assigned / already_set / preserved / repo_missing
}

// GiteaRefsReport 汇总艺术作品 ↔ Gitea 仓库（proposal_ref）对齐结果。
type GiteaRefsReport struct {
	Records     int
	Updated     int
	AlreadySet  int
	Preserved   int
	Unmapped    int
	RepoMissing int
	Rows        []GiteaRefsRow
}

// MigrateGiteaRefs 为存量作品补写 proposal_ref = <org>/<repo>。
// 幂等：已有非空 proposal_ref 一律保留（与本映射一致记 already_set，否则 preserved）；
// 只有仓库确实存在于 repos 集合中才写；未知作品 id 记 unmapped。
// 未发生改写时返回原始字节。
func MigrateGiteaRefs(raw []byte, org string, repos map[string]bool) ([]byte, GiteaRefsReport, error) {
	var report GiteaRefsReport
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return nil, report, err
	}
	report.Records = len(data)
	org = strings.TrimSpace(org)
	if org == "" {
		return nil, report, fmt.Errorf("gitea org is empty")
	}

	ids := make([]string, 0, len(data))
	for id := range data {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		repo, ok := gitea.LegacyRepoForArtifact(id)
		if !ok {
			report.Unmapped++
			continue
		}
		row := GiteaRefsRow{ID: id, Repo: repo, Ref: org + "/" + repo}
		if repos != nil && !repos[repo] {
			report.RepoMissing++
			row.Action = "repo_missing"
			report.Rows = append(report.Rows, row)
			continue
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data[id], &fields); err != nil {
			return nil, report, fmt.Errorf("artifact %s: %w", id, err)
		}
		if existing := proposalRefOf(fields); existing != "" {
			if existing == row.Ref {
				report.AlreadySet++
				row.Action = "already_set"
			} else {
				report.Preserved++
				row.Action = "preserved"
			}
			report.Rows = append(report.Rows, row)
			continue
		}
		encodedRef, err := json.Marshal(row.Ref)
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: encode proposal_ref: %w", id, err)
		}
		fields["proposal_ref"] = encodedRef
		encoded, err := json.Marshal(fields)
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: encode record: %w", id, err)
		}
		data[id] = encoded
		report.Updated++
		row.Action = "assigned"
		report.Rows = append(report.Rows, row)
	}

	if report.Updated == 0 {
		return raw, report, nil
	}
	out, err := store.EncodeSnapshot(data)
	if err != nil {
		return nil, report, err
	}
	return out, report, nil
}

// RepoSet 把组织仓库列表转为仓库名集合。
func RepoSet(repos []gitea.Repo) map[string]bool {
	set := make(map[string]bool, len(repos))
	for _, r := range repos {
		set[r.Name] = true
	}
	return set
}

func proposalRefOf(fields map[string]json.RawMessage) string {
	raw, ok := fields["proposal_ref"]
	if !ok {
		return ""
	}
	var ref string
	if err := json.Unmarshal(raw, &ref); err != nil {
		return ""
	}
	return strings.TrimSpace(ref)
}
