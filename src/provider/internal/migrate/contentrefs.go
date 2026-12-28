package migrate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// ContentRefsRow 是单条作品的 content_kind / entry_path / hosted_url 迁移摘要。
type ContentRefsRow struct {
	ID     string
	Kind   string
	Entry  string
	Hosted string
	Action string // assigned / already_set / repo_missing / unmapped
}

// ContentRefsReport 汇总可渲染内容合同迁移结果。
type ContentRefsReport struct {
	Records     int
	Updated     int
	AlreadySet  int
	Unmapped    int
	RepoMissing int
	Rows        []ContentRefsRow
}

// MigrateContentRefs 为 Gitea 镜像作品补写 content_kind / entry_path / hosted_url。
// entry 来源：仓库树有 index.html → html/index.html；否则首个图片文件 → image/<file>；
// 都没有 → link（hosted_url 留空）。baseURL 为 provider 内容端点基址。
// 幂等：已有 content_kind 且（link 或 entry_path+hosted_url 非空）的记录保留。
func MigrateContentRefs(raw []byte, baseURL string, trees map[string][]gitea.TreeEntry) ([]byte, ContentRefsReport, error) {
	var report ContentRefsReport
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return nil, report, err
	}
	report.Records = len(data)
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, report, fmt.Errorf("content base url is empty")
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
		tree, ok := trees[repo]
		if !ok {
			report.RepoMissing++
			report.Rows = append(report.Rows, ContentRefsRow{ID: id, Action: "repo_missing"})
			continue
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data[id], &fields); err != nil {
			return nil, report, fmt.Errorf("artifact %s: %w", id, err)
		}
		kind, entry := classifyContent(tree)
		row := ContentRefsRow{ID: id, Kind: kind, Entry: entry, Action: "assigned"}
		if fieldsContentKind(fields) != "" {
			report.AlreadySet++
			row.Action = "already_set"
			report.Rows = append(report.Rows, row)
			continue
		}
		var learnerID, slug string
		if rawLearner, ok := fields["learner_id"]; ok {
			_ = json.Unmarshal(rawLearner, &learnerID)
		}
		if rawSlug, ok := fields["slug"]; ok {
			_ = json.Unmarshal(rawSlug, &slug)
		}
		slug = strings.TrimSpace(slug)
		if slug == "" {
			slug, _ = SuggestedPortfolioSlug(id)
		}
		learnerSlug := domain.LegacyLearnerSlug(learnerID)
		hosted := ""
		if kind != "link" {
			if learnerSlug == "" || slug == "" {
				return nil, report, fmt.Errorf("artifact %s: missing learner slug or work slug for hosted_url", id)
			}
			hosted = baseURL + "/learners/" + learnerSlug + "/portfolios/" + slug + "/content/" + entry
		}
		fields["content_kind"], _ = json.Marshal(kind)
		fields["entry_path"], _ = json.Marshal(entry)
		if hosted == "" {
			delete(fields, "hosted_url")
		} else {
			fields["hosted_url"], _ = json.Marshal(hosted)
		}
		encoded, err := json.Marshal(fields)
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: encode record: %w", id, err)
		}
		data[id] = encoded
		report.Updated++
		row.Hosted = hosted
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

func classifyContent(tree []gitea.TreeEntry) (kind, entry string) {
	var firstImage string
	paths := make([]string, 0, len(tree))
	for _, e := range tree {
		if e.Type != "" && e.Type != "blob" {
			continue
		}
		paths = append(paths, e.Path)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if p == "index.html" {
			return "html", "index.html"
		}
		if firstImage == "" && isImagePath(p) {
			firstImage = p
		}
	}
	if firstImage != "" {
		return "image", firstImage
	}
	return "link", ""
}

func isImagePath(p string) bool {
	lp := strings.ToLower(p)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg"} {
		if strings.HasSuffix(lp, ext) {
			return true
		}
	}
	return false
}

func fieldsContentKind(fields map[string]json.RawMessage) string {
	raw, ok := fields["content_kind"]
	if !ok {
		return ""
	}
	var kind string
	if err := json.Unmarshal(raw, &kind); err != nil {
		return ""
	}
	return strings.TrimSpace(kind)
}
