package migrate_test

import (
	"encoding/json"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

func decodeArtifact(t *testing.T, raw []byte) map[string]map[string]any {
	t.Helper()
	data, err := store.DecodeSnapshot(raw)
	if err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	out := make(map[string]map[string]any, len(data))
	for id, record := range data {
		var fields map[string]any
		if err := json.Unmarshal(record, &fields); err != nil {
			t.Fatalf("decode artifact %s: %v", id, err)
		}
		out[id] = fields
	}
	return out
}

func TestMigrateArtifactRefsWrapsSingleRef(t *testing.T) {
	raw := []byte(`{"data":{"a1":{"id":"a1","artifact_ref":"office-1","extra":"keep"}},"seq":2}`)
	out, report, err := migrate.MigrateArtifactRefs(raw)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Records != 1 || report.Changed != 1 || report.AlreadyList != 0 || report.WithoutRef != 0 {
		t.Fatalf("report = %+v", report)
	}
	fields := decodeArtifact(t, out)["a1"]
	if _, stale := fields["artifact_ref"]; stale {
		t.Fatalf("artifact_ref should be removed: %+v", fields)
	}
	refs, ok := fields["artifact_refs"].([]any)
	if !ok || len(refs) != 1 || refs[0] != "office-1" {
		t.Fatalf("artifact_refs = %+v", fields["artifact_refs"])
	}
	if fields["extra"] != "keep" {
		t.Fatalf("unknown field should be preserved: %+v", fields)
	}
}

func TestMigrateArtifactRefsIdempotent(t *testing.T) {
	raw := []byte(`{"data":{"a1":{"id":"a1","artifact_refs":["office-1"]},"a2":{"id":"a2"}},"seq":1}`)
	out, report, err := migrate.MigrateArtifactRefs(raw)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Changed != 0 || report.AlreadyList != 1 || report.WithoutRef != 1 {
		t.Fatalf("report = %+v", report)
	}
	if string(out) != string(raw) {
		t.Fatalf("no rewrite expected, got %s", out)
	}
}

func TestMigrateArtifactRefsEmptyRefUntouched(t *testing.T) {
	raw := []byte(`{"data":{"a1":{"id":"a1","artifact_ref":""}},"seq":1}`)
	out, report, err := migrate.MigrateArtifactRefs(raw)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Changed != 0 || report.WithoutRef != 1 {
		t.Fatalf("report = %+v", report)
	}
	if string(out) != string(raw) {
		t.Fatalf("no rewrite expected, got %s", out)
	}
}

func TestMigrateArtifactRefsAcceptsArraySnapshot(t *testing.T) {
	raw := []byte(`[{"id":"a1","artifact_ref":"office-1"}]`)
	out, report, err := migrate.MigrateArtifactRefs(raw)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Changed != 1 {
		t.Fatalf("report = %+v", report)
	}
	fields := decodeArtifact(t, out)["a1"]
	if refs, ok := fields["artifact_refs"].([]any); !ok || len(refs) != 1 || refs[0] != "office-1" {
		t.Fatalf("artifact_refs = %+v", fields["artifact_refs"])
	}
}
