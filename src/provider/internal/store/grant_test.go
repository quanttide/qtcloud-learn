package store

import (
	"errors"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

func TestGrantStore_GrantRevokeAndRegrant(t *testing.T) {
	gs := NewGrantStore()

	g1, err := gs.Create(&domain.ClassAdminGrant{ClassID: "c1", LearnerID: "l1", GrantedBy: "admin-sub"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if g1.Status != domain.GrantStatusActive || g1.GrantedAt == "" {
		t.Fatalf("grant = %+v, want active with granted_at", g1)
	}
	if !gs.Authorize("l1", "c1") || gs.Authorize("l1", "c2") || gs.Authorize("l2", "c1") {
		t.Fatalf("authorize scope wrong for l1/c1")
	}
	// 同班已有有效授权 -> 409 语义错误。
	if _, err := gs.Create(&domain.ClassAdminGrant{ClassID: "c1", LearnerID: "l1"}); !errors.Is(err, ErrGrantExists) {
		t.Fatalf("duplicate active err = %v, want ErrGrantExists", err)
	}
	// 同班可多名管理员。
	if _, err := gs.Create(&domain.ClassAdminGrant{ClassID: "c1", LearnerID: "l2"}); err != nil {
		t.Fatalf("second admin: %v", err)
	}

	revoked, err := gs.Revoke(g1.ID, "admin-sub")
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if revoked.Status != domain.GrantStatusRevoked || revoked.RevokedBy != "admin-sub" || revoked.RevokedAt == "" {
		t.Fatalf("revoked = %+v", revoked)
	}
	if gs.Authorize("l1", "c1") {
		t.Fatalf("revoked grant still authorizes")
	}
	if _, err := gs.Revoke(g1.ID, "admin-sub"); !errors.Is(err, ErrGrantAlreadyRevoked) {
		t.Fatalf("double revoke err = %v, want ErrGrantAlreadyRevoked", err)
	}
	if _, err := gs.Revoke("grant-missing", "admin-sub"); !errors.Is(err, ErrGrantNotFound) {
		t.Fatalf("missing revoke err = %v, want ErrGrantNotFound", err)
	}
	// 收回后再次授予生成新记录。
	g2, err := gs.Create(&domain.ClassAdminGrant{ClassID: "c1", LearnerID: "l1", GrantedBy: "admin-sub"})
	if err != nil {
		t.Fatalf("regrant: %v", err)
	}
	if g2.ID == g1.ID {
		t.Fatalf("regrant should create new record")
	}
	if got := len(gs.ActiveByLearner("l1")); got != 1 {
		t.Fatalf("active grants for l1 = %d, want 1", got)
	}
	if got := len(gs.ListByClass("c1")); got != 3 {
		t.Fatalf("all records for c1 = %d, want 3 (含已收回)", got)
	}
}

func TestConvertLegacyMemberships(t *testing.T) {
	raw := []byte(`{"data":{
	  "mem-1":{"id":"mem-1","class_id":"c1","learner_id":"l1","role":"monitor","status":"active","appointed_by":"admin-sub","created_at":"2026-01-01T00:00:00Z"},
	  "mem-2":{"id":"mem-2","class_id":"c1","learner_id":"l2","role":"member","status":"active"},
	  "mem-3":{"id":"mem-3","class_id":"c1","learner_id":"l3","role":"admin","status":"ended"}
	}}`)
	gs := NewGrantStore()
	n, err := ConvertLegacyMemberships(gs, raw)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if n != 1 {
		t.Fatalf("converted = %d, want 1（仅当前在任管理角色）", n)
	}
	if !gs.Authorize("l1", "c1") {
		t.Fatalf("l1 should be active admin after conversion")
	}
	if gs.Authorize("l2", "c1") || gs.Authorize("l3", "c1") {
		t.Fatalf("non-manager or ended membership must not be converted")
	}
	// 幂等：再转换一次不新建。
	if n, _ := ConvertLegacyMemberships(gs, raw); n != 0 {
		t.Fatalf("second convert = %d, want 0", n)
	}
}
