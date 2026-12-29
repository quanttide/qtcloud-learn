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
| `v0.1.4-alpha.3`（下一批） | 例外处理：例外记录、班委逐条处理与留痕 | 例外处理鉴权与审计测试全绿；线上回读 |
| `v0.1.4-beta.1` | 契约冻结、端到端验收、文档更新 | provider 全量测试 + Studio 端到端全绿；指南/API 文档更新；线上回读 |
| `v0.1.4-rc.1` | 只修阻塞、冻结回归 | 用户发令后发布；回归全绿 |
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

## v0.1.4-alpha.3（下一批，待细化）例外处理

**范围**：例外记录模型（对未交、名单外、未绑定等）与班委逐条处理动作（如确认/豁免/备注），留 `handled_by`/`handled_at`；端点与处理动作走本班授权，错误体沿用 `{error:{code,message}}`；FC 兼容用 POST 动作别名。

**出口判据**：匿名/外班/学员越权测试全绿；处理留痕可查；线上回读；对应 Studio alpha.3 已接入。

## v0.1.4-beta.1 / rc.1 / v0.1.4

- **beta.1**：冻结端点/字段/错误码；provider 全量测试 + 与 Studio 端到端联调全绿；文档/指南更新；线上回读；发 `provider/v0.1.4-beta.1`。
- **rc.1**：只修阻塞；回归全绿；用户发令后发 `provider/v0.1.4-rc.1`。
- **v0.1.4**：用户发令后切版本字段、CHANGELOG 正式节、tag、生产部署与三层指针。
