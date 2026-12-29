# provider TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前正式版基线

- `provider/v0.1.3` 已发布（`internal/version/version.go` = `0.1.3`，tag `provider/v0.1.3`）。

## v0.1.4 预发布序列

目标：学员用登录账号提交 → 系统以学籍名单对账出已交/未交 → 班委处理例外（业务验收见 [ROADMAP.md](ROADMAP.md)）。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.4-alpha.1`（已完成） | 学员账号提交底座：学籍名单可读、学员按登录身份读本班作业并提交 | 本地闸门绿；集成测试覆盖匿名 401、跨班 403、伪造 learner_id 无效、本人提交成功；线上回读 |
| `v0.1.4-alpha.2`（已完成） | 学籍对账（去粘贴）：按 Enrollment 名单 + 提交记录算出已交/未交/名单外；下线粘贴核对路径 | 对账集成测试全绿；旧粘贴入参路径不再被前端使用；线上回读 |
| `v0.1.4-alpha.3`（已完成） | 例外处理：例外记录、班委逐条处理与留痕 | 例外处理鉴权与审计测试全绿；线上回读 |
| `v0.1.4-beta.1`–`v0.1.4-beta.2`（Studio 侧已发布） | 班级工作空间与手机适配；provider 无新增契约，继续沿用 alpha.3 | Studio beta.1/beta.2 已线上回读 |
| `v0.1.4-beta.3`（已发布） | 班级角色极简化：学生/班级管理员，历史细角色兼容 | run `52540569556` success；线上 health ok |
| `v0.1.4-beta.4`（已发布） | 作品关联作业：artifact 增加 `assignment_id` 与筛选；不接课程云 | run `52543701036` success；线上 `/healthz=ok`、assignment 过滤生效 |
| `v0.1.4-rc.1` | 只修阻塞、冻结回归；不新增账号绑定/换绑/解绑接口或写入链路（归 qtclass） | 用户发令后发布；回归全绿 |
| `v0.1.4` | 正式 | 用户发令后切版本字段/tag/生产发布/三层指针 |

---

## v0.1.4-alpha.1（已完成）学员账号提交底座

### 做

- [x] **学籍名单可读**：新增/扩展班级学籍名单读取端点（建议 `GET /classes/{id}/enrollments`），仅本班班委（`assignment:manage` 或 `submission:review` 动作域）与管理员可读；返回 `learner_id` 与姓名等最小字段。位置：`internal/handler/enrollment.go`、`cmd/server/router.go`。验收：本班班委 200、外班班委 403、匿名 401；返回必须来自 `EnrollmentStore.List(classID)`。
- [x] **学员读本班作业**：`GET /classes/{id}/assignments`、`GET /assignments/{id}` 对「本班有 Enrollment 且在登录身份上绑定 Learner」的学员开放；未绑定/未入班 403。位置：`internal/handler/assignment.go` 的 `canReadClass` 或其替换逻辑。验收：已入班学员 200、外班学员 403、匿名 401。
- [x] **登录身份提交**：`POST /assignments/{id}/submissions` 对学员强制使用登录会话 `sub → Learner`，忽略/拒绝请求体的 `learner_id`（不自填学号）；提交前校验该 Learner 在本班学籍名单内。位置：`internal/handler/assignment.go` `CreateSubmission`。验收：本人提交 201 且 `learner_id` 为会话本人；伪造 `learner_id` 不生效；未入班/未绑定 403；匿名 401。
- [x] **回归测试**：在 `cmd/server/integration_test.go` 扩展多身份 fake（给 student 建 Enrollment；保留 outsider 外班）并新增上述断言；现有完整作业闭环/鉴权矩阵/CORS/`/me` 数组测试不回归。
- [x] **文档**：`docs/api-references/provider.md` 补新/改端点的鉴权与身份规则。
- [x] **闸门**：`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1`；发布 `provider/v0.1.4-alpha.1` 并线上回读（版本/受保护端点匿名 401/公开 200）。

### 不做

- 不做粘贴名单解析、导入导出、飞书运行时数据；不接收名单/提交记录作为核对输入。
- 不做评审、公示、issue/PR 登记；不新增班委范围外写权限。

### 出口判据

- 上述集成测试全绿；学生用登录身份提交，服务端忽略请求体里的 `learner_id`。
- alpha.1 可部署、线上 `/classes/{id}/enrollments` 匿名 401；受保护端点匿名 401、公开 `/classes` 200。

**发布记录（2026-12-29）**：commit `76a950c`，tag `provider/v0.1.4-alpha.1`，Deploy Provider run `52522983700` success；线上 FC `/healthz` ok、网关新路由匿名 401（`authorization_required`）、`/classes` 200。

## v0.1.4-alpha.2（已完成）学籍对账（去粘贴）

- [x] 新增 `GET /assignments/{id}/reconcile`：按学籍名单（Enrollment）+ 本作业提交记录算出已交/未交/名单外；按学员 ID 匹配；不接收请求体名单/提交；重复提交按最新计。
- [x] 权限：匿名 401、非本班 `submission:review` 403、作业不存在 404（认证先于资源）。
- [x] 下线旧 `POST /classes/{id}/assignments/reconcile`（404）及请求体解析类型。
- [x] 集成测试更新：`TestIntegration_CommitteeAssignmentLifecycle` 覆盖学籍 2 人、重复提交、名单外、旧端点 404；鉴权矩阵改为 `GET /assignments/{id}/reconcile`。
- [x] API 文档更新；`gofmt`/`vet`/`go test` 全绿。

**发布记录（2026-12-29）**：commit `9d0e0d5`，tag `provider/v0.1.4-alpha.2`，Deploy Provider run `52525211208` success；线上 FC `/healthz` ok、网关新对账路由匿名 401、旧粘贴路由 404。

## v0.1.4-alpha.3（已完成）例外处理

- [x] 例外留痕模型 `ExceptionRecord` + `ExceptionStore`（追加记录，按作业/处理时间查询）。
- [x] `GET /assignments/{id}/exceptions`：按对账结果列未交（missing）/未绑定账号（unbound）/名单外（outside_roster）及处理状态；匿名 401、非本班 `submission:review` 403。
- [x] `POST /assignments/{id}/exceptions/{learnerId}/handle`：`confirmed` / `waived` / `noted` + 可选备注；记录操作者/时间并追加留痕；非法结论 400、未知例外 404、未授权 401/403。
- [x] 集成测试 `TestIntegration_ExceptionHandling` 覆盖三类例外、处理留痕与刷新、非法/未知/匿名/学员越权。
- [x] API 文档更新；`gofmt`/`vet`/`go test` 全绿。

**发布记录（2026-12-29）**：commit `767da62`，tag `provider/v0.1.4-alpha.3`，Deploy Provider run `52527360047` success；线上 FC `/healthz` ok、网关例外列表/处理路由匿名 401。

## v0.1.4-beta.3（已发布）角色极简化

- [x] `domain.ClassMembership` 新增 `admin` 班级管理员角色；`IsManagerRole` 统一识别新管理员与历史班委角色。
- [x] `ClassMembership.Allows` 对管理角色统一放行 `assignment:manage` / `submission:review` 等当前班级管理动作；学生和代表不获得管理权限。
- [x] 更新 domain/store/handler 测试；`gofmt`、`go test ./... -count=1` 全绿。
- [x] 发布 `provider/v0.1.4-beta.3`：run `52540569556` success（ACR 首次网络重置，重跑失败任务后通过）；线上 `/healthz=ok`。


## v0.1.4-beta.4（已发布）作品关联作业

- [x] `LearnArtifact` 增加 `AssignmentID string \`json:"assignment_id,omitempty"\``；旧快照零值兼容。
- [x] `ArtifactHandler.List` 读取 `assignment_id` 查询参数；`ArtifactStore.ListFiltered` 支持按作业过滤。
- [x] 不新增课程云客户端、课时字段或课时同步任务；课时—作业关系归上层量潮课堂。
- [x] 编写/更新 handler 与 store 测试：按 `assignment_id` 过滤、与 class/learner 筛选组合、旧作品无字段时仍可列出。
- [x] 配合 Studio beta.4：学习云内新建 11 个作业（AI编程 7、AI创意 4），17 件作品全部回填 `assignment_id`（无未归属作品）；发布 run `52543701036` 并回读。

## rc.1 / v0.1.4

- **rc.1**：只修阻塞；回归全绿；用户发令后发 `provider/v0.1.4-rc.1`。
- **v0.1.4**：用户发令后切版本字段、CHANGELOG 正式节、tag、生产部署与三层指针。

## v0.2.0（破坏性预发布，待 v0.1.4 正式版验收后发令）

目标：下线历史兼容，学习云收敛为内部管理；普通学员入口归 qtclass。任务在启动时按本清单拆分预发布批次。

- [ ] 角色兼容清理：只保留 `admin`（班级管理员）与 `member`（学生）；删除 `monitor` / `vice_monitor` / `study_committee` / `committee` / `assistant` / `representative` 历史角色及 Duty 动作域兼容分支；旧角色写入必须拒绝。
- [ ] 身份/账号绑定清理：按 qtclass 接管后的单一身份契约切换；删除 `Learner.user_id` 旧登录映射、按 `sub` 查 Learner 的旧路径与 `POST /admin/enrollments` 的旧 `user_id` 分支；不留双读。
- [ ] 旧契约清理：删除只为旧快照/旧客户端服务的字段、公开读筛选、别名与 `cmd/migrate` 历史迁移子命令；数据迁移/历史数据补丁类主数据关系归 qtclass provider（学习云不内置这类补丁，qtadmin 暂不规划），确认无兼容层残留。
- [ ] 学员日常入口迁出：移除学员自助提交/本人作业与状态旧路径；学习云只保留内部管理接口与公开读；旧学员端点在 provider 与网关按新契约返回明确 404/410。
- [ ] 测试与文档：删除旧兼容测试，新增“旧角色/旧字段/旧账号绑定/旧路径明确失败”的契约测试；更新 API 文档与 CHANGELOG 迁移说明；`gofmt` / `go vet` / `go test` 全绿；发布并线上回读。
