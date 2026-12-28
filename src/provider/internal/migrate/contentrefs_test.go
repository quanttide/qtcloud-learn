package migrate_test

import (
	"bytes"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
)

func TestMigrateContentRefs(t *testing.T) {
	raw := []byte(`{"data":{
		"learner-01-lijiehan-06":{"id":"learner-01-lijiehan-06","learner_id":"learner-01-lijiehan","slug":"lianliankan-onet"},
		"learner-05-qinyuexin-01":{"id":"learner-05-qinyuexin-01","learner_id":"learner-05-qinyuexin","slug":"rainy-night-dinner-trip"},
		"learner-01-lijiehan-01":{"id":"learner-01-lijiehan-01","learner_id":"learner-01-lijiehan","slug":"chuzhou-chuanchuan-v1"},
		"unknown-1":{"id":"unknown-1"}
	},"seq":1}`)
	trees := map[string][]gitea.TreeEntry{
		"lijiehan-lianliankan-onet": {
			{Path: "README.md", Type: "blob"}, {Path: "index.html", Type: "blob"},
		},
		"qinyuexin-comic-draft": {
			{Path: "README.md", Type: "blob"}, {Path: "qinyuexin-comic.png", Type: "blob"},
		},
		"lijiehan-chuzhou-street-stall-replica": {
			{Path: "README.md", Type: "blob"}, {Path: "SOURCE.txt", Type: "blob"},
		},
	}
	out, report, err := migrate.MigrateContentRefs(raw, "https://provider.example.com", trees)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Records != 4 || report.Updated != 3 || report.Unmapped != 1 {
		t.Fatalf("report = %+v", report)
	}
	fields := decodeArtifact(t, out)
	if got := fields["learner-01-lijiehan-06"]["content_kind"]; got != "html" {
		t.Fatalf("kind = %v", got)
	}
	if got := fields["learner-01-lijiehan-06"]["hosted_url"]; got != "https://provider.example.com/learners/lijiehan/portfolios/lianliankan-onet/content/index.html" {
		t.Fatalf("hosted_url = %v", got)
	}
	if got := fields["learner-05-qinyuexin-01"]; got["content_kind"] != "image" || got["entry_path"] != "qinyuexin-comic.png" {
		t.Fatalf("image row = %v", got)
	}
	if got := fields["learner-01-lijiehan-01"]; got["content_kind"] != "link" {
		t.Fatalf("link row = %v", got)
	}
	if _, ok := fields["learner-01-lijiehan-01"]["hosted_url"]; ok {
		t.Fatalf("link row should not get hosted_url: %v", fields["learner-01-lijiehan-01"])
	}
	// 幂等
	out2, report2, err := migrate.MigrateContentRefs(out, "https://provider.example.com", trees)
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if report2.Updated != 0 || !bytes.Equal(out2, out) {
		t.Fatalf("second run updated=%d", report2.Updated)
	}
}
