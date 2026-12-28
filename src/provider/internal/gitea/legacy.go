package gitea

// legacyRepoByArtifactID 是 2026-12-28 将 17 件学员作品批量托管到
// quanttide-class 组织时固化的作品 id → 仓库名对照表（官方版
// learner-04-mengjinman-02 未纳入学生作品，故缺一条）。
// 仓库名不随作品 slug 自动推导，需维护者修订；新作品按
// quanttide-class/<learner-slug>-<work-slug> 命名并登记于此。
var legacyRepoByArtifactID = map[string]string{
	"learner-01-lijiehan-01": "lijiehan-chuzhou-street-stall-replica",
	"learner-01-lijiehan-02": "lijiehan-coffee-shop-random-events",
	"learner-01-lijiehan-03": "lijiehan-office-worker-game",
	"learner-01-lijiehan-04": "lijiehan-promo-trial-feedback",
	"learner-01-lijiehan-05": "lijiehan-shop-dashboard",
	"learner-01-lijiehan-06": "lijiehan-lianliankan-onet",
	"learner-01-lijiehan-07": "lijiehan-ai-coding-video",
	"learner-01-lijiehan-08": "lijiehan-learning-record",

	"learner-02-liuyueyun-01": "liuyueyun-chuanchuan-rework",
	"learner-02-liuyueyun-02": "liuyueyun-show-not-tell-comic",

	"learner-03-kza-01": "kza-chuzhou-night-stall",

	"learner-04-mengjinman-01": "mengjinman-yichuan-yanhuo",
	"learner-04-mengjinman-03": "mengjinman-guide-video",

	"learner-05-qinyuexin-01": "qinyuexin-comic-draft",
	"learner-05-qinyuexin-02": "qinyuexin-show-not-tell-comic",
	"learner-05-qinyuexin-03": "qinyuexin-show-not-tell-comic-v2",
}

// LegacyRepoForArtifact 返回指定作品 id 在课堂社区组织中的仓库名。
func LegacyRepoForArtifact(artifactID string) (string, bool) {
	repo, ok := legacyRepoByArtifactID[artifactID]
	return repo, ok
}
