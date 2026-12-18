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
// Class / Enrollment / Learner / LearnArtifact 为核心模型，旧 Learner × Task → Completion 与 Schedule/Task 冻结。
// 持久化：
//   - OSS_BUCKET 非空 → OSS 对象存储（生产 FC：实例盘不持久，跨实例/发版不丢）
//   - 否则 DATA_DIR 非空 → 本地 JSON 文件（dev/测试）
//   - 都为空 → 纯内存（测试默认）
func newRouter() *http.ServeMux {
	var persister store.Persister
	if bucket := os.Getenv("OSS_BUCKET"); bucket != "" {
		var err error
		persister, err = store.NewOSSPersister(
			bucket,
			os.Getenv("OSS_ENDPOINT"),
			os.Getenv("OSS_KEY_PREFIX"),
			os.Getenv("ALIYUN_ACCESS_KEY_ID"),
			os.Getenv("ALIYUN_ACCESS_KEY_SECRET"),
		)
		if err != nil {
			panic(err)
		}
	} else if dataDir := os.Getenv("DATA_DIR"); dataDir != "" {
		persister = store.NewFilePersister(dataDir)
	}

	learnerStore := store.NewLearnerStore()
	classStore := store.NewClassStore()
	enrollmentStore := store.NewEnrollmentStore()
	artifactStore := store.NewLearnArtifactStore()
	completionStore := store.NewCompletionStore()
	scheduleStore := store.NewScheduleStore()
	taskStore := store.NewTaskStore()

	if persister != nil {
		learnerStore.BaseStore.SetPersister(persister)
		_ = learnerStore.BaseStore.Load("lea.json")
		classStore.BaseStore.SetPersister(persister)
		_ = classStore.BaseStore.Load("class.json")
		enrollmentStore.SetPersister(persister)
		_ = enrollmentStore.Load()
		artifactStore.BaseStore.SetPersister(persister)
		_ = artifactStore.BaseStore.Load("artifact.json")
		completionStore.BaseStore.SetPersister(persister)
		_ = completionStore.BaseStore.Load("com.json")
		scheduleStore.BaseStore.SetPersister(persister)
		_ = scheduleStore.BaseStore.Load("schedule.json")
		taskStore.BaseStore.SetPersister(persister)
		_ = taskStore.BaseStore.Load("task.json")
	}

	auth := identity.New(authBaseURL())

	learnerh := handler.NewLearnerHandler(learnerStore)
	classh := handler.NewClassHandler(classStore, auth)
	enrollh := handler.NewEnrollmentHandler(classStore, learnerStore, enrollmentStore, auth)
	artifacth := handler.NewArtifactHandler(artifactStore)
	comh := handler.NewCompletionHandler(completionStore)
	scheduleh := handler.NewScheduleHandler(scheduleStore)
	taskh := handler.NewTaskHandler(taskStore)

	mux := http.NewServeMux()

	// Class（班级）：读公开，写需管理员
	mux.HandleFunc("GET /classes", classh.List)
	mux.HandleFunc("POST /classes", classh.Create)
	mux.HandleFunc("GET /classes/{id}", classh.Get)
	mux.HandleFunc("PUT /classes/{id}", classh.Update)
	mux.HandleFunc("DELETE /classes/{id}", classh.Delete)

	// Enrollment（报名）：学员报名自己；管理员查看名单与计数、导入既有报名
	mux.HandleFunc("POST /classes/{id}/enrollments", enrollh.Enroll)
	mux.HandleFunc("GET /enrollments", enrollh.List)
	mux.HandleFunc("POST /admin/enrollments", enrollh.AdminImport)

	// Learner（学习者）
	mux.HandleFunc("GET /learners", learnerh.List)
	mux.HandleFunc("POST /learners", learnerh.Create)
	mux.HandleFunc("GET /learners/{id}", learnerh.Get)
	mux.HandleFunc("PUT /learners/{id}", learnerh.Update)
	mux.HandleFunc("DELETE /learners/{id}", learnerh.Delete)

	// Completion（完成记录，冻结）
	mux.HandleFunc("GET /completions", comh.List)
	mux.HandleFunc("POST /completions", comh.Create)
	mux.HandleFunc("GET /completions/{id}", comh.Get)
	mux.HandleFunc("PUT /completions/{id}", comh.Update)
	mux.HandleFunc("DELETE /completions/{id}", comh.Delete)

	// Schedule（训练营/学习路径，冻结）
	mux.HandleFunc("GET /schedules", scheduleh.List)
	mux.HandleFunc("POST /schedules", scheduleh.Create)
	mux.HandleFunc("GET /schedules/{id}", scheduleh.Get)
	mux.HandleFunc("PUT /schedules/{id}", scheduleh.Update)
	mux.HandleFunc("DELETE /schedules/{id}", scheduleh.Delete)

	// Task（任务，冻结）
	mux.HandleFunc("GET /tasks", taskh.List)
	mux.HandleFunc("POST /tasks", taskh.Create)
	mux.HandleFunc("GET /tasks/{id}", taskh.Get)
	mux.HandleFunc("PUT /tasks/{id}", taskh.Update)
	mux.HandleFunc("DELETE /tasks/{id}", taskh.Delete)

	// Artifact（学生作品，公开只读；写入面在作品数据接入时再定）
	mux.HandleFunc("GET /artifacts", artifacth.List)

	// Health
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok\n"))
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
