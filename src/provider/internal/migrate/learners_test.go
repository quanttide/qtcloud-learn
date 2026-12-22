package migrate_test

import (
	"reflect"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/migrate"
)

func TestDuplicateUserIDsDetectsSharedMapping(t *testing.T) {
	raw := []byte(`{"data":{"l1":{"id":"l1","user_id":"u1"},"l2":{"id":"l2","user_id":"u1"},"l3":{"id":"l3"}},"seq":3}`)
	report, err := migrate.DuplicateUserIDs(raw)
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if report.Learners != 3 || report.Bound != 2 {
		t.Fatalf("report = %+v", report)
	}
	if want := map[string][]string{"u1": {"l1", "l2"}}; !reflect.DeepEqual(report.Duplicates, want) {
		t.Fatalf("duplicates = %+v, want %+v", report.Duplicates, want)
	}
}

func TestDuplicateUserIDsCleanSnapshot(t *testing.T) {
	raw := []byte(`{"data":{"l1":{"id":"l1","user_id":"u1"},"l2":{"id":"l2","user_id":"u2"},"l3":{"id":"l3"}},"seq":3}`)
	report, err := migrate.DuplicateUserIDs(raw)
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if report.Bound != 2 || len(report.Duplicates) != 0 {
		t.Fatalf("report = %+v", report)
	}
}
