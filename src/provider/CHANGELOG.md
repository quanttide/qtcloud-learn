# CHANGELOG

## [0.2.0-beta.7] - 2027-01-01

### Changed

- 取消期次，滚动招生：删除 `Class.term` 字段与 `GET /classes?term=` 过滤及校验，保留 `phase`（`teaching` / `closed` / `archived`）与 `?phase=` 过滤；`GET /classes` 不再返回 `term`，建班或更新传入 `term` 按未定义字段返回 400 `invalid_body`。

## [0.2.0-beta.6] - 2027-01-01

### Added

- 班级期次与归档：`Class` 增 `term`（期次）与 `phase`（`teaching` 教学中 / `closed` 已结业 / `archived` 已归档，非法值 400）；`GET /classes` 支持 `?term=&phase=` 过滤；`phase=archived` 后作业、提交、考试与结业等写操作返回 409 `class_archived`，读不受影响。
- 学籍来源与状态：`Enrollment` 增 `source`（`课堂报名` / `招聘应试` / `管理导入`）与 `status`（`学习中` / `备考` / `候选` / `已结业`，未知值 400）；登录报名写 `课堂报名`，管理员导入默认 `管理导入`；`GET /classes/{id}/enrollments` 支持 `?status=` 过滤（缺省返回全部）；入班只认登录身份，匿名报名与匿名导入均 401。
- 进度口径：新增 `GET /classes/{id}/progress`，按 learner 给出练习类作业应交/已交数与最近提交时间；考试类作业不计入练习进度，单独给出考试状态（`exam_id` 与最近提交 `latest_step`，无则空）。
- 结业单列：新增 `graduations` 集合与 `POST/GET /classes/{id}/graduations`（管理员；body `learner_id`、`conclusion` 通过/不通过、`note`），与 `Entitlement` 分开存，结业不自动改资格。

## [0.2.0-beta.5] - 2027-01-01

### Added

- 资格追加式历史与撤回：`Entitlement` 读取改为从只追加的 `entitlement_events` 账本派生当前有效一条（事件 `grant` / `supersede` / `expire` / `revoke`，带 `learner_id`、`course_id`、`exam_id`、`course_version`、`kind`、`conclusion`、`at`、`by`、`reason`）；同 learner 同课程再次通过写 `supersede`（旧一条）+ `grant`（新一条），课程版本变更写 `expire`；新增 `GET /learners/{learnerSlug}/entitlements/history?course=` 与 `POST /entitlements/{id}/revoke`（管理员鉴权、`reason` 必填）。既有 `GET /learners/{learnerSlug}/entitlements` 与 `GET /entitlements?course=` 形状不变，只返回当前有效一条。
- 同轮次并发保护：`POST /exams/{id}/submissions` 对同一 exam + learner + step 的轮次检查与写入串行化，保证轮次严格单调、不出现重复 round；并发两次提交一次 201、一次 409 `exam_attempts_exhausted`。
- 考试最小闭环服务端第一段：`Assignment` 增 `type`（`练习` / `考试`，缺省练习，创建/更新可改，非法值 400）；新增考试对象 `Examination`（`POST/GET /exams`、`GET/PUT/PATCH /exams/{id}`，校验班级存在、`lesson_ids` 非空、窗口合法）；四步提交 `ExamSubmission`（`GET/POST /exams/{id}/submissions`，提案/中期/交付/复盘按轮次留档不覆盖，受窗口与 `attempts_limit` 限制）；逐条判定 `ExamGrade`（`GET/POST /exams/{id}/grades`，checks + conclusion，改判追加 history）；资格 `Entitlement` 由通过结论派生、同课程重考覆盖、课程版本变更标过期（`GET /learners/{learnerSlug}/entitlements`、`GET /entitlements?course=`）。

## [0.2.0-beta.4] - 2026-12-31（预发布）

### Added

- 新增本人报名端点 `POST /classes/{id}/enrollments`：登录即报名入班，身份只取令牌里的账号标识与用户名，请求体只收空 JSON `{}`；首次报名建档学习者并记学籍返回 201，重复报名返回 200 幂等；非招生班 409 `class_not_open_for_enrollment`、未知班 404 `class_not_found`、带未定义字段 400 `invalid_body`、匿名 401。

### 发布记录（2026-12-31）

- tag `provider/v0.2.0-beta.4`；`gofmt -l .` 无输出、`go vet ./...` 干净、`go test ./... -count=1` 全绿；Deploy Provider run `52949136552` success（Build & Push Image、Terraform Apply）。
- 线上回读：公网匿名 `POST /classes/vibe-coding/enrollments` 401（网关已登记，路由已通）；带真令牌打未知班 `probe-nonexistent-class` 回 404 `class_not_found`（首次请求因容器冷启动身份云校验超时回 502 `auth_upstream_unavailable`，重试一次即 404）；真实招生班的首次报名改由 tests 端到端测试模拟（本地真栈 `tests/test_provider_loop.py::test_self_enroll_recruiting_class_end_to_end`，不往线上写数据）。

## [0.2.0-beta.3] - 2026-12-30（预发布）

### Fixed

- 本班班级管理员更新本班作品不再被拒：`PUT` / `PATCH /artifacts/{id}` 对平台管理员照旧放行，对本班被授权的班级管理员也放行（用于在 Studio 把作品关联到作业或解除关联）；仍拒绝把作品改到别班、拒绝改动别班作品；建档与删除仍只归平台管理员。由 tests scope Studio 浏览器验收（`tests/test_studio_browser.py`）发现：班级管理员点「关联到本作业」时收到 403。
- `ArtifactHandler` 增 `Grants` 依赖（`NewArtifactHandler` 签名多一个参数），单测补班级管理员更新作品的权限用例。

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-beta.3`；`gofmt -l .` 无输出、`go vet ./...` 干净、`go test ./... -count=1` 全绿。

## [0.2.0-beta.2] - 2026-12-30（预发布）

### Removed

- 提交记录不再返回上一代评审字段 `review_state` / `review_note`（`domain.Submission` 移除这两个字段）；同时清掉上一代遗留的未用错误码（`course_required`、`lesson_slug_required`、`invalid_progress_status`、`progress_not_saved`、`invalid_review_state`）。
- 由 tests scope `v0.2.0-alpha.2` 的「旧契约退出」用例发现并锁定：上一代字段在 alpha.2 只删了端点、没删字段。

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-beta.2`；`gofmt -l .` 无输出、`go vet ./...` 干净、`go test ./... -count=1` 全绿。

## [0.2.0-beta.1] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-beta.1`，本批为内部管理验收，无接口改动（版本字段推进到 `0.2.0-beta.1`）。
- 验收以 CLI 真实接入为准：`bash tests/accept-provider.sh`（CLI commit `59e20a9`）起身份替身与本地真实 provider，走完整轮闭环并输出 ACCEPT OK —— 建班、导入学籍、授予班级管理员、我的被授权班级、布置作业、学员本人提交（学员 token 调 provider，source=self）、管理员补录（source=admin）、名单、核对（已交 2 / 未交 1 / 名单外 0）、例外列表与处理（waived 留痕）、作品创建并关联作业、本班共享资源（作品、学员档案、班级进度 submitted_count=2 / roster_count=3）、收回授权后再布置作业退出码 4、匿名读共享资源退出码 3、跨班读共享资源退出码 4、旧 `/memberships` 404。
- 线上只读回读：`/healthz`=200、`GET /classes`=200、`GET /classes/{id}/shared` 匿名 401；公开数据提交数仍为 0，未在线上写入任何数据。

## [0.2.0-alpha.4] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-alpha.4`（commit `d94e134`），Deploy Provider run `52733642563` success（Build & Push Image、Terraform Apply）。
- 线上回读：`/healthz`=200；`GET /classes/{id}/shared` 经网关匿名 401（路由已通，进度随同共享资源返回）。

### Added

- 本班共享资源新增 `progress`：本班每件作业的已交学员（`learner_id` 与姓名）与计数（`submitted_count` / `roster_count`），由作业与本班提交事实推出；同一学员多次提交只算一次，管理员补录也计为已交；不含提交链接、备注、来源与处理记录。班级进度由此定义，不再新造「进度」实体。

## [0.2.0-alpha.3] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-alpha.3`（commit `6968f87`），Deploy Provider run `52732341553` success（Build & Push Image、Terraform Apply）。
- 线上回读：`/healthz`=200；`GET /classes/{id}/shared` 与 `GET /me/submissions` 经公网网关匿名 401（路由已通）；网关登记见 `quanttide-platform` commit `38cba51`。

### Added

- 新增本班共享资源读取 `GET /classes/{id}/shared`：本班学籍成员、本班有效班级管理员与平台管理员可读本班学员作品（公开投影）与学员公开档案（公开学员卡）；非本班 403 `class_forbidden`，匿名 401，班级不存在 404；提交记录与内部字段不在共享范围。

### Changed

- 登录身份与学习者的对应保留在 `Learner.user_id`（身份云 `sub`，非空唯一），不依赖 qtclass 的关系契约；学员本人记录继续用 `GET /me/submissions` 与 `GET /enrollments`。

## [0.2.0-alpha.2] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-alpha.2`（commit `717860a`），Deploy Provider run `52729924603` success（Build & Push Image、Terraform Apply）。
- 线上回读：`/healthz`=200；`GET /classes`=200 且响应不再含 `course` 与展示投影字段；提交评审、课时完成度、自助登记学籍、旧 `/memberships` 经公网网关均 404；新授权路由与补录路由匿名 401。

### Removed

- 提交评审端点 `PATCH /submissions/{id}/review` 与 `POST /submissions/{id}/review` 退出，提交模型去掉 `review_state` / `review_note`。
- 课时完成度端点 `GET/POST /enrollments/{enrollmentId}/progress` 退出，相关 store 与 handler 删除。
- 自助登记学籍端点 `POST /classes/{id}/enrollments` 退出，学籍由管理员名单方式维护。
- 班级模型去掉 `course` 外键与 `signup` / `note` / `sections` 展示投影字段；新建班级不再要求 `course`，传入这些字段按未定义字段拒绝。
- 移除上一代学员自助提交与旧本人页面数据路径相关代码。

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `provider/v0.2.0-alpha.1`（commit `1648e3f`），Deploy Provider run `52723824553` success（Build & Push Image、Terraform Apply）。
- 线上回读：`/healthz`=200、`GET /classes`=200、旧 `GET /memberships`=404；新授权与补录路由在公网网关尚未登记，返回 404，待 `categories/quanttide-platform` 网关登记后回读新路径（仓内 `go test ./... -count=1` 全绿覆盖新端点）。

### Changed

- 以班级管理员授权（`ClassAdminGrant`）取代上一代 `ClassMembership` 角色/任期模型，新增 `GET/POST /classes/{id}/admins`、`POST /admins/{id}/revoke`、`GET /me/admin-classes`；删除 `/memberships`、`/me/memberships` 及其存储。
- 新增管理员补录提交 `POST /admin/assignments/{id}/submissions`（仅平台管理员或本班有效班级管理员，目标须在本班学籍内，记录来源=admin、操作人与时间）；`POST /assignments/{id}/submissions` 收为学员本人提交并写入 `source=self`。
- 提交模型增加 `source` / `recorded_by` / `recorded_by_name` 字段。
- 启动时把旧 `membership.json` 中当前在任的管理角色（含历史管理角色）一次性转为授权记录；旧成员角色行不转，已存在有效授权不重复创建。

## [0.1.4] - 2026-12-29（正式版）

### 发布记录（2026-12-29）

- tag `provider/v0.1.4`（commit `7911273`），Deploy Provider run `52554675708` success；线上 `/healthz=ok`。
- 回读：`GET /classes/production-internship/assignments` 与 `GET /assignments/asn-1/submissions` 经网关/FC 为 `[]`；公网 `/artifacts?assignment_id=asn-1`=5。


内部班级管理基线（汇总 0.1.4 预发布线；beta 明细保留在下方）：

- 学籍名单读取、按登录身份的学员提交过渡路径，以及 `GET /assignments/{id}/reconcile` 原生学籍对账（Enrollment 为唯一名单；不接收粘贴输入）。
- 例外记录与处理留痕：未交/未绑定账号/名单外；处理人/时间/结论/备注。
- 班级角色简化为学生/班级管理员（`admin` / `member`）；历史细角色保留兼容读取，v0.2.0 移除。
- `LearnArtifact.assignment_id` 与 `GET /artifacts?assignment_id=` 筛选；作品并入作业；不接课程云、不保存课时字段。
- 空列表端点统一返回 `[]`；公网网关透传 `assignment_id` 查询参数。
- 账号绑定与主数据关系归 qtclass provider；学习云不新增绑定入口。

## [0.1.4-beta.5] - 2026-12-29（预发布，阻塞修复）

### Fixed

- 空列表端点统一返回 JSON 数组 `[]` 而非 `null`：`GET /classes`、`GET /learners`、`GET /classes/{id}/assignments`、`GET /assignments/{id}/submissions`、`GET /classes/{id}/memberships` 等列表与空集合路径；修复 store 的 nil slice 并补 `TestEmptyListEndpointsReturnArrays`。
- 作品列表经公网网关的 `assignment_id` 筛选透传（平台 `deploy.sh` 补参并强制刷新；线上回读 `asn-1`=5、`asn-2`=1、`asn-8`=3）。
- 本批次不改变业务范围；该修复并入 `v0.1.4` 正式版。

### 发布记录（2026-12-29）

- tag `provider/v0.1.4-beta.5`（commit `06d7c43`），Deploy Provider run `52551844729` success；线上 `GET /classes/production-internship/assignments` 与 `GET /assignments/asn-1/submissions` 经 FC/网关回读均为 `[]`。

## [0.1.4-beta.4] - 2026-12-29（预发布）

### Added（作品关联作业）

- `LearnArtifact` 新增可选 `assignment_id` 字段；`GET /artifacts` 支持 `assignment_id` 查询参数并与其他筛选组合。
- 补充 store 过滤测试与 handler 测试，覆盖按作业筛选作品。
- 不关联课程云、不同步课时；课时—作业映射由上层量潮课堂负责。

### 发布记录（2026-12-29）

- tag `provider/v0.1.4-beta.4`（commit `f9d9580`），Deploy Provider run `52543701036` success；线上 `/healthz=ok`，`/artifacts?assignment_id=` 过滤已生效。
## [0.1.4-beta.3] - 2026-12-29（预发布）

### Changed（班级角色极简化）

- 班级内角色收敛为 **学生** 与 **班级管理员**；新增 `ClassRoleAdmin = "admin"`，新任命统一写 `admin`。
- 历史细角色（`monitor` / `vice_monitor` / `study_committee` / `committee` / `assistant`）保留枚举与数据兼容，鉴权时由 `IsManagerRole` 统一视为班级管理员，拥有本班作业、学籍核对、提交与例外处理权限。
- `representative` 与 `member` 保持非管理角色；细粒度 `Duty` 不再影响管理角色的实际授权，避免旧动作域组合造成权限歧义。
- 测试改为覆盖学生/管理员两类身份，以及历史班委角色无需迁移即可继续授权；`go test ./... -count=1` 全绿。

## [0.1.4-alpha.3] - 2026-12-29（预发布）

### Added（例外处理与留痕）

- 新增例外留痕模型 `ExceptionRecord` 与 `ExceptionStore`（快照集合，追加保存，可按作业查询、按处理时间排序）；记录操作者 `handled_by` / `handled_by_name`、时间 `handled_at`、结论 `resolution`、备注 `note`。
- 新增 `GET /assignments/{id}/exceptions`：按原生对账结果列出未交（`missing`）、未绑定账号（`unbound`）、名单外（`outside_roster`）三类例外及处理状态；匿名 401，非本班 `submission:review` 403。
- 新增 `POST /assignments/{id}/exceptions/{learnerId}/handle`：班委逐条处理（`confirmed` / `waived` / `noted` + 可选备注），追加留痕记录，列表取最新处理；非法结论 400、未知例外 404、未授权 401/403。
- 集成测试 `TestIntegration_ExceptionHandling` 覆盖三类例外、处理留痕与状态刷新、非法/未知/越权/匿名。
- `docs/api-references/provider.md` 增加例外列表与处理契约。
- 闸门：`gofmt -l .` 干净、`go vet ./...`、`go test ./... -count=1` 全绿。

### 发布记录（2026-12-29）

- tag `provider/v0.1.4-alpha.3`（commit `767da62`），Deploy Provider run `52527360047` success；线上 FC `/healthz` ok、网关例外列表/处理匿名 401。

## [0.1.4-alpha.2] - 2026-12-29（预发布）

### Added / Changed（学籍对账，去粘贴）

- 新增 `GET /assignments/{id}/reconcile`：以本班 Enrollment 名单 + 本作业提交记录算出已交／未交／名单外；按登录学员 ID 匹配，不靠姓名；重复提交按最新计并标 `duplicate`；不接收请求体 `roster` / `submissions`。
- 认证先于资源：匿名 401、非本班 `submission:review` 403、作业不存在 404。
- 下线旧粘贴核对端点 `POST /classes/{id}/assignments/reconcile`（404）；移除 `reconcileRequest` 解析路径。
- 集成测试更新：`TestIntegration_CommitteeAssignmentLifecycle` 走原生对账（名单 2 人、重复提交、名单外、旧端点 404）；鉴权矩阵改用 `GET /assignments/{id}/reconcile`。
- 文档：`docs/api-references/provider.md` 增加学籍对账契约与旧端点下线说明。
- 闸门：`gofmt -l .` 干净、`go vet ./...`、`go test ./... -count=1` 全绿。

### 发布记录（2026-12-29）

- tag `provider/v0.1.4-alpha.2`（commit `9d0e0d5`），Deploy Provider run `52525211208` success；线上 FC `/healthz` ok、网关新对账路由 `GET /qtcloud-learn/assignments/{id}/reconcile` 匿名 401、旧粘贴路由 404。

## [0.1.4-alpha.1] - 2026-12-29（预发布）

### Added（学员账号提交底座）

- 新增 `GET /classes/{id}/enrollments`：本班有 `assignment:manage` 或 `submission:review` 动作域的班委、平台管理员可读学籍名单，返回 `learner_id` / 姓名 / username / 报名时间等最小字段，不返回 `user_id`；匿名 401、学员/外班 403。
- 学员按登录身份读本班作业：`GET /classes/{id}/assignments`、`GET /assignments/{id}` 对本班有 Enrollment 的学员开放；未入班/未绑定 403。
- 提交身份门禁：`POST /assignments/{id}/submissions` 对学员强制使用登录会话 `sub → Learner`，必须在本班学籍名单内；请求体的 `learner_id` / `learner_name` 被忽略（不接收自填学号）。
- 集成测试 `TestIntegration_EnrollmentGateAndRoster` 覆盖学籍名单鉴权、学员读作业、外班拒绝、伪造 `learner_id` 无效、匿名提交 401；`seedClassAndPeople` 为学员建立本班学籍。
- 闸门：`gofmt -l .` 干净、`go vet ./...`、`go test ./... -count=1` 全绿。

### 发布记录（2026-12-29）

- tag `provider/v0.1.4-alpha.1`（commit `76a950c`），Deploy Provider run `52522983700` success；线上 FC `/healthz` ok、网关新路由 `GET /qtcloud-learn/classes/{id}/enrollments` 匿名 401、`/classes` 200。

## [0.1.3] - 2026-12-29（正式补丁版）

### Fixed（v0.1.2 上线后白屏热修）

- 未绑定 Learner 的账号（含平台 admin）调 `GET /me/memberships` 与 `GET /me/submissions` 时，store 返回 nil 切片被 JSON 编码为字面 `null`；Studio 按 `List` 解析触发 `type 'minified:tC' is not a subtype of type 'List<dynamic>'`，表现为「加载班级角色失败」白屏。两个 `/me` 端点现在保证返回 `[]`。
- 新增回归测试 `TestIntegration_MeEndpointsAlwaysArrays`，断言两个端点对未绑定身份返回 `[]` 而非 `null`。
- 对应 Studio `v0.1.3`：`MembershipApi` 对非 List 响应容错为空名单，正式入口域名 `studio.learn.cloud.quanttide.com`。

## [0.1.3-alpha.1] - 2026-12-29

### Fixed（v0.1.2 上线后白屏热修）

- 未绑定 Learner 的账号（含平台 admin）调 `GET /me/memberships` 与 `GET /me/submissions` 时，store 返回 nil 切片被 JSON 序列化为字面 `null`；Studio 按 `List` 解析触发 `type 'minified:tC' is not a subtype of type 'List<dynamic>'`，表现为「加载班级角色失败」白屏。两个 `/me` 端点现在保证返回 `[]`。
- 新增回归测试 `TestIntegration_MeEndpointsAlwaysArrays`，断言两个端点对未绑定身份返回 `[]` 而非 `null`。

## [0.1.2] - 2026-12-29（正式版）

### 业务结果

班委能在 Studio 独立**收齐并核对一次作业**：登录后按班级进入作业核对台，布置作业、从飞书粘贴班级名单与提交记录，自动得出已交 / 未交 / 重复（只算最新）/ 名单外四分类并逐行可查，配班委用户指南与应用内帮助。教师/班助不再替班委对名单、数重复。

### 本版累积能力（alpha.1 → beta.3 → 正式）

- 班级角色与任期：`ClassMembership` 模型/存储/端点、7 种角色、4 个动作域、班级级授权（班委仅本班、任期可回收）；`/me/memberships` 供 Studio 角色路由。
- 作业核对：`Assignment`/`Submission`、无状态 `Reconcile` 四分类纯函数、布置/提交/列表/本人查询端点；学员本人提交强制绑定本人 learner。
- 平台兼容：FC 拦截 PATCH，提供 POST 动作别名（`/memberships/{id}/update`、`/submissions/{id}/review`）；CORS 放行写方法与 Authorization 头。
- 网关：12 条班委/作业路由在生产 API 网关创建并发布，公网 `https://api.quanttide.com/qtcloud-learn` 回读受保护端点匿名 401、公开端点 200。
- 质量：provider 全量 `go test`（含集成测试：完整闭环 + 鉴权矩阵 + CORS 契约）、Studio 29 个 widget 测试与 analyze 全绿；Studio `v0.1.2` 经 CDN 发布。
- 文档：班委用户指南 `src/studio/doc/guide/committee-assignment.md`。

### 不在本版

提交评审/人工改判/公示视图、周会纪要、换届交接分别在后续 `v0.1.3`–`v0.1.5`。

## [0.1.2-beta.3] - 2026-12-29

### Added（集成测试作为正式 v0.1.2 客观验收）

- 新增 `cmd/server/integration_test.go`：多身份 userinfo fake（admin/班长/学员/外班学员）。
  - `TestIntegration_CommitteeAssignmentLifecycle`：建班→任命班委→班长布置→学员本人提交（伪造 learner_id 被强制覆盖）→reconcile 四分类（含重复计数）→**POST 别名评审**→原 PATCH 评审等价→本人提交列表，全链路。
  - `TestIntegration_AuthorizationMatrix`：匿名写 401、普通学员/外班班委 403、班委不能任命、POST 别名结束任期后权限即时失效。
  - `TestIntegration_CORSWriteMethods`：真实 `handler.CORS(newRouter())` 包裹下预检放行 GET/POST/PATCH/DELETE 与 Authorization 头。
- 全量 `gofmt -l` 干净、`go vet ./...`、`go test ./... -count=1` 通过。

## [0.1.2-beta.2] - 2026-12-29

### Fixed

- FC HTTP 触发器在平台层拦截 `PATCH`（线上实测 `unauthorized method 'PATCH'`，影响成员改任期与提交评审）：新增等价 **POST 动作别名** `POST /memberships/{id}/update` 与 `POST /submissions/{id}/review`；原 PATCH 路由保留供本地/网关。Studio 经 FC 直连统一改用 POST。
- 名单核对端点把认证与班级授权提前到班级存在性查询之前，避免未登录请求探测班级是否存在（原先匿名 POST reconcile 对不存在班级返回 404 而非 401）。

## [0.1.2-beta.1] - 2026-12-29

### Added（作业循环 + 名单核对核心）

- 领域：`Assignment`/`Submission` 模型与状态常量（draft/published/closed；pending/approved/changes_requested）；名单核对纯函数 `domain.Reconcile` 与 `NormalizeName`（全角转半角、全/半角空格折叠、大小写归一），输出 submitted/missing/outside_roster 四分类、重复提交计数与最新一条。
- 存储：`AssignmentStore`、`SubmissionStore`（snapshot 集合，自动 id 与时间戳；按班级/作业/学员查询、最新提交）。
- 端点：`GET/POST /classes/{id}/assignments`、`GET /assignments/{id}`、`POST /classes/{id}/assignments/reconcile`（无状态核对）、`GET/POST /assignments/{id}/submissions`、`PATCH /submissions/{id}/review`、`GET /me/submissions`。
- 鉴权：班委布置作业需 `assignment:manage`、核对/评审需 `submission:review`（复用 `MembershipStore.Authorize` 与班级动作域）；学员可本人提交（强制用本人 learner，忽略请求里的 learner_id）与查看本人提交；平台 admin 放行。
- 测试：domain 核对表驱动 6 例（三分类/重复取最新/空格全半角/空输入/名单外重复合并）；`TestRouter_AssignmentFlow` 端到端（未登录 401、建班→布置→核对计数→代提交→列表→本人列表 200）。`gofmt` 干净，`go vet ./...`、`go test ./... -count=1` 全绿。

### 不在本批

- Studio 作业台 UI（同迭代 `studio/v0.1.2-beta.1`）；网关 assignment/membership 路由登记；真实班级脱敏名单联调。

## [0.1.2-alpha.2] - 2026-12-29

### Fixed

- CORS 预检允许班委 Studio 跨域写操作：`Access-Control-Allow-Methods` 由 `GET, OPTIONS` 扩为 `GET, POST, PUT, PATCH, DELETE, OPTIONS`（`Allow-Headers` 已含 `Authorization`）。原配置只放行只读 GET，浏览器会拦截成员任命/改任期的 POST/PATCH；CORS 仅放宽浏览器跨域，服务端 token/角色鉴权不变。补测试断言预检含 POST/PATCH/DELETE 与 Authorization 头。

## [0.1.2-alpha.1] - 2026-12-29

### Added（班委主线 T1：班级角色与授权地基）

- 新增 `ClassMembership` 领域模型与 `membership` 快照集合：学员在班级内的角色（`monitor` / `vice_monitor` / `study_committee` / `committee` / `assistant` / `representative` / `member`）、动作域 `duty`、任期 `term_start/term_end` 与状态（`appointed/active/ended/revoked`）；角色默认动作域在领域层定义，显式 `duty` 覆盖默认。
- 新增端点：`GET /classes/{id}/memberships`（管理员或本班成员可读名单）、`POST /classes/{id}/memberships`（管理员任命）、`PATCH /memberships/{id}`（管理员改角色/任期/回收）、`GET /me/memberships`（当前身份在任班级角色，供 Studio 路由）。
- 班级级授权：`MembershipStore.Authorize(learner, class, action)` 与 handler 复用入口 `AuthorizeClassAction`（供后续作业/纪要端点接入）；班委仅本班、动作域内放行，跨班/越权 403，匿名写 401；任命/改角色仍需平台 `role=admin`，不向班委发放全局管理员。
- 任期与换届语义：同一班级同一学员只允许一条当前在任记录（重复任命 409），旧任期 `ended/revoked` 后可新建；角色变更未显式给 `duty` 时重置为新角色默认动作，避免旧权限残留。

### 验证

- `gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿（含新增 domain 授权/任期测试与 store 任命、冲突、换届、改角色、文件快照重载测试）。
- 本地 `DATA_DIR` 起服务 HTTP 冒烟：`/healthz` 200；四个 membership 写/读端点匿名均 401（统一 `authorization_required`）；`GET /classes` 公开 200 不受影响。
- 线上 FC 回读（tag 部署 run `52488034719` success，镜像切到 `v0.1.2-alpha.1`，函数 `qtcloud-learn-prod`，地址 `https://qtcloudarn-prod-eqphqlhpoh.cn-hangzhou.fcapp.run`）：`/healthz` 200；`GET/POST /classes/production-internship-1/memberships` 与 `GET /me/memberships` 匿名 401（`authorization_required`）；`GET /classes` 200。带真实管理员 token 的任命/越权正向链路留待 Studio 联调或下一批用 token 回读。网关 `api.quanttide.com/qtcloud-learn` 尚未逐条登记 membership 路由（公网网关 404），Studio 先经 FC 直连基址，网关登记列发布收尾。

### 不在本批

- Assignment/Submission 与名单核对（下一 alpha/beta）、MeetingNote、Studio 界面、网关新路由登记（服务间/前端经 FC 直连与后续发布收尾）。

## [0.1.1] - 2026-12-28

### Added（相对正式基线 `v0.1.0`）

- 公开作品集契约：`GET /portfolios`（`class_id` / `learner_slug` / `limit` 过滤，非法 limit 400）；两级作品档案 `GET /learners/{learnerSlug}/portfolios/{workSlug}` 补 `learner_slug/learner_name`；公开只读路由统一 CORS（`Access-Control-Allow-Origin: *` + OPTIONS 204）；匿名投影剔除 `note` 等内部字段。
- 仓内依赖完整性巡检：`POST /admin/artifacts/check-content` 从入口 HTML/JS/CSS 静态提取相对依赖（import/动态 import/fetch/CSS url），对照 Gitea 文件树判定 `ok / missing_entry / missing_dependency / unreadable / skipped`，回写可选 `content_check`（不进匿名投影）；防重入 409。
- 内容端点流式化：`OpenRaw` 流式读取 + `Content` `io.Copy`，支持 `GET/HEAD`、`Range/206`、`ETag/If-None-Match/304`、`Accept-Ranges`，分类 `Cache-Control`（HTML 30s / 媒体 300s / 其它 60s），保留 `Content-Disposition: inline` 与 CORS。
- 既有能力：Gitea 只读接入与 `proposal_ref` 对齐、`/artifacts` 托管字段与 slug 迁移、`check-links` 外链巡检、`/admin/artifacts/{id}/archive`、健康台账。

### 验证

- `gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿（8 包）。
- 线上 FC 回读：`/portfolios` 200 且无内部字段泄漏；内容 `HEAD` 200、`curl -r 0-15` 稳定 206 + `Content-Range`；check-content 匿名 401（管理员巡检待真实账号回读）。

### 已知非阻塞

- FC 默认域名边缘层对顶层 HTML 导航附加 `Content-Disposition: attachment`（应用层已设 inline）；lite 以 fetch+srcdoc/blob 绕行，根治需自定义域名/网关。
- 真实 16 仓 check-content 管理员巡检与视频真机起播留观察期；`cmd/migrate check-content` 离线批量巡检留后续。

## [0.1.1-beta.3] - 2026-12-28

### Added

- 内容端点流式化：新增 `internal/gitea/raw_stream.go` 的 `OpenRaw`（流式、不整读，透传 `Range` / `If-None-Match` / `If-Modified-Since`，响应头到达 30s 超时但体不设整体超时）；`Content` handler 改为 `io.Copy` 透传，支持 `GET` 与 `HEAD`（HEAD 无 body）
- Range/206 与条件请求：透传上游 `Content-Range/Accept-Ranges/Content-Length/Last-Modified/ETag`；上游未给 ETag 时用路径+修改时间+长度生成稳定弱 ETag `W/"..."`；命中条件返回 304；`Accept-Ranges: bytes` 与 `Access-Control-Expose-Headers`
- 分类缓存：HTML `max-age=30`，图片/视频/字体 `max-age=300`，其余 `max-age=60`
- 测试：`content_stream_test.go` 覆盖 Range 分片（206 + `Content-Range: bytes 0-3/10` + 分片字节）、HEAD 无 body 但有 Content-Type、`If-None-Match` 304；既有 content 测试保持通过；全量 `go test ./...` 绿


## [0.1.1-beta.2] - 2026-12-28

### Added

- `POST /admin/artifacts/check-content` 管理员作品仓内依赖完整性巡检：对每个带 `proposal_ref` 的作品列 Gitea 文件树、校验入口（`entry_path` 缺省 `index.html`），从入口 HTML/JS/CSS 静态提取相对依赖并逐层检查（含 JS `import`/`export from`、动态 `import()`、`fetch(...)`、CSS `url()`/`@import`），分类 `ok` / `missing_entry` / `missing_dependency` / `unreadable`（无 `proposal_ref` 记 `skipped`）；回写可选字段 `content_check`（零值兼容、不进匿名公开投影）；进程内防重入 409 `check_content_in_progress`，55s 预算、并发 4、单作品最多扫 40 个文件、缺失最多列 5 条
- `internal/gitea` 依赖提取纯函数：`ExtractDependencies(entryPath, content)` 与 `ResolveDependency`（剥离 query/hash、跳过 http(s)/data/mailto/锚点/协议相对地址、解析 `./`/`../`、丢弃越界路径）
- 测试：缺模块夹具判 `missing_dependency`、缺入口 `missing_entry`、文件树失败 `unreadable`、匿名 401 / 非管理员 403 / 非法 body 400 / 未知 id 404 / 空 id 400、防重入 409、回写确认与公开投影不泄漏 `content_check`

## [0.1.1-beta.1] - 2026-12-28

### Added

- `GET /portfolios` 匿名作品集清单：支持 `class_id` / `learner_slug` / `limit`（默认 100、上限 500，非法 `limit` 返回 400 `invalid_query`，未知 `learner_slug` 返回空数组）
- 作品集投影补充学员身份 `learner_slug` / `learner_name`，下游无需再调 `/learners` join
- 公开只读路由统一 CORS 中间件：`Access-Control-Allow-Origin: *` 与 `OPTIONS` 预检 204（`GET, OPTIONS` + `Content-Type, Authorization`）；不影响 `/admin/*` 鉴权

### Changed

- 两级作品档案 `GET /learners/{l}/portfolios/{w}` 与 `GET /portfolios` 的匿名投影改为独立的作品集投影：**不再下发 `note`（内部备注）**，并带学员身份；管理员仍返回全量模型

## [0.1.1-alpha.10] - 2026-12-28

### Fixed

- Gitea raw 文件读取对网络错误与上游 5xx 做最多 3 次指数式短退避重试，降低 Gitea/FC 瞬时冷启动造成作品内容 502 的概率；404 等确定性错误立即返回

## [0.1.1-alpha.9] - 2026-12-28

### Added

- 作品内容端点返回 `Access-Control-Allow-Origin: *`：lite 改为 fetch HTML 后用 iframe `srcdoc` 渲染，绕开 FC 默认域名强制 `attachment`（自定义域名可彻底解除，另行处理）

## [0.1.1-alpha.8] - 2026-12-28

### Fixed

- HTML 内容响应头改为严格 `text/html`（不带 charset），绕过 FC 默认域名 `Content-Disposition: attachment`；避免 iframe 变下载、页面空白

## [0.1.1-alpha.7] - 2026-12-28

### Fixed

- 作品内容端点显式返回 `Content-Disposition: inline`，避免 FC 函数 URL 默认补 `attachment` 导致 iframe 变下载、页面空白

## [0.1.1-alpha.6] - 2026-12-28

### Added

- `LearnArtifact.content_kind`（html/image/video/link）与 `entry_path`；公开投影与校验
- 公开内容端点 `GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}`：按请求从 Gitea 读 raw 文件返回 Content-Type，不落静态存储
- `internal/gitea` 扩展 tree/raw 只读读取；`cmd/migrate content-refs` 回填 content_kind/entry_path/hosted_url

## [0.1.1-alpha.5] - 2026-12-28

### Added

- `POST /admin/artifacts/check-links` 管理员触发外链 HTTP 外壳巡检：`source_url` 缺省回退 `url`，相对 URL 记 `unknown`；回写 `link_status` / `last_checked_at` / `check_detail` 并返回 `{total,alive,dead,unknown}`；SSRF 防护、60 秒预算、进程内防重入 409 `check_links_in_progress`
- `internal/artifacthealth` 探测器与 `LearnArtifactStore.UpdateMany` 批量写回

## [0.1.1-alpha.4] - 2026-12-28

### Added

- Gitea 只读接入：`internal/gitea` 只读客户端（`GITEA_API_BASE` / `GITEA_TOKEN` / `GITEA_ORG`），仅 GET `/api/v1/user` 与组织仓库列表
- `GET /admin/artifacts/gitea/health` 管理员核对只读 Gitea 接入（身份、组织仓库数）
- `POST /admin/artifacts/align-gitea` 管理员按作品 id → 仓库名对照表把 `proposal_ref` 写为 `quanttide-class/<repo>`（空值才写、已有值保留、幂等）
- `cmd/migrate gitea-refs` 读取 Gitea 组织仓库并回填作品 `proposal_ref`（缺省演练，`-apply` 写回）

### Changed

- FC 部署环境新增 `GITEA_API_BASE` / `GITEA_TOKEN` / `GITEA_ORG`（terraform 变量 + provider 部署 workflow，token 走 GitHub secret `GITEA_LEARN_READONLY_TOKEN`）

## [0.1.1-alpha.3] - 2026-12-28

### Added

- `POST /admin/artifacts/{id}/archive` 管理员登记快照坐标：`hosted_url` 必填、`version` 可选（省略保留原值）、`snapshot_at` 服务端写入 UTC RFC3339；不抓取快照、不改变 `link_status`
- `GET /admin/artifacts/health` 管理员托管台账：`total` 与 `dead` / `unfixed` / `no_proposal` 分组计数与全量作品清单（按 id 升序）

## [0.1.1-alpha.2] - 2026-12-28

### Added

- 作品 slug 格式校验（小写字母/数字/连字符，非法返回 400 `invalid_slug`）与同一 `learner_id` 下唯一性守卫（冲突返回 409 `artifact_slug_conflict`）
- 学习者 slug 格式校验（非法返回 400 `invalid_slug`）
- `source_url` 写入双写/回退：为空时复制 `url`；`portfolio-slugs` 迁移补齐 `source_url=url`（已有非空值不覆盖）

### Changed

- `LearnArtifactStore.Update` 返回错误，区分 slug 冲突与资源不存在（内部实现，HTTP 错误体不变）

## [0.1.1-alpha.1] - 2026-12-28

### Added

- 学生作品托管字段（provider 本地扩展模型）：`slug`、`hosted_url`、`source_url`、`snapshot_at`、`version`、`link_status`、`last_checked_at`、`check_detail`、`proposal_ref`、`publish_ref`；匿名公开投影增加安全字段，管理员返回全量
- `GET /learners/{learnerSlug}/portfolios/{workSlug}` 两级公开作品档案端点
- 学习者 `slug` 字段与存量 `learner-<序号>-<slug>` 派生兼容，公开投影返回 `slug`；显式 slug 冲突返回 409 `learner_slug_conflict`
- `cmd/migrate portfolio-slugs` 存量作品 slug 与初始 `link_status=unknown` 迁移（缺省演练，`-apply` 幂等，已有非空值不覆盖）

### Changed

- `cmd/migrate` 参数解析支持 `-apply` 写在子命令前后，兼容旧写法

## [0.1.0] - 2026-12-22

### Changed

- 从 `0.1.0-rc.1` 转正式版：接口契约冻结

### Removed

- 移除 `GET /readyz` 就绪检查，健康检查仅保留 `GET /healthz`（与其他 `qtcloud-*` provider 对齐）

## [0.1.0-rc.1] - 2026-12-22

### Added

- `cmd/migrate` 存量工具：`artifact-refs` 把单值 `artifact_ref` 迁移为 `artifact_refs` 列表（缺省演练，`-apply` 写回）；`user-ids` 体检 `user_id` 重复映射，存在重复时退出码 1
- 存储层抽出 `store.NewPersisterFromEnv`、`store.DecodeSnapshot`、`store.EncodeSnapshot`，provider 与迁移命令共用后端选择与快照编解码
- `PATCH` 别名（`/classes/{id}`、`/learners/{id}`、`/artifacts/{id}`）与 `GET /readyz` 就绪检查（校验快照后端可读）
- 学习者 `user_id` 唯一性校验：非空时一一对应，冲突返回 409 `learner_user_id_conflict`
- 班级与学习者删除保护：存在报名或学生作品引用时拒绝物理删除，返回 409 `resource_in_use`
- 学生作品创建与更新校验学习者、班级存在（400 `artifact_learner_not_found` / `artifact_class_not_found`）；`artifact_refs` 去重并拒绝空元素

### Changed

- 错误响应统一为 `{"error":{"code","message"}}`，错误码改用稳定 snake_case；移除状态冲突响应的顶层 `status`，当前状态写入 `message`
- 匿名公开读按投影裁剪：学习者隐藏 `user_id` 与 `note`，作品隐藏 `artifact_refs`；管理员读全量；响应带 `Vary: Authorization`
- 课时完成度请求与响应字段改为 snake_case：`lesson_slug`、`enrollment_id`
- 模型随 toolkit 升级：Learner 新增公开展示字段 `bio`，`note` 收为内部备注；LearnArtifact 的 `artifact_ref` 改为 `artifact_refs` 列表；provider 依赖升至 `packages/go/v0.2.0`
- 存量 `artifact.json` 需先运行 `migrate -apply artifact-refs`，否则旧的单值引用会在下次改写时丢失；存量 `lea.json` 的 `note` 需复制到 `bio` 后再切换公开投影

## [0.1.0-beta.1] - 2026-12-22

### Changed

- 从 `0.1.0-alpha.14` 晋级 beta：`Class.signup` / `note` / `sections` 对外契约冻结；无代码变更

## [0.1.0-alpha.14] - 2026-12-21

### Added

- 班级实体支持展示投影字段 `signup`（label / href）、`note`、`sections`（label / items）：`POST /classes` 与 `GET /classes` 原样读写，`PUT /classes/{id}` 局部更新（`note` 空串清空、`signup` 空对象清空、`sections` 空数组清空）；原 qtclass 侧车 `learn/cohorts.json` 的展示投影归位学习云 Class

## [0.1.0-alpha.13] - 2026-12-21

### Added

- 新增课时完成度接口（报名级别，仅报名本人可读写）：
  - `POST /enrollments/{enrollmentId}/progress`：请求体 `{"lessonSlug":"…","status":"done"|"undo"}`，`status` 缺省 `done`（标记完成，幂等，重复标记回 200 `created=false`），`status=undo` 撤销完成（回 200 `removed`）；本人写入回 201，报名不存在 404，非报名本人 403，body 非法 400
  - `GET /enrollments/{enrollmentId}/progress`：返回 `{"enrollmentId":"…","lessons":["slug1","slug2"]}`，按写入先后排序，仅报名本人可读（401 / 403 / 404 口径同上）
- 报名响应补对外标识 `id`（`{class_id}:{learner_id}`），课时进度按该标识寻址
- 课时完成度按 `progress.json` 快照持久化（`progress` 集合），键含报名标识 + 课时 slug，撤销完成即删除记录

### Changed

- `EnrollmentHandler` 增加 `Progress` 仓储依赖，报名 handler 同时承担报名本人的课时完成度读写

## [0.1.0-alpha.12] - 2026-12-19

### Changed

- 存储层接入 `quanttide-core-toolkit/packages/go` `v0.1.0-alpha.5`：删除本地 `BaseStore` 泛型骨架，Class / Learner / LearnArtifact 存储改为 core `repo.Collection` + `SnapshotStorage`；快照键（`class.json` / `lea.json` / `artifact.json`）与 `{"data","seq"}` 格式不变，Enrollment 按条对象存储不变
- Learner / Artifact handler 改用 core `crud.Handler`（合并补丁、校验与错误映射），删除本地 `CRUDHandler`；JSON 响应 Content-Type 统一为 `application/json; charset=utf-8`

## [0.1.0-alpha.11] - 2026-12-18

### Changed

- 管理员报名导入 `POST /admin/enrollments` 支持 `learner_id` 直接引用既有学习者（无身份账号的历史学员），`user_id` 仍可用于按身份云 `sub` 建立学习者
- `scripts/import-lite-learners.py` 同步导入由作品归属推导的班级报名，幂等核对 Learner / LearnArtifact / Enrollment

## [0.1.0-alpha.10] - 2026-12-18

### Added

- 学生作品 `LearnArtifact` 完整写接口：`GET /artifacts`（支持 `learner_id` / `class_id` / `class_name` 筛选）、`GET /artifacts/{id}`、`POST /artifacts`、`PUT /artifacts/{id}`、`DELETE /artifacts/{id}`
- 学习者支持展示字段 `name` / `badge` / `note`，`GET /learners` 按 id 排序，`POST /learners` 支持显式 id（导入幂等）
- 新增 `scripts/import-lite-learners.py`，把 lite 首批学员与 17 件作品导入学习云

### Changed

- Learner 与 LearnArtifact 写接口统一要求身份云 `role=admin`（读取保持公开）
- LearnArtifact 新增展示字段 `class_name`

### Removed

- 下线旧 `Completion` / `Schedule` / `Task` 接口、存储与种子数据
- 移除旧模型在 provider 的 type alias


## [0.1.0-alpha.9] - 2026-12-18

### Added

- 新增管理员报名导入接口 `POST /admin/enrollments`（`class_id` / `user_id` / `username`，幂等，不受招生状态限制），用于迁移既有报名

## [0.1.0-alpha.8] - 2026-12-18

### Fixed

- 管理员 `GET /enrollments` 始终返回 `counts`（无报名时为空对象 `{}`），学员本人响应不含 `counts`

## [0.1.0-alpha.7] - 2026-12-18

### Added

- 新增 Class 读写接口：`GET /classes`、`GET /classes/{id}` 公开；`POST /classes`、`PUT /classes/{id}`、`DELETE /classes/{id}` 需身份云 `role=admin`
- Class 状态三态 `recruiting → running → closed` 服务端守卫：只进不退、逐级迁移，回退或跳级返回 409 并附当前状态
- 新增报名接口：`POST /classes/{id}/enrollments` 学员按 Bearer `sub` 报名自己，幂等；仅 `recruiting` 班级可报
- 新增 `GET /enrollments`：学员看自己的报名，管理员按 `class_id` 查看名单与各班计数
- 接入 qtcloud-auth `/userinfo` 校验写接口（`QTCLOUD_LEARN_API_BASE_URL` 派生身份云基址）
- `/artifacts` 改为读取真实存储（未导入时为空列表）
- 报名按一条一对象持久化（`enr/{class_id}/{learner_id}.json`），避免整份快照并发覆盖

### Changed

- 领域模型新增 Class / Enrollment / LearnArtifact（来自 toolkit）；Learner 按 `user_id`（身份云 `sub`）解析或建立
- 旧 Completion / Schedule / Task 接口标记冻结，待 `qtcloud-learn` studio 后台调整后下线

## [0.1.0-alpha.6] - 2026-12-04

### Added

- 预留产出物读取接口 `GET /artifacts`：字段对齐 lite 作品卡（`title` / `note` / `state` / `url` / `action` + `learner_id`），数据源未接回空列表、lite 暂不接入；路由直挂根路径，新增断言测试禁止 `/api/v1` 一类前缀
- 新增 Schedule / Task 领域模型与 CRUD API：`/schedules`、`/tasks`
- 领域模型改为引用 `quanttide-learn-toolkit/packages/go` type alias，避免跨仓复制模型
- 新增 `seeds/learning.json`，承载从学习档案/qtclass 学习中心清洗出的训练营与任务种子数据

### Changed

- Completion 从旧课程域 `criterion_id` 对齐为学习管理标准 `task_id`
- Learner 支持 `schedule_id` 字段，关联学习路径/训练营

## [0.1.0-alpha.5] - 2026-08-28

### Removed / Changed

- **破坏性**：移除 Criterion 本地模型与 `/criteria` 接口——验收标准的定义面在课程云，学习云不再注册副本；`completion.criterion_id` 字段名保留，改为直指课程域 Criterion.id（同源直连）

## [0.1.0-alpha.4] - 2026-08-26

### Fixed

- `DELETE` 操作落盘（`BaseStore.Delete` 调用 `persist()`），重启后已删除记录不再复活

## [0.1.0-alpha.3] - 2026-08-26

### Added

- Criterion（验收标准）与 Completion（完成记录）实体及 CRUD API：`/criteria`、`/completions`

### Changed

- 领域模型对齐《量潮学习管理标准》（Learner × Criterion → Completion），JSON 字段使用 spec 定义（`learner_id` / `criterion_id` / `created_at` / `updated_at`）
- Learner 精简为 spec 定义（`id` / `user_id`），移除进度上报 / 自动建档逻辑
- API 移除 `/api/v1` 前缀，资源直挂根路径

### Removed

- 移除 spec 未定义的 LMS 实体与 API：Student / Teacher / Class / Session / Assessment / Submission / Enrollment / Progress / Application（含对应 store / handler / 路由 / 测试）
- 移除统一账号 JWT 鉴权中间件（原仅保护已删除的立项提交与进度上报接口）

## [0.1.0-alpha.2] - 2026-08-23

### Added

- 统一账号 JWT 鉴权中间件（对应 tag `provider/v0.1.0-alpha.2`）：qtcloud-auth RSA 公钥验签，`JWT_PUBLIC_KEY` 未配置时本地 dev/测试可用
- 登录保护：`POST /api/proposals`（提交立项）、`POST /api/courses/prod/progress`（进度上报）需携带 Bearer Token

## [0.1.0-alpha.1] - 2026-08-16

### Added

- 统一领域模型：Student / Teacher / Class / Session / Enrollment / Progress / Assessment / Submission（`internal/domain`）
- 内存存储与 CRUD handler：class / student / teacher / session / assessment / submission / enrollment / progress
- LMS API 路由（`/api/v1/*`），自 `qtcloud-course/provider` 移植 `class.go`（domain / store / handler）与测试
- 立项申请 API（`/api/proposals`：5 问 + 方向类型 + 组队姓名，软删除 + 历史）+ 学员自动建档 + 进度上报
- 持久化升级：Persister 抽象（文件 / OSS 双后端，生产 FC 用 OSS 桶），立项与学员档案 JSON 落盘、重启恢复
- 部署配置：Dockerfile + terraform + CI workflow + OSS 持久化桶（对应 tag `provider/v0.1.0-alpha.1`）
- 领域 / 存储 / handler 层测试全覆盖（含 enrollment / progress / teacher / session 新增测试）

### Fixed

- `version.go` 由根目录 `package main` 修正为 `internal/version`，`go build ./...` 恢复可用
- `PUT` 改为 JSON 合并语义：仅覆盖请求体中的字段（修复评分等局部更新抹掉 assessmentId / studentId 的问题）
