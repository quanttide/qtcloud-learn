package main

import (
	"net/http"
	"os"

	"github.com/quanttide/qtcloud-learn-provider/internal/handler"
	"github.com/quanttide/qtcloud-learn-provider/internal/store"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// newRouter 创建并配置所有路由，可单独测试。
// API 无版本前缀（资源直挂根路径），对齐《量潮学习管理标准》（docs/specification）：
// Class / Enrollment / Learner / LearnArtifact 为核心模型。
// 持久化：
//   - OSS_BUCKET 非空 → OSS 对象存储（生产 FC：实例盘不持久，跨实例/发版不丢）
//   - 否则 DATA_DIR 非空 → 本地 JSON 文件（dev/测试）
//   - 都为空 → 纯内存（测试默认）
func newRouter() *http.ServeMux {
	persister, err := store.NewPersisterFromEnv()
	if err != nil {
		panic(err)
	}

	snap := store.NewSnapshotStorage(persister)
	learnerStore := store.NewLearnerStore(snap)
	classStore := store.NewClassStore(snap)
	enrollmentStore := store.NewEnrollmentStore()
	progressStore := store.NewProgressStore(snap)
	artifactStore := store.NewLearnArtifactStore(snap)
	membershipStore := store.NewMembershipStore(snap)
	assignmentStore := store.NewAssignmentStore(snap)
	submissionStore := store.NewSubmissionStore(snap)
	exceptionStore := store.NewExceptionStore(snap)

	if persister != nil {
		enrollmentStore.SetPersister(persister)
		_ = enrollmentStore.Load()
	}

	auth := identity.New(authBaseURL())

	learnerh := handler.NewLearnerHandler(learnerStore, enrollmentStore, artifactStore, auth)
	classh := handler.NewClassHandler(classStore, enrollmentStore, artifactStore, auth)
	enrollh := handler.NewEnrollmentHandler(classStore, learnerStore, enrollmentStore, progressStore, membershipStore, auth)
	artifacth := handler.NewArtifactHandler(artifactStore, learnerStore, classStore, auth)
	membershiph := handler.NewMembershipHandler(membershipStore, classStore, learnerStore, auth)
	assignmenth := handler.NewAssignmentHandler(
		assignmentStore, submissionStore, exceptionStore, classStore, learnerStore, enrollmentStore, membershiph, auth)

	mux := http.NewServeMux()

	// Class（班级）：读公开，写需管理员
	mux.HandleFunc("GET /classes", classh.List)
	mux.HandleFunc("POST /classes", classh.Create)
	mux.HandleFunc("GET /classes/{id}", classh.Get)
	mux.HandleFunc("PUT /classes/{id}", classh.Update)
	mux.HandleFunc("PATCH /classes/{id}", classh.Update)
	mux.HandleFunc("DELETE /classes/{id}", classh.Delete)

	// Class memberships（班级角色/任期）：名单本班可见，任命/改角色需管理员。
	mux.HandleFunc("GET /classes/{id}/memberships", membershiph.ListByClass)
	mux.HandleFunc("POST /classes/{id}/memberships", membershiph.Create)
	mux.HandleFunc("PATCH /memberships/{id}", membershiph.Update)
	// FC HTTP 触发器拦截 PATCH 方法，提供 POST 动作别名供 Studio 经 FC 直连调用。
	mux.HandleFunc("POST /memberships/{id}/update", membershiph.Update)
	mux.HandleFunc("GET /me/memberships", membershiph.Me)

	// Assignments / submissions（作业循环 + 名单核对）：班委按班级动作域授权。
	mux.HandleFunc("GET /classes/{id}/assignments", assignmenth.ListByClass)
	mux.HandleFunc("POST /classes/{id}/assignments", assignmenth.Create)
	mux.HandleFunc("GET /assignments/{id}", assignmenth.Get)
	mux.HandleFunc("GET /assignments/{id}/reconcile", assignmenth.Reconcile)
	mux.HandleFunc("GET /assignments/{id}/exceptions", assignmenth.ListExceptions)
	mux.HandleFunc("POST /assignments/{id}/exceptions/{learnerId}/handle", assignmenth.HandleException)
	mux.HandleFunc("GET /assignments/{id}/submissions", assignmenth.ListSubmissions)
	mux.HandleFunc("POST /assignments/{id}/submissions", assignmenth.CreateSubmission)
	mux.HandleFunc("PATCH /submissions/{id}/review", assignmenth.ReviewSubmission)
	// FC 拦截 PATCH：POST 别名承担评审动作。
	mux.HandleFunc("POST /submissions/{id}/review", assignmenth.ReviewSubmission)
	mux.HandleFunc("GET /me/submissions", assignmenth.MySubmissions)

	// Enrollment（报名）：学员报名自己；管理员查看名单与计数、导入既有报名
	mux.HandleFunc("POST /classes/{id}/enrollments", enrollh.Enroll)
	mux.HandleFunc("GET /classes/{id}/enrollments", enrollh.ListByClass)
	mux.HandleFunc("GET /enrollments", enrollh.List)
	mux.HandleFunc("POST /admin/enrollments", enrollh.AdminImport)

	// Progress（课时完成度）：仅报名本人可读写自己的报名（{class_id}:{learner_id}）
	mux.HandleFunc("POST /enrollments/{enrollmentId}/progress", enrollh.RecordProgress)
	mux.HandleFunc("GET /enrollments/{enrollmentId}/progress", enrollh.LessonProgress)

	// Learner（学习者）：读公开，写需管理员
	mux.HandleFunc("GET /learners", learnerh.List)
	mux.HandleFunc("POST /learners", learnerh.Create)
	mux.HandleFunc("GET /learners/{id}", learnerh.Get)
	mux.HandleFunc("PUT /learners/{id}", learnerh.Update)
	mux.HandleFunc("PATCH /learners/{id}", learnerh.Update)
	mux.HandleFunc("DELETE /learners/{id}", learnerh.Delete)

	// 学生作品与两级作品档案：读公开，写需管理员
	mux.HandleFunc("GET /learners/{learnerSlug}/portfolios/{workSlug}", artifacth.Portfolio)
	mux.HandleFunc("GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}", artifacth.Content)
	mux.HandleFunc("HEAD /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}", artifacth.Content)
	mux.HandleFunc("GET /portfolios", artifacth.ListPortfolios)
	mux.HandleFunc("GET /artifacts", artifacth.List)
	mux.HandleFunc("POST /artifacts", artifacth.Create)
	mux.HandleFunc("GET /artifacts/{id}", artifacth.Get)
	mux.HandleFunc("PUT /artifacts/{id}", artifacth.Update)
	mux.HandleFunc("PATCH /artifacts/{id}", artifacth.Update)
	mux.HandleFunc("DELETE /artifacts/{id}", artifacth.Delete)

	// 作品托管管理员动作与台账
	mux.HandleFunc("POST /admin/artifacts/{id}/archive", artifacth.Archive)
	mux.HandleFunc("POST /admin/artifacts/check-links", artifacth.CheckLinks)
	mux.HandleFunc("POST /admin/artifacts/check-content", artifacth.CheckContent)
	mux.HandleFunc("GET /admin/artifacts/health", artifacth.Health)

	// Gitea 只读接入与作品对齐（管理员）
	mux.HandleFunc("GET /admin/artifacts/gitea/health", artifacth.GiteaHealth)
	mux.HandleFunc("POST /admin/artifacts/align-gitea", artifacth.AlignGitea)

	// 健康检查
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	return mux
}

// authBaseURL 身份云基址：由 API 网关基址派生，默认与其余业务仓一致的网关。
func authBaseURL() string {
	base := os.Getenv("QTCLOUD_LEARN_API_BASE_URL")
	if base == "" {
		base = "https://api.quanttide.com"
	}
	return identity.AuthBaseURL(base)
}
