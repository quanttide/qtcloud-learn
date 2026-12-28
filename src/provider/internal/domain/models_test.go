package domain

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	toolkit "github.com/quanttide/quanttide-learn-toolkit/packages/go/pkg"
)

func TestLearner_JSON(t *testing.T) {
	l := Learner{
		ID: "lea-1", UserID: "user-123",
		Name: "张三", Badge: "1 个游戏", Bio: "2026 秋季班", Note: "内部备注", Slug: "zhangsan",
	}
	b, _ := json.Marshal(l)
	var got Learner
	json.Unmarshal(b, &got)
	if got.ID != "lea-1" || got.UserID != "user-123" || got.Name != "张三" || got.Badge != "1 个游戏" || got.Bio != "2026 秋季班" || got.Note != "内部备注" || got.Slug != "zhangsan" {
		t.Fatalf("roundtrip = %+v", got)
	}
}

func TestLearner_OptionalFields(t *testing.T) {
	// 展示字段均为可选：为空时不序列化
	b, _ := json.Marshal(Learner{ID: "lea-1"})
	if got := string(b); got != `{"id":"lea-1"}` {
		t.Fatalf("marshal = %s", got)
	}
}

func TestLearnArtifact_JSON(t *testing.T) {
	a := LearnArtifact{
		ID: "artifact-1", LearnerID: "lea-1", ClassID: "class-1", ClassName: "AI编程班",
		Title: "作品", Note: "说明", State: "已完成", URL: "https://example.com", Action: "打开作品 →",
		ArtifactRefs: []string{"office-1", "office-2"},
		Slug:         "demo-work", HostedURL: "/works/lea-1/demo-work/", SourceURL: "https://example.com",
		SnapshotAt: "2026-12-28T00:00:00Z", Version: "v1", LinkStatus: "alive",
		LastCheckedAt: "2026-12-28T01:00:00Z", CheckDetail: "http 200", ProposalRef: "learn-lab/demo", PublishRef: "https://github.com/demo",
	}
	b, _ := json.Marshal(a)
	var got LearnArtifact
	json.Unmarshal(b, &got)
	if !reflect.DeepEqual(got, a) {
		t.Fatalf("roundtrip = %+v, want %+v", got, a)
	}
}

func TestIsValidSlug(t *testing.T) {
	for _, slug := range []string{"lijiehan", "lianliankan-onet", "show-not-tell-v2", "a1"} {
		if !IsValidSlug(slug) {
			t.Errorf("IsValidSlug(%q) = false, want true", slug)
		}
	}
	for _, slug := range []string{"", "Bad", "bad_slug", "-bad", "bad-", "bad--slug", "bad slug"} {
		if IsValidSlug(slug) {
			t.Errorf("IsValidSlug(%q) = true, want false", slug)
		}
	}
}

func TestLearner_EffectiveSlug(t *testing.T) {
	legacy := Learner{ID: "learner-01-lijiehan"}
	if got := legacy.EffectiveSlug(); got != "lijiehan" {
		t.Fatalf("legacy slug = %q, want lijiehan", got)
	}
	explicit := Learner{ID: "learner-01-lijiehan", Slug: "li-jiehan"}
	if got := explicit.EffectiveSlug(); got != "li-jiehan" {
		t.Fatalf("explicit slug = %q, want li-jiehan", got)
	}
	lea := Learner{ID: "lea-3"}
	if got := lea.EffectiveSlug(); got != "" {
		t.Fatalf("lea id should have no slug, got %q", got)
	}
}

func TestLocalModelsIncludeToolkitCoreFields(t *testing.T) {
	assertFieldsCovered(t, reflect.TypeOf(toolkit.Learner{}), reflect.TypeOf(Learner{}))
	assertFieldsCovered(t, reflect.TypeOf(toolkit.LearnArtifact{}), reflect.TypeOf(LearnArtifact{}))
}

func assertFieldsCovered(t *testing.T, source, target reflect.Type) {
	t.Helper()
	names := func(rt reflect.Type) map[string]bool {
		out := map[string]bool{}
		for i := 0; i < rt.NumField(); i++ {
			name := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]
			if name != "" && name != "-" {
				out[name] = true
			}
		}
		return out
	}
	sourceFields, targetFields := names(source), names(target)
	for field := range sourceFields {
		if !targetFields[field] {
			t.Errorf("%s 缺少 toolkit 字段 %q", target.Name(), field)
		}
	}
}
