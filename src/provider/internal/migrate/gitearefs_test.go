package migrate_test

import (
	"bytes"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
)

func TestMigrateGiteaRefs(t *testing.T) {
	raw := []byte(`{"data":{
		"learner-01-lijiehan-06":{"id":"learner-01-lijiehan-06","title":"连连看"},
		"learner-01-lijiehan-01":{"id":"learner-01-lijiehan-01","proposal_ref":"quanttide-class/lijiehan-chuzhou-street-stall-replica"},
		"learner-02-liuyueyun-02":{"id":"learner-02-liuyueyun-02","proposal_ref":"learn-lab/old-name"},
		"learner-04-mengjinman-03":{"id":"learner-04-mengjinman-03"},
		"unknown-1":{"id":"unknown-1"}
	},"seq":7}`)
	repos := map[string]bool{
		"lijiehan-lianliankan-onet":             true,
		"lijiehan-chuzhou-street-stall-replica": true,
		"liuyueyun-show-not-tell-comic":         true,
	}
	out, report, err := migrate.MigrateGiteaRefs(raw, "quanttide-class", repos)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if report.Records != 5 || report.Updated != 1 || report.AlreadySet != 1 || report.Preserved != 1 || report.RepoMissing != 1 || report.Unmapped != 1 {
		t.Fatalf("report = %+v", report)
	}
	fields := decodeArtifact(t, out)
	if got := fields["learner-01-lijiehan-06"]["proposal_ref"]; got != "quanttide-class/lijiehan-lianliankan-onet" {
		t.Fatalf("assigned proposal_ref = %v", got)
	}
	if got := fields["learner-02-liuyueyun-02"]["proposal_ref"]; got != "learn-lab/old-name" {
		t.Fatalf("existing proposal_ref overwritten: %v", got)
	}
	if _, ok := fields["learner-04-mengjinman-03"]["proposal_ref"]; ok {
		t.Fatalf("missing repo should not get proposal_ref: %v", fields["learner-04-mengjinman-03"])
	}
	// 幂等：再跑一次不产生改写。
	out2, report2, err := migrate.MigrateGiteaRefs(out, "quanttide-class", repos)
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if report2.Updated != 0 || !bytes.Equal(out2, out) {
		t.Fatalf("second run updated=%d, bytes changed=%v", report2.Updated, !bytes.Equal(out2, out))
	}
}

func TestRepoSet(t *testing.T) {
	if !migrate.RepoSet([]gitea.Repo{{Name: "a"}, {Name: "b"}})["b"] {
		t.Fatal("RepoSet missing b")
	}
}
