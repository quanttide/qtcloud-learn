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
	artifactStore := store.NewLearnArtifactStore(snap)
	grantStore := store.NewGrantStore(snap)
	if persister != nil {
		// 上一代 membership.json 当前在任的管理角色一次性转为班级管理员授权；旧成员记录不再读。
		if raw, err := persister.Load("membership.json"); err == nil && len(raw) > 0 {
			if _, err := store.ConvertLegacyMemberships(grantStore, raw); err != nil {
				panic(err)
			}
		}
	}
	assignmentStore := store.NewAssignmentStore(snap)
	submissionStore := store.NewSubmissionStore(snap)
	exceptionStore := store.NewExceptionStore(snap)
	examStore := store.NewExaminationStore(snap)
	examSubmissionStore := store.NewExamSubmissionStore(snap)
	examGradeStore := store.NewExamGradeStore(snap)
	entitlementStore := store.NewEntitlementStore(snap)
	graduationStore := store.NewGraduationStore(snap)

	if persister != nil {
		enrollmentStore.SetPersister(persister)
		_ = enrollmentStore.Load()
	}

	auth := identity.New(authBaseURL())

	learnerh := handler.NewLearnerHandler(learnerStore, enrollmentStore, artifactStore, auth)
	classh := handler.NewClassHandler(classStore, enrollmentStore, artifactStore, auth)
	enrollh := handler.NewEnrollmentHandler(classStore, learnerStore, enrollmentStore, grantStore, auth)
	artifacth := handler.NewArtifactHandler(artifactStore, learnerStore, classStore, grantStore, auth)
	granth := handler.NewAdminGrantHandler(grantStore, classStore, learnerStore, auth)
	sharedh := handler.NewSharedHandler(classStore, enrollmentStore, artifactStore, learnerStore, assignmentStore, submissionStore, grantStore, auth)
	assignmenth := handler.NewAssignmentHandler(
		assignmentStore, submissionStore, exceptionStore, classStore, learnerStore, enrollmentStore, grantStore, auth)
	examh := handler.NewExamHandler(
		examStore, examSubmissionStore, examGradeStore, entitlementStore,
		assignmentStore, classStore, learnerStore, enrollmentStore, grantStore, auth)
	progressh := handler.NewProgressHandler(
		classStore, enrollmentStore, learnerStore, assignmentStore, submissionStore,
		examStore, examSubmissionStore, grantStore, auth)
	graduationh := handler.NewGraduationHandler(classStore, learnerStore, graduationStore, grantStore, auth)

	mux := http.NewServeMux()

	// Class（班级）：读公开，写需管理员
	mux.HandleFunc("GET /classes", classh.List)
	mux.HandleFunc("POST /classes", classh.Create)
	mux.HandleFunc("GET /classes/{id}", classh.Get)
	mux.HandleFunc("PUT /classes/{id}", classh.Update)
	mux.HandleFunc("PATCH /classes/{id}", classh.Update)
	mux.HandleFunc("DELETE /classes/{id}", classh.Delete)

	// Class admin grants（班级管理员授权）：读/授予/收回仅平台管理员，当前账号的有效授权自助读。
	mux.HandleFunc("GET /classes/{id}/admins", granth.ListByClass)
	mux.HandleFunc("POST /classes/{id}/admins", granth.Create)
	mux.HandleFunc("POST /admins/{id}/revoke", granth.Revoke)
	mux.HandleFunc("GET /me/admin-classes", granth.Me)

	// Assignments / submissions（作业循环 + 名单核对）：平台管理员或本班有效班级管理员授权。
	mux.HandleFunc("GET /classes/{id}/assignments", assignmenth.ListByClass)
	mux.HandleFunc("POST /classes/{id}/assignments", assignmenth.Create)
	mux.HandleFunc("GET /assignments/{id}", assignmenth.Get)
	mux.HandleFunc("PUT /assignments/{id}", assignmenth.Update)
	mux.HandleFunc("PATCH /assignments/{id}", assignmenth.Update)
	mux.HandleFunc("GET /assignments/{id}/reconcile", assignmenth.Reconcile)
	mux.HandleFunc("GET /assignments/{id}/exceptions", assignmenth.ListExceptions)
	mux.HandleFunc("POST /assignments/{id}/exceptions/{learnerId}/handle", assignmenth.HandleException)
	mux.HandleFunc("GET /assignments/{id}/submissions", assignmenth.ListSubmissions)
	mux.HandleFunc("POST /assignments/{id}/submissions", assignmenth.CreateSubmission)
	mux.HandleFunc("POST /admin/assignments/{id}/submissions", assignmenth.AdminCreateSubmission)
	mux.HandleFunc("GET /me/submissions", assignmenth.MySubmissions)

	// 考试：考试对象、四步提交、逐条判定、资格。
	mux.HandleFunc("POST /exams", examh.CreateExam)
	mux.HandleFunc("GET /exams", examh.ListExams)
	mux.HandleFunc("GET /exams/{id}", examh.GetExam)
	mux.HandleFunc("PUT /exams/{id}", examh.UpdateExam)
	mux.HandleFunc("PATCH /exams/{id}", examh.UpdateExam)
	mux.HandleFunc("GET /exams/{id}/submissions", examh.ListExamSubmissions)
	mux.HandleFunc("POST /exams/{id}/submissions", examh.CreateExamSubmission)
	mux.HandleFunc("GET /exams/{id}/grades", examh.ListExamGrades)
	mux.HandleFunc("POST /exams/{id}/grades", examh.CreateExamGrade)
	mux.HandleFunc("GET /learners/{learnerSlug}/entitlements", examh.ListLearnerEntitlements)
	mux.HandleFunc("GET /learners/{learnerSlug}/entitlements/history", examh.ListLearnerEntitlementHistory)
	mux.HandleFunc("GET /entitlements", examh.ListEntitlements)
	mux.HandleFunc("POST /entitlements/{id}/revoke", examh.RevokeEntitlement)

	// 本班共享资源（作品与学员公开档案）：本班学籍成员、本班有效班级管理员与平台管理员可读。
	mux.HandleFunc("GET /classes/{id}/shared", sharedh.ByClass)

	// 班级进度（练习计数 + 考试状态单列）与结业记录。
	mux.HandleFunc("GET /classes/{id}/progress", progressh.ByClass)
	mux.HandleFunc("POST /classes/{id}/graduations", graduationh.Create)
	mux.HandleFunc("GET /classes/{id}/graduations", graduationh.List)

	mux.HandleFunc("GET /classes/{id}/enrollments", enrollh.ListByClass)
	mux.HandleFunc("POST /classes/{id}/enrollments", enrollh.SelfEnroll)
	mux.HandleFunc("GET /enrollments", enrollh.List)
	mux.HandleFunc("POST /admin/enrollments", enrollh.AdminImport)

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
