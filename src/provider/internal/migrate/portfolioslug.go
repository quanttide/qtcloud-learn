package migrate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// portfolioSlugByArtifactID 是存量 17 件作品的公开 URL slug 对照表（按作品 id 固化）。
// 同一 learner 下 slug 唯一；作品 slug 由维护者修订，不由标题自动生成。
var portfolioSlugByArtifactID = map[string]string{
	"learner-01-lijiehan-01": "chuzhou-chuanchuan-v1",
	"learner-01-lijiehan-02": "coffee-random-events",
	"learner-01-lijiehan-03": "worker-game",
	"learner-01-lijiehan-04": "promo-playtest-feedback",
	"learner-01-lijiehan-05": "store-dashboard",
	"learner-01-lijiehan-06": "lianliankan-onet",
	"learner-01-lijiehan-07": "ai-coding-course-video",
	"learner-01-lijiehan-08": "learning-record",

	"learner-02-liuyueyun-01": "chuanchuan-remix",
	"learner-02-liuyueyun-02": "show-not-tell",

	"learner-03-kza-01": "chuzhou-night-stall-v2",

	"learner-04-mengjinman-01": "chuzhou-night-skewers",
	"learner-04-mengjinman-02": "chuanchuan-quick-play-v2-8",
	"learner-04-mengjinman-03": "how-a-game-is-made",

	"learner-05-qinyuexin-01": "rainy-night-dinner-trip",
	"learner-05-qinyuexin-02": "show-not-tell",
	"learner-05-qinyuexin-03": "show-not-tell-v2",
}

// SuggestedPortfolioSlug 返回指定作品 id 的建议公开 slug。
func SuggestedPortfolioSlug(artifactID string) (string, bool) {
	slug, ok := portfolioSlugByArtifactID[artifactID]
	return slug, ok
}

// PortfolioSlugRow 是一条作品在迁移中的 slug / link_status 处理摘要。
type PortfolioSlugRow struct {
	ID               string
	Slug             string
	SlugAction       string // assign / keep / unmapped
	LinkStatus       string
	LinkStatusAction string // set / keep
	SourceURL        string
	SourceURLAction  string // set / keep / missing
}

// PortfolioSlugsReport 汇总 portfolio-slugs 迁移结果。
type PortfolioSlugsReport struct {
	Records          int
	Changed          int
	SlugAssigned     int
	SlugKept         int
	SlugUnmapped     int
	LinkStatusSet    int
	LinkStatusKept   int
	SourceURLSet     int
	SourceURLKept    int
	SourceURLMissing int
	Rows             []PortfolioSlugRow
}

// MigratePortfolioSlugs 为存量作品补作品 slug、初始 link_status=unknown 与 source_url=url 镜像。
// 幂等：已有非空 slug / link_status / source_url 一律保留，不覆盖人工修订；未知 id 记入 unmapped，不写 slug。
// 未发生改写时返回原始字节。
func MigratePortfolioSlugs(raw []byte) ([]byte, PortfolioSlugsReport, error) {
	var report PortfolioSlugsReport
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return nil, report, err
	}
	report.Records = len(data)
	ids := make([]string, 0, len(data))
	for id := range data {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data[id], &fields); err != nil {
			return nil, report, fmt.Errorf("artifact %s: %w", id, err)
		}
		row := PortfolioSlugRow{ID: id}
		changed := false

		currentSlug, err := stringField(fields, "slug")
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: slug: %w", id, err)
		}
		switch {
		case currentSlug != "":
			row.Slug = currentSlug
			row.SlugAction = "keep"
			report.SlugKept++
		default:
			if suggested, ok := portfolioSlugByArtifactID[id]; ok {
				encoded, err := json.Marshal(suggested)
				if err != nil {
					return nil, report, fmt.Errorf("artifact %s: encode slug: %w", id, err)
				}
				fields["slug"] = encoded
				row.Slug = suggested
				row.SlugAction = "assign"
				report.SlugAssigned++
				changed = true
			} else {
				row.SlugAction = "unmapped"
				report.SlugUnmapped++
			}
		}

		currentStatus, err := stringField(fields, "link_status")
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: link_status: %w", id, err)
		}
		if currentStatus != "" {
			row.LinkStatus = currentStatus
			row.LinkStatusAction = "keep"
			report.LinkStatusKept++
		} else {
			fields["link_status"] = json.RawMessage(`"unknown"`)
			row.LinkStatus = "unknown"
			row.LinkStatusAction = "set"
			report.LinkStatusSet++
			changed = true
		}

		currentSource, err := stringField(fields, "source_url")
		if err != nil {
			return nil, report, fmt.Errorf("artifact %s: source_url: %w", id, err)
		}
		if currentSource != "" {
			row.SourceURL = currentSource
			row.SourceURLAction = "keep"
			report.SourceURLKept++
		} else {
			legacyURL, err := stringField(fields, "url")
			if err != nil {
				return nil, report, fmt.Errorf("artifact %s: url: %w", id, err)
			}
			if legacyURL != "" {
				encoded, err := json.Marshal(legacyURL)
				if err != nil {
					return nil, report, fmt.Errorf("artifact %s: encode source_url: %w", id, err)
				}
				fields["source_url"] = encoded
				row.SourceURL = legacyURL
				row.SourceURLAction = "set"
				report.SourceURLSet++
				changed = true
			} else {
				row.SourceURLAction = "missing"
				report.SourceURLMissing++
			}
		}

		if changed {
			encoded, err := json.Marshal(fields)
			if err != nil {
				return nil, report, fmt.Errorf("artifact %s: encode record: %w", id, err)
			}
			data[id] = encoded
			report.Changed++
		}
		report.Rows = append(report.Rows, row)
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

func stringField(fields map[string]json.RawMessage, key string) (string, error) {
	raw, ok := fields[key]
	if !ok {
		return "", nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}
