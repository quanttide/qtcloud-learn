package domain

// 班级管理员授权状态。
const (
	GrantStatusActive  = "active"
	GrantStatusRevoked = "revoked"
)

// ClassAdminGrant 是平台管理员对某位学习者某个班级的班级管理员授权。
// 同一班可有多名有效管理员；收回后再次授予生成新的授权记录。
type ClassAdminGrant struct {
	ID        string `json:"id"`
	ClassID   string `json:"class_id"`
	LearnerID string `json:"learner_id"`
	GrantedBy string `json:"granted_by,omitempty"`
	GrantedAt string `json:"granted_at,omitempty"`
	RevokedBy string `json:"revoked_by,omitempty"`
	RevokedAt string `json:"revoked_at,omitempty"`
	Status    string `json:"status"`
}

// IsActive 判断授权当前有效。
func (g ClassAdminGrant) IsActive() bool { return g.Status == GrantStatusActive }
