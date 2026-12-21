package store

import "testing"

func TestProgressStore_MarkOrderAndUndo(t *testing.T) {
	s := NewProgressStore()
	const enr = "c-1:lea-1"

	if _, created, err := s.Mark(enr, "lesson-b"); err != nil || !created {
		t.Fatalf("first mark created=%v err=%v", created, err)
	}
	if _, created, err := s.Mark(enr, "lesson-a"); err != nil || !created {
		t.Fatalf("second mark created=%v err=%v", created, err)
	}
	// 重复标记幂等：created=false，不改顺序
	if row, created, err := s.Mark(enr, "lesson-b"); err != nil || created {
		t.Fatalf("repeat mark row=%+v created=%v err=%v", row, created, err)
	}
	if got := s.Lessons(enr); len(got) != 2 || got[0] != "lesson-b" || got[1] != "lesson-a" {
		t.Fatalf("lessons = %v, want [lesson-b lesson-a]（按写入先后）", got)
	}

	// 别的报名的进度互不影响
	if _, _, err := s.Mark("c-1:lea-2", "lesson-a"); err != nil {
		t.Fatal(err)
	}
	if got := s.Lessons("c-1:lea-2"); len(got) != 1 || got[0] != "lesson-a" {
		t.Fatalf("other enrollment lessons = %v", got)
	}
	if got := s.Lessons(enr); len(got) != 2 {
		t.Fatalf("lessons after other mark = %v", got)
	}
	if got := s.Lessons("c-9:lea-9"); len(got) != 0 {
		t.Fatalf("unknown enrollment lessons = %v, want 空切片", got)
	}

	// 撤销：记录移除，重复撤销幂等
	removed, err := s.Unmark(enr, "lesson-b")
	if err != nil || !removed {
		t.Fatalf("unmark removed=%v err=%v", removed, err)
	}
	if got := s.Lessons(enr); len(got) != 1 || got[0] != "lesson-a" {
		t.Fatalf("lessons after undo = %v", got)
	}
	if removed, err := s.Unmark(enr, "lesson-b"); err != nil || removed {
		t.Fatalf("repeat unmark removed=%v err=%v", removed, err)
	}

	// 撤销后可重新标记，序号重新排到最后
	if _, created, err := s.Mark(enr, "lesson-b"); err != nil || !created {
		t.Fatalf("re-mark created=%v err=%v", created, err)
	}
	if got := s.Lessons(enr); len(got) != 2 || got[1] != "lesson-b" {
		t.Fatalf("lessons after re-mark = %v", got)
	}
}

func TestProgressStore_PersistsAndRestores(t *testing.T) {
	dir := t.TempDir()
	const enr = "c-1:lea-1"

	s1 := NewProgressStore(NewSnapshotStorage(NewFilePersister(dir)))
	if _, _, err := s1.Mark(enr, "lesson-1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s1.Mark(enr, "lesson-2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s1.Unmark(enr, "lesson-1"); err != nil {
		t.Fatal(err)
	}

	// 新实例模拟重启：课时完成度与撤销结果都已落盘
	s2 := NewProgressStore(NewSnapshotStorage(NewFilePersister(dir)))
	if got := s2.Lessons(enr); len(got) != 1 || got[0] != "lesson-2" {
		t.Fatalf("restored lessons = %v, want [lesson-2]", got)
	}
	// 重复标记仍在（重启后 created 仍为 false）
	if _, created, err := s2.Mark(enr, "lesson-2"); err != nil || created {
		t.Fatalf("restored repeat mark created=%v err=%v", created, err)
	}
}
