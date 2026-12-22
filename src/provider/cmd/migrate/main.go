// Command migrate 对学习云快照做一次性迁移与数据体检。
//
// 用法：
//
//	migrate [-apply] artifact-refs   # 把单值 artifact_ref 迁移为 artifact_refs 列表，缺省只演练
//	migrate user-ids                 # 体检学习者 user_id 重复映射，存在重复时退出码 1
//
// 持久化后端与 provider 一致：OSS_BUCKET 非空走 OSS，否则 DATA_DIR 走本地文件。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

func main() {
	apply := flag.Bool("apply", false, "artifact-refs 迁移时实际写回，缺省只演练")
	flag.Usage = usage
	flag.Parse()

	persister, err := store.NewPersisterFromEnv()
	if err != nil {
		log.Fatalf("select persister: %v", err)
	}
	if persister == nil {
		log.Fatal("需要设置 OSS_BUCKET 或 DATA_DIR 指定快照后端")
	}

	switch cmd := flag.Arg(0); cmd {
	case "artifact-refs":
		if err := runArtifactRefs(persister, *apply); err != nil {
			log.Fatalf("artifact-refs: %v", err)
		}
	case "user-ids":
		if err := runUserIDs(persister); err != nil {
			log.Fatalf("user-ids: %v", err)
		}
	default:
		flag.Usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: migrate [-apply] artifact-refs | migrate user-ids")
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
