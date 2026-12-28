// Command migrate 对学习云快照做一次性迁移与数据体检。
//
// 用法：
//
//	migrate [-apply] artifact-refs     # 把单值 artifact_ref 迁移为 artifact_refs 列表，缺省只演练
//	migrate [-apply] portfolio-slugs   # 补作品 slug 与初始 link_status，缺省只演练
//	migrate user-ids                   # 体检学习者 user_id 重复映射，存在重复时退出码 1
//	migrate [-apply] content-refs      # 为 Gitea 镜像作品补 content_kind/entry_path/hosted_url（CONTENT_BASE_URL 必填）
//
// -apply 可写在子命令前或后，例如 migrate artifact-refs -apply 等价于 migrate -apply artifact-refs。
//
// 持久化后端与 provider 一致：OSS_BUCKET 非空走 OSS，否则 DATA_DIR 走本地文件。
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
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
	case "gitea-refs":
		if err := runGiteaRefs(persister, apply); err != nil {
			log.Fatalf("gitea-refs: %v", err)
		}
	case "content-refs":
		if err := runContentRefs(persister, apply); err != nil {
			log.Fatalf("content-refs: %v", err)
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
	fmt.Fprintln(os.Stderr, "用法: migrate [-apply] artifact-refs | migrate [-apply] portfolio-slugs | migrate [-apply] gitea-refs | migrate [-apply] content-refs | migrate user-ids")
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

// runGiteaRefs 读取 Gitea 课堂社区组织仓库列表，把作品 proposal_ref 对齐为 org/repo。
// 只读远端；默认演练，-apply 才写回 artifact.json。
func runGiteaRefs(p store.Persister, apply bool) error {
	client := gitea.NewFromEnv()
	if client == nil {
		return fmt.Errorf("需要设置 GITEA_API_BASE 与 GITEA_TOKEN（GITEA_ORG 默认 quanttide-class）")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	repos, err := client.ListOrgRepos(ctx)
	if err != nil {
		return err
	}
	raw, err := p.Load("artifact.json")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		fmt.Println("artifact.json 不存在或为空，无需迁移")
		return nil
	}
	out, report, err := migrate.MigrateGiteaRefs(raw, client.Org, migrate.RepoSet(repos))
	if err != nil {
		return err
	}
	fmt.Printf("作品 %d 条，组织仓库 %d 个：写入 proposal_ref %d 条，已对齐保留 %d 条，已有不同值保留 %d 条，仓库缺失 %d 条，未映射 %d 条\n",
		report.Records, len(repos), report.Updated, report.AlreadySet, report.Preserved, report.RepoMissing, report.Unmapped)
	for _, row := range report.Rows {
		if row.Action == "assigned" || row.Action == "repo_missing" {
			fmt.Printf("- %s → %s: %s\n", row.ID, row.Ref, row.Action)
		}
	}
	if report.Updated == 0 {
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

// runContentRefs 为 Gitea 镜像作品补写 content_kind / entry_path / hosted_url。
// 需 GITEA_API_BASE / GITEA_TOKEN 与 CONTENT_BASE_URL（provider 内容端点基址）；
// 默认演练，-apply 才写回 artifact.json。
func runContentRefs(p store.Persister, apply bool) error {
	client := gitea.NewFromEnv()
	if client == nil {
		return fmt.Errorf("需要设置 GITEA_API_BASE 与 GITEA_TOKEN（GITEA_ORG 默认 quanttide-class）")
	}
	base := strings.TrimSpace(os.Getenv("CONTENT_BASE_URL"))
	if base == "" {
		return fmt.Errorf("需要设置 CONTENT_BASE_URL（例如 https://<provider-host>）")
	}
	raw, err := p.Load("artifact.json")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		fmt.Println("artifact.json 不存在或为空，无需迁移")
		return nil
	}
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		return err
	}
	repos := map[string]bool{}
	for id := range data {
		if repo, ok := gitea.LegacyRepoForArtifact(id); ok {
			repos[repo] = true
		}
	}
	repoList := make([]string, 0, len(repos))
	for repo := range repos {
		repoList = append(repoList, repo)
	}
	sort.Strings(repoList)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	trees := map[string][]gitea.TreeEntry{}
	for _, repo := range repoList {
		tree, err := client.ListRepoTree(ctx, client.Org, repo, "main")
		if err != nil {
			if errors.Is(err, gitea.ErrNotFound) {
				continue
			}
			return fmt.Errorf("read gitea tree %s: %w", repo, err)
		}
		trees[repo] = tree
	}
	out, report, err := migrate.MigrateContentRefs(raw, base, trees)
	if err != nil {
		return err
	}
	fmt.Printf("作品 %d 条：写入 content_kind/entry_path/hosted_url %d 条，已设置保留 %d 条，仓库缺失 %d 条，未映射 %d 条\n",
		report.Records, report.Updated, report.AlreadySet, report.RepoMissing, report.Unmapped)
	for _, row := range report.Rows {
		if row.Action == "assigned" {
			fmt.Printf("- %s: kind=%s entry=%s hosted=%s\n", row.ID, row.Kind, row.Entry, row.Hosted)
		}
	}
	if report.Updated == 0 {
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
