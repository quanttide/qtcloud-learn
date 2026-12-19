package store

// 持久化测试：写后落盘、新实例加载恢复（模拟重启不丢）。

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func TestArtifactPersistence(t *testing.T) {
	dir := t.TempDir()

	s1 := NewLearnArtifactStore(NewSnapshotStorage(NewFilePersister(dir)))
	created, err := s1.Create(&domain.LearnArtifact{
		ID: "artifact-1", LearnerID: "learner-1", ClassID: "class-1", ClassName: "AI编程班",
		Title: "作品一", Note: "说明", State: "已完成", URL: "https://example.com/1",
	})
	if err != nil || created.ID == "" {
		t.Fatalf("create failed: %+v, err=%v", created, err)
	}

	// 新实例模拟重启：懒加载后数据仍在
	s2 := NewLearnArtifactStore(NewSnapshotStorage(NewFilePersister(dir)))
	got, ok := s2.Get(created.ID)
	if !ok {
		t.Fatalf("restored artifact %s not found", created.ID)
	}
	if got.LearnerID != "learner-1" || got.ClassName != "AI编程班" || got.State != "已完成" {
		t.Errorf("restored = %+v", got)
	}

	// 后端无数据时按空表处理（首启）
	s3 := NewLearnArtifactStore(NewSnapshotStorage(NewFilePersister(t.TempDir())))
	if rows := s3.List(); len(rows) != 0 {
		t.Errorf("missing snapshot should be empty, got %d", len(rows))
	}
}

func TestPersistFileWritten(t *testing.T) {
	dir := t.TempDir()
	s := NewLearnerStore(NewSnapshotStorage(NewFilePersister(dir)))
	if _, err := s.Create(&domain.Learner{Name: "张三"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "lea.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("persist file not written: %v", err)
	}
}

func TestDeletePersisted(t *testing.T) {
	dir := t.TempDir()

	s1 := NewLearnerStore(NewSnapshotStorage(NewFilePersister(dir)))
	created, err := s1.Create(&domain.Learner{Name: "张三"})
	if err != nil {
		t.Fatal(err)
	}
	if !s1.Delete(created.ID) {
		t.Fatal("delete failed")
	}

	// 新实例模拟重启：删除结果已落盘，记录不应复活
	s2 := NewLearnerStore(NewSnapshotStorage(NewFilePersister(dir)))
	if _, ok := s2.Get(created.ID); ok {
		t.Fatal("deleted record resurrected after restart")
	}
	// 删除不存在的记录返回 false 且不应影响快照
	if s2.Delete("x") {
		t.Fatal("delete nonexistent ok = true")
	}
}
