package domain

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestLearner_JSON(t *testing.T) {
	l := Learner{
		ID: "lea-1", UserID: "user-123",
		Name: "张三", Badge: "1 个游戏", Bio: "2026 秋季班", Note: "内部备注",
	}
	b, _ := json.Marshal(l)
	var got Learner
	json.Unmarshal(b, &got)
	if got.ID != "lea-1" || got.UserID != "user-123" || got.Name != "张三" || got.Badge != "1 个游戏" || got.Bio != "2026 秋季班" || got.Note != "内部备注" {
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
	}
	b, _ := json.Marshal(a)
	var got LearnArtifact
	json.Unmarshal(b, &got)
	if !reflect.DeepEqual(got, a) {
		t.Fatalf("roundtrip = %+v, want %+v", got, a)
	}
}
