package migrate_test

import (
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
)

func TestMigratePortfolioSlugsAssignAndKeep(t *testing.T) {
	raw := []byte(`{"data":{
		"learner-01-lijiehan-06":{"id":"learner-01-lijiehan-06","title":"连连看 ONET","url":"https://example.com/onet"},
		"learner-01-lijiehan-01":{"id":"learner-01-lijiehan-01","slug":"manual-slug","link_status":"alive","source_url":"https://manual.example.com","url":"https://old.example.com"},
		"unknown-1":{"id":"unknown-1","title":"未知","url":"/works/unknown.jpg"}
	},"seq":1}`)
	out, report, err := migrate.MigratePortfolioSlugs(raw)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Records != 3 || report.SlugAssigned != 1 || report.SlugKept != 1 || report.SlugUnmapped != 1 {
		t.Fatalf("report slug = %+v", report)
	}
	if report.LinkStatusSet != 2 || report.LinkStatusKept != 1 {
		t.Fatalf("report link_status = %+v", report)
	}
	if report.SourceURLSet != 2 || report.SourceURLKept != 1 || report.SourceURLMissing != 0 {
		t.Fatalf("report source_url = %+v", report)
	}
	fields := decodeArtifact(t, out)
	if got := fields["learner-01-lijiehan-06"]["slug"]; got != "lianliankan-onet" {
		t.Fatalf("assigned slug = %v", got)
	}
	if got := fields["learner-01-lijiehan-06"]["link_status"]; got != "unknown" {
		t.Fatalf("initial link_status = %v", got)
	}
	if got := fields["learner-01-lijiehan-06"]["source_url"]; got != "https://example.com/onet" {
		t.Fatalf("source_url mirror = %v", got)
	}
	if got := fields["learner-01-lijiehan-01"]["slug"]; got != "manual-slug" {
		t.Fatalf("existing slug overwritten: %v", got)
	}
	if got := fields["learner-01-lijiehan-01"]["link_status"]; got != "alive" {
		t.Fatalf("existing link_status overwritten: %v", got)
	}
	if got := fields["learner-01-lijiehan-01"]["source_url"]; got != "https://manual.example.com" {
		t.Fatalf("existing source_url overwritten: %v", got)
	}
	if got := fields["unknown-1"]["source_url"]; got != "/works/unknown.jpg" {
		t.Fatalf("unknown source_url mirror = %v", got)
	}
	if _, hasSlug := fields["unknown-1"]["slug"]; hasSlug {
		t.Fatalf("unknown id should not get slug: %v", fields["unknown-1"])
	}

	// 幂等：再跑一次不产生改写。
	out2, report2, err := migrate.MigratePortfolioSlugs(out)
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if report2.Changed != 0 {
		t.Fatalf("second run changed %d records", report2.Changed)
	}
	if string(out2) != string(out) {
		t.Fatalf("second run should return input unchanged")
	}
}

func TestSuggestedPortfolioSlugCoversKnownWork(t *testing.T) {
	slug, ok := migrate.SuggestedPortfolioSlug("learner-01-lijiehan-06")
	if !ok || slug != "lianliankan-onet" {
		t.Fatalf("suggested slug = %q, %v", slug, ok)
	}
	if _, ok := migrate.SuggestedPortfolioSlug("unknown"); ok {
		t.Fatal("unknown id should not have suggestion")
	}
}
