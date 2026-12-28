package domain

import "strings"

// LegacyLearnerSlug 从存量学习者 id（如 learner-01-lijiehan）派生公开 URL slug（lijiehan）。
// 只有带 learner-<序号>- 前缀的 id 才会派生；lea-<n> 没有可派生的 slug。
func LegacyLearnerSlug(id string) string {
	if !strings.HasPrefix(id, "learner-") {
		return ""
	}
	rest := strings.TrimPrefix(id, "learner-")
	idx := strings.IndexByte(rest, '-')
	if idx < 0 || idx == len(rest)-1 {
		return ""
	}
	return rest[idx+1:]
}

// EffectiveSlug 返回学习者对外使用的 slug：显式 slug 优先，否则从存量 id 派生。
func (l *Learner) EffectiveSlug() string {
	if l == nil {
		return ""
	}
	if slug := strings.TrimSpace(l.Slug); slug != "" {
		return slug
	}
	return LegacyLearnerSlug(l.ID)
}
