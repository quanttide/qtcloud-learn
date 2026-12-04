package domain

// Artifact 产出物（预留）：学员的真实产出，含链接与状态。
//
// 按《学习管理档案设计》落地路径「provider 新增 artifact 实体」先在 provider 定义契约；
// toolkit 尚无该类型，回流 quanttide-learn-toolkit 后再改为 type alias（本包其余模型均是 alias）。
//
// 字段对齐 lite 作品卡（src/lite/src/learners.ts 的 Work）：title / note / state / url / action
// 同名同义，learner_id 供按作者分组；state 取值与 lite 一致：
// 已完成 / 进行中 / 已同步 / 已收录 / 已封版 / 配套材料。
type Artifact struct {
	ID        string `json:"id"`
	LearnerID string `json:"learner_id"`
	Title     string `json:"title"`
	Note      string `json:"note"`
	State     string `json:"state"`
	URL       string `json:"url"`
	// Action 是卡片链接文案（如「打开作品 →」），缺省时前端用默认文案
	Action string `json:"action,omitempty"`
}
