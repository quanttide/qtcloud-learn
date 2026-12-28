// Command migrate 对学习云快照做一次性迁移与数据体检。
//
// 用法：
//
//	migrate [-apply] artifact-refs     # 把单值 artifact_ref 迁移为 artifact_refs 列表，缺省只演练
//	migrate [-apply] portfolio-slugs   # 补作品 slug 与初始 link_status，缺省只演练
//	migrate user-ids                   # 体检学习者 user_id 重复映射，存在重复时退出码 1
//
// -apply 可写在子命令前或后，例如 migrate artifact-refs -apply 等价于 migrate -apply artifact-refs。
//
// 持久化后端与 provider 一致：OSS_BUCKET 非空走 OSS，否则 DATA_DIR 走本地文件。
package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

func main() {
	cmd, apply := parseArgs(os.Args[1:])

	persister, err := store.NewPersisterFromEnv()
	if err != nil {
		log.Fatalf("select persister: %v", err)
	}
	if persister == nil {
		log.Fatal("需要设置 OSS_BUCKET 或 DATA_DIR 指定快照后端")
	}

	switch cmd {
	case "artifact-refs":
		if err := runArtifactRefs(persister, apply); err != nil {
			log.Fatalf("artifact-refs: %v", err)
		}
	case "portfolio-slugs":
		if err := runPortfolioSlugs(persister, apply); err != nil {
			log.Fatalf("portfolio-slugs: %v", err)
		}
	case "user-ids":
		if err := runUserIDs(persister); err != nil {
			log.Fatalf("user-ids: %v", err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

// parseArgs 解析子命令与 -apply；-apply 可放在子命令前后，保持旧命令 `migrate -apply artifact-refs` 兼容。
func parseArgs(args []string) (cmd string, apply bool) {
	for _, arg := range args {
		switch arg {
		case "-apply", "--apply":
			apply = true
		case "-h", "--help":
			usage()
			os.Exit(0)
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "未知参数: %s\n", arg)
				usage()
				os.Exit(2)
			}
			if cmd != "" {
				fmt.Fprintf(os.Stderr, "多余参数: %s\n", arg)
				usage()
				os.Exit(2)
			}
			cmd = arg
		}
	}
	return cmd, apply
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: migrate [-apply] artifact-refs | migrate [-apply] portfolio-slugs | migrate user-ids")
}

func runArtifactRefs(p store.Persister, apply bool) error {
	raw, err := p.Load("artifact.json")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		fmt.Println("artifact.json 不存在或为空，无需迁移")
		return nil
	}
	out, report, err := migrate.MigrateArtifactRefs(raw)
	if err != nil {
		return err
	}
	fmt.Printf("作品 %d 条：单值引用 %d 条，已是列表 %d 条，无引用 %d 条\n",
		report.Records, report.Changed, report.AlreadyList, report.WithoutRef)
	if report.Changed == 0 {
		fmt.Println("无需写回")
		return nil
	}
	if !apply {
		fmt.Println("演练模式未写回；确认无误后加 -apply 执行")
		return nil
	}
	if err := p.Store("artifact.json", out); err != nil {
		return err
	}
	fmt.Println("已写回 artifact.json")
	return nil
}

func runPortfolioSlugs(p store.Persister, apply bool) error {
	raw, err := p.Load("artifact.json")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		fmt.Println("artifact.json 不存在或为空，无需迁移")
		return nil
	}
	out, report, err := migrate.MigratePortfolioSlugs(raw)
	if err != nil {
		return err
	}
	fmt.Printf("作品 %d 条：slug 补写 %d 条，保留 %d 条，未匹配 %d 条；link_status 初始化 %d 条，保留 %d 条；source_url 补写 %d 条，保留 %d 条，缺失 %d 条\n",
		report.Records, report.SlugAssigned, report.SlugKept, report.SlugUnmapped,
		report.LinkStatusSet, report.LinkStatusKept, report.SourceURLSet, report.SourceURLKept, report.SourceURLMissing)
	for _, row := range report.Rows {
		fmt.Printf("- %s: slug=%s (%s) link_status=%s (%s) source_url=%s (%s)\n",
			row.ID, row.Slug, row.SlugAction, row.LinkStatus, row.LinkStatusAction, row.SourceURL, row.SourceURLAction)
	}
	if report.Changed == 0 {
		fmt.Println("无需写回")
		return nil
	}
	if !apply {
		fmt.Println("演练模式未写回；确认无误后加 -apply 执行（写回前请先备份 artifact.json）")
		return nil
	}
	if err := p.Store("artifact.json", out); err != nil {
		return err
	}
	fmt.Println("已写回 artifact.json")
	return nil
}

func runUserIDs(p store.Persister) error {
	raw, err := p.Load("lea.json")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		fmt.Println("lea.json 不存在或为空，没有学习者")
		return nil
	}
	report, err := migrate.DuplicateUserIDs(raw)
	if err != nil {
		return err
	}
	fmt.Printf("学习者 %d 条，绑定账号 %d 条，重复映射 %d 组\n",
		report.Learners, report.Bound, len(report.Duplicates))
	if len(report.Duplicates) == 0 {
		return nil
	}
	userIDs := make([]string, 0, len(report.Duplicates))
	for userID := range report.Duplicates {
		userIDs = append(userIDs, userID)
	}
	sort.Strings(userIDs)
	for _, userID := range userIDs {
		fmt.Printf("user_id %s → %v\n", userID, report.Duplicates[userID])
	}
	return fmt.Errorf("存在 %d 组 user_id 重复映射，启用唯一性校验前需先清理", len(report.Duplicates))
}
