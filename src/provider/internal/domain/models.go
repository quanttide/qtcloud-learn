// Package domain 定义量潮学习云的领域模型。
//
// 模型对齐《量潮学习管理标准》（quanttide-learn/docs/specification/index.md），
// 单一事实源为 quanttide-learn-toolkit，本包只做 type alias，避免跨仓复制模型。
package domain

import toolkit "github.com/quanttide/quanttide-learn-toolkit/packages/go/pkg"

type ClassStatus = toolkit.ClassStatus

const (
	ClassStatusRecruiting = toolkit.ClassStatusRecruiting
	ClassStatusRunning    = toolkit.ClassStatusRunning
	ClassStatusClosed     = toolkit.ClassStatusClosed
)

// Class 是 provider 本地模型：只保留班级自身字段，不含课程外键与展示投影
// （课程内容归课程云，展示投影归 Lite 的公开页；不再保存 signup / note / sections）。
type Class struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Status    ClassStatus `json:"status"`
	Term      string      `json:"term,omitempty"`
	Phase     string      `json:"phase,omitempty"`
	Start     string      `json:"start,omitempty"`
	Quota     string      `json:"quota,omitempty"`
	Window    string      `json:"window,omitempty"`
	Apply     string      `json:"apply,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
}

// Learner 是 provider 本地扩展类型：保留 toolkit 核心字段并增加公开 URL slug。
// 核心字段集由 models_test.go 与 toolkit 对照锁定，避免静默漂移。
type Learner struct {
	ID     string `json:"id"`
	UserID string `json:"user_id,omitempty"`
	Name   string `json:"name,omitempty"`
	Badge  string `json:"badge,omitempty"`
	Bio    string `json:"bio,omitempty"`
	Note   string `json:"note,omitempty"`
	Slug   string `json:"slug,omitempty"`
}

// LearnArtifact 是 provider 本地扩展类型：保留 toolkit 核心字段并增加作品托管坐标。
// 核心字段集由 models_test.go 与 toolkit 对照锁定；托管字段全部可选，旧快照零值兼容。
type LearnArtifact struct {
	ID           string   `json:"id"`
	LearnerID    string   `json:"learner_id"`
	ClassID      string   `json:"class_id"`
	AssignmentID string   `json:"assignment_id,omitempty"`
	ClassName    string   `json:"class_name,omitempty"`
	Title        string   `json:"title"`
	Note         string   `json:"note"`
	State        string   `json:"state"`
	URL          string   `json:"url"`
	Action       string   `json:"action,omitempty"`
	ArtifactRefs []string `json:"artifact_refs,omitempty"`

	Slug          string `json:"slug,omitempty"`
	HostedURL     string `json:"hosted_url,omitempty"`
	SourceURL     string `json:"source_url,omitempty"`
	SnapshotAt    string `json:"snapshot_at,omitempty"`
	Version       string `json:"version,omitempty"`
	LinkStatus    string `json:"link_status,omitempty"`
	LastCheckedAt string `json:"last_checked_at,omitempty"`
	CheckDetail   string `json:"check_detail,omitempty"`
	ProposalRef   string `json:"proposal_ref,omitempty"`
	PublishRef    string `json:"publish_ref,omitempty"`
	ContentKind   string `json:"content_kind,omitempty"`
	EntryPath     string `json:"entry_path,omitempty"`
	// ContentCheck 是最近一次 check-content 的结论（ok / missing_entry / missing_dependency / unreadable + 明细）；
	// 可选、零值兼容，不进入匿名公开投影。
	ContentCheck string `json:"content_check,omitempty"`
}
