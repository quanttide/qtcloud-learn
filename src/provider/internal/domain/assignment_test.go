package domain

import "testing"

func TestNormalizeName(t *testing.T) {
	cases := []struct{ in, want string }{
		{" 张 三 ", "张 三"},
		{"Zhang San", "zhang san"},
		{"Ｚｈａｎｇ", "zhang"}, // 全角转半角+小写
		{"李　四", "李 四"},     // 全角空格折叠为单个半角空格
		{"Wang   Wu", "wang wu"},
	}
	for _, c := range cases {
		if got := NormalizeName(c.in); got != c.want {
			t.Errorf("NormalizeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestReconcile_BasicThreeWay(t *testing.T) {
	roster := []RosterEntry{
		{LearnerID: "l1", Name: "张三"},
		{LearnerID: "l2", Name: "李四"},
		{LearnerID: "l3", Name: "王五"},
	}
	subs := []SubmissionInput{
		{LearnerID: "l1", Name: "张三", URL: "https://a/1", SubmittedAt: "2026-12-29T10:00:00Z"},
		{Name: "赵六", URL: "https://a/outside", SubmittedAt: "2026-12-29T11:00:00Z"}, // 名单外
	}
	got := Reconcile(roster, subs)

	if got.TotalRoster != 3 || got.Submitted != 1 || got.Missing != 2 || got.OutsideRoster != 1 {
		t.Fatalf("summary = %+v", got)
	}
	byName := map[string]ReconcileRow{}
	for _, r := range got.Rows {
		byName[r.Name] = r
	}
	if byName["张三"].Status != "submitted" || byName["张三"].LatestURL != "https://a/1" {
		t.Fatalf("张三 row = %+v", byName["张三"])
	}
	if byName["李四"].Status != "missing" || byName["王五"].Status != "missing" {
		t.Fatalf("missing rows wrong: %+v %+v", byName["李四"], byName["王五"])
	}
	out := byName["赵六"]
	if out.Status != "outside_roster" {
		t.Fatalf("赵六 should be outside_roster, got %+v", out)
	}
}

func TestReconcile_DuplicateCountsLatest(t *testing.T) {
	roster := []RosterEntry{{LearnerID: "l1", Name: "张三"}}
	subs := []SubmissionInput{
		{LearnerID: "l1", URL: "old", SubmittedAt: "2026-12-29T09:00:00Z"},
		{LearnerID: "l1", URL: "new", SubmittedAt: "2026-12-29T12:00:00Z"},
	}
	got := Reconcile(roster, subs)
	if got.Submitted != 1 || got.DuplicateNames != 1 {
		t.Fatalf("summary = %+v", got)
	}
	r := got.Rows[0]
	if !r.Duplicate || r.Count != 2 || r.LatestURL != "new" {
		t.Fatalf("row = %+v", r)
	}
}

func TestReconcile_NameMatchingWithSpacesAndWidth(t *testing.T) {
	roster := []RosterEntry{{Name: "李 四"}}
	subs := []SubmissionInput{{Name: "ｌｉ　ｓｉ"}} // 全角+空格+小写归一后应为 "li si"，不匹配中文
	// 中文/拼音不应误匹配：这条应落到名单外。
	got := Reconcile(roster, subs)
	if got.Missing != 1 || got.OutsideRoster != 1 {
		t.Fatalf("pinyin must not match Chinese: %+v", got)
	}

	// 全角中文空格变体应匹配。
	subs2 := []SubmissionInput{{Name: "李　四"}}
	got2 := Reconcile(roster, subs2)
	if got2.Submitted != 1 {
		t.Fatalf("full-width space variant should match: %+v", got2.Rows)
	}
}

func TestReconcile_EmptyInputs(t *testing.T) {
	got := Reconcile(nil, nil)
	if got.TotalRoster != 0 || len(got.Rows) != 0 {
		t.Fatalf("empty reconcile = %+v", got)
	}
}

func TestReconcile_OutsideDuplicateMerged(t *testing.T) {
	roster := []RosterEntry{{Name: "张三"}}
	subs := []SubmissionInput{
		{Name: "钱七", URL: "u1"},
		{Name: "钱七", URL: "u2"},
	}
	got := Reconcile(roster, subs)
	if got.OutsideRoster != 1 || got.DuplicateNames != 1 {
		t.Fatalf("outside dup summary = %+v", got)
	}
	var q ReconcileRow
	for _, r := range got.Rows {
		if r.Name == "钱七" {
			q = r
		}
	}
	if q.Count != 2 || !q.Duplicate {
		t.Fatalf("outside row = %+v", q)
	}
}
