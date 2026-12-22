# 学习云承接班级与学习管理规划

状态：已完成。日期：2026-12-18。

## 现状

当前班级与报名由 qtclass provider 承接。班级落在 qtclass OSS 侧车 `learn/cohorts.json`，报名落在 `learn/enrollments/{班}/{sub}`；Studio 通过 `GET /cohorts`、`PUT /admin/cohorts/{id}`、`GET /admin/enrollments` 管理班级与名单，Lite 通过 `GET /content` 的 `cohorts` 与 `POST /enroll` 完成展示和报名。班级字段包含 `id`、`course`、`name`、`status`、`start`、`quota`、`window`、`apply`，以及只读展示字段 `signup`、`note`、`sections`；状态机为 `recruiting → running → closed`，只进不退、逐级迁移。

qtcloud-learn provider 仍是旧模型：`Learner × Completion`、`Schedule`、`Task` 与预留的空 `/artifacts`。已定的架构口径是学习云管理班级、学员与学生作品，qtclass 负责聚合与展示；当前侧车里的班级与报名是迁移前形态，不是目标事实源。

## 旧模型调用面审计

- qtclass：无学习云 `/schedules`、`/tasks`、`/completions` 调用；其 `/tasks` 是应用侧 crowd 任务，与学习云 Task 同名无关。
- lite：学员与作品来自静态 `src/lite/src/learners.ts`，不调旧接口。
- qtcloud-learn provider：仍实现 `/learners`、`/completions`、`/schedules`、`/tasks`；`/artifacts` 为空实现。
- qtcloud-learn studio：`src/studio/lib/admin/admin_api.dart` 仍调 `/tasks`、`/schedules`（训练营页），是 Schedule / Task 的唯一客户端依赖。
- qtcloud-learn cli：仅契约测试提及 `/learners` 路径解析，无旧模型调用。

结论：Completion 无客户端依赖；Schedule / Task 下线前需先处理 qtcloud-learn 自带 studio 后台。

## 目标与边界

本次承接的目标是让 qtcloud-learn provider 成为班级、学员归属与学习成果的事实源，同时保持 qtclass 作为客户端唯一依赖和现有外部契约不变。

不做的事：不为导航对称创造统一的 Project 模型；不把课程内容搬入学习云；不复制课程云的 Course / Lesson 实体；不在首期引入考勤、评分、支付或审批等工作流；不要求 Lite / Studio 在迁移期改接口。

归属按业务事实与展示投影分开：Class 的 `id`、`course`、`name`、`status`、`start`、`quota`、`window`、`apply` 归学习云；`signup`、`note`、`sections` 等面向页面展示的侧车内容留在 qtclass，由班级 id 关联。`quota` 当前是自由文案（如“免费 3~5 名”），首期保持字符串，不推导名额数字或名额校验。

## 领域模型

- `Class`：学习班级，字段 `id`、`course`、`name`、`status`、`start`、`quota`、`window`、`apply` 与时间戳；三态逐级迁移由服务端守卫。
- `Learner`：学习者，`id`、`user_id`（qtcloud-auth `sub`）、公开展示字段 `name`、`badge`、`bio` 与内部备注 `note`；不复制账号资料，`user_id` 非空时与学习者一一对应。
- `Enrollment`：班级学员归属，字段 `class_id`、`learner_id`、`username`（报名时的展示快照）、`created_at`；同一班级同一学员幂等，只有 `recruiting` 班级允许新增报名。
- `LearnArtifact`：学生作品，含 `id`、`learner_id`、`class_id`、`title`、`note`、`state`、`url` 与可选 `artifact_refs`（可关联多个办公产物）；只引用办公产物。
- 旧的 `Completion`、`Schedule`、`Task` 不属于本次班级承接范围。先审计客户端依赖并冻结旧接口；确认无调用后下线，`Learner` 保留并按新模型调整，避免两套模型并行。

## 学习云 API 与鉴权

API 保持根路径资源风格，不使用 `/api/v1` 前缀。首期接口：

- `GET /classes`、`GET /classes/{id}`：公开只读，供 qtclass 聚合。
- `POST /classes`、`PUT /classes/{id}`、`DELETE /classes/{id}`：管理员写；`PUT` 局部更新，未出现字段保留，可选字段传空串清空；状态回退或跳级返回 409，附当前状态。
- `POST /classes/{id}/enrollments`：当前登录学员报名自己，身份取自 Bearer token 的 `sub`；重复报名返回既有记录且 `created=false`。
- `GET /enrollments`：当前登录学员查看自己的报名；管理员可按班级查询全班名单与计数。
- `GET /learners`、`GET /artifacts`：公开只读；写入面在作品数据接入时再定。

写接口在 learn provider 边界校验 qtcloud-auth token：管理员操作要求 `role=admin`，学员报名使用 `sub`；读接口保持公开。qtclass 代理用户和管理员请求时透传调用方 Bearer，不新增服务账号。

持久化沿用 provider 的 file / OSS Persister。报名并发与幂等不能只靠内存锁：生产若有多实例，应按 qtclass 侧车先例落一条一对象或带条件写的唯一键，保证同人同班不重复、名额竞争不丢更新。

## qtclass 集成与兼容

qtclass provider 新增学习云读取面，基址 `<API_BASE>/qtcloud-learn`，超时 5 秒、缓存 60 秒、失败陈旧降级，与课程云读取策略一致。调用方无需知道学习云内部路径。

外部契约保持原形：

- `GET /cohorts` 与 `GET /content` 的 `cohorts`：读取学习云 Class 并合并侧车展示投影，输出当前班级字段与展示字段。
- `POST /enroll`：代理学习云报名，响应继续返回 `subject`、`username`、`cohortId`、`createdAt` 与 `created`，错误码映射沿用现有契约。
- `GET /enrollments`、`GET /admin/enrollments`、`PUT /admin/cohorts/{id}`：读写学习云；`PUT` 只更新 Class 核心字段，展示字段不经此接口改动。
- Studio / Lite 页面与模型不改；学习云 `classes` / `class_id` 与 qtclass `cohorts` / `cohortId` 的差异只在 qtclass 适配层处理。

切换完成后，`learn/enrollments/` 删除前保留备份；`learn/cohorts.json` 只剩展示投影，收口为 `learn/class-display.json` 或随展示字段迁移一起清理。

## 实施阶段

### 阶段一：契约与 toolkit（已完成）

更新 `quanttide-learn` 规范与 `quanttide-learn-toolkit`：补充 Class、Enrollment、LearnArtifact 的 JSON Schema 与 fixture，Go / TypeScript / Rust 模型同源；明确 Class 字段归属、状态迁移和报名幂等口径；审计旧 Completion / Schedule / Task 的调用面。

已完成：`docs/specification` 与 `quanttide-learn-toolkit` 补齐 Class、Enrollment、LearnArtifact 的 Schema / fixture 与 Go / TypeScript / Rust 模型，旧模型标记冻结；调用面审计见上。

验收：契约测试跨语言通过；规范文档写明 Class 与 Learner / LearnArtifact 关系。

### 阶段二：学习云 provider 落地（已完成）

在 provider 新增 Class、Enrollment 存储与 handler，复用 Persister，新增写接口鉴权、状态迁移守卫、报名幂等与名单查询；`/artifacts` 改为真实数据（可先空表加写入面）。补单元测试与重启持久化测试，发 alpha 版本并部署，回读 `/classes`、`/classes/{id}`、报名接口。

已完成：provider 新增 Class / Enrollment 存储、handler、身份云鉴权与状态/报名守卫，报名按一条一对象持久化；`provider/v0.1.0-alpha.8` 已发布部署，API 网关补 `/qtcloud-learn` 班级、报名、作品读取路由。

验收：班级读写、状态迁移 409、重复报名幂等、非招生班 409、401/403 与持久化重启测试通过。

### 阶段三：数据迁移与 qtclass 切换（已完成）

先备份 qtclass OSS 的 `learn/cohorts.json` 与 `learn/enrollments/`；按原 id 把班级核心字段导入学习云，展示字段继续留侧车；按报名记录中的 auth `sub` 建立 Learner 与 Enrollment，重复导入幂等。迁移脚本支持 dry-run 与逐条核对。

qtclass provider 增加学习云数据源与兼容适配，按“先读对照、再切写、再停旧写”的顺序切换：先在测试/预发比较 `/cohorts` 与侧车结果一致，再切 Studio 编辑、Lite 报名与后台名单，最后停掉 `learn/cohorts.json` 的写入并清理报名对象。

已完成：备份 qtclass 侧车到 `~/.local/share/qtclass-backups/2026-12-18/`（仅 `learn/cohorts.json`，无报名对象）；`scripts/migrate-learn-management.py` 把 4 个班级核心字段导入学习云并核对一致，线上报名数为 0；qtclass provider `provider/v0.4.4-alpha.1` 切换为学习云读写并已部署回读；学习云补管理员报名导入接口与网关 `/learners` 路由。

验收：迁移前后班级数量、id、core 字段与各班报名数一致；Studio 改状态与 Lite 报名端到端通过；旧路径仍返回原响应结构。

### 阶段四：学习成果与作品数据（已完成）

学习云管理 LearnArtifact：提供作品读取与管理员写入；把当前 lite 的静态 `learners.ts` 数据作为首批导入，lite 切换数据源而页面契约不变；作品按班级与学员筛选继续成立。

已完成：Learner 增加展示字段 `name` / `badge` / `note`，LearnArtifact 增加 `class_name`，契约与三语言 toolkit 同步；provider 提供 Artifact 筛选读取与管理员写接口，Learner 写接口收口到管理员；`scripts/import-lite-learners.py` 导入 5 位学员、17 件作品与由作品归属推导的 8 条班级报名（按 `learner_id` 导入，不伪造身份账号）；lite 改为请求 `GET /learners` + `GET /artifacts`，页面契约与测试断言保持。

验收：`GET /artifacts` 返回真实作品，lite 不读静态数组也能展示同一批作品。

### 阶段五：收口（已完成）

删除 qtclass 侧车 `learn/enrollments/` 与不再使用的班级核心写入逻辑；展示投影（`signup` / `note` / `sections`）继续留 qtclass 侧车；下线学习云旧 Completion / Schedule / Task 接口；同步更新两仓的 API 参考、开发者指南与路线图，补端到端回归。

已完成：qtclass 删除旧报名 store、本地报名 handler 与相关配置，生产路径不再写侧车核心字段；qtcloud-learn 删除旧 Completion / Schedule / Task 接口、studio 训练营页与 CLI 旧子命令；两仓文档与测试同步收口。

验收：qtclass 不再写班级与报名到自身 OSS；学习云成为唯一事实源，文档与测试一致。

## 风险与约束

- 报名并发：现有 provider 的整份快照持久化在多实例下可能覆盖更新，报名需在迁移前改为唯一键或条件写。
- 鉴权：学习云当前没有写接口鉴权，必须先加 token 校验再开放班级写接口；不要把管理员判定放在客户端。
- 兼容：qtclass 外部契约中的 `cohorts` / `cohortId` 名称与字段在迁移期不能变；学习云沿用 `classes` / `class_id` 时由适配层显式映射。
- 双写：迁移期不能长期同时以 qtclass 侧车和学习云为事实源；对照阶段只读，切换后只写学习云。
- 范围：班级创建、删除、考勤、评分、支付、审批等未定义工作流不随本次承接顺带引入。
