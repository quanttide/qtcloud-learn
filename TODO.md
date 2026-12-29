# qtcloud-learn TODO（技术实现分解与预发布节奏）

> **文件分工（2026-12-29 用户定）**
> - **[ROADMAP.md](ROADMAP.md)**：业务目标分解、每个**正式版**的业务结果与准入。
> - **本 TODO**：把业务结果翻译成跨四端的**技术实现任务、数据/端点契约、预发布列车（alpha/beta/rc）节奏与工程闸门**。端内实现细单：[provider](src/provider/TODO.md) · [studio](src/studio/TODO.md) · [lite](src/lite/TODO.md) · [cli](src/cli/TODO.md)。
>
> **授权边界**：已授权调整各 scope 的 ROADMAP/TODO（规划层）。本文件的版本号、列车安排是**建议**；改代码可按任务推进，但改版本字段、打 tag、部署、terraform apply、生产迁移 `-apply`、三层 submodule 推送属发布动作：预发布批次本地闸门绿后按既有授权发 alpha/beta 并线上回读，正式 tag 与生产变更需用户发令。

## 0. 当前技术基线（磁盘 + 线上事实）

| 端 | 版本字段 | 最新 tag | 已有技术能力 |
| :-- | :-- | :-- | :-- |
| provider | `internal/version/version.go` = `0.1.1` | `provider/v0.1.1` | Class/Enrollment/Learner/LearnArtifact；`/portfolios` 公开投影；两级档案 + 内容端点(Range/206)；archive/check-links/check-content/health；Gitea 只读 align；JSON/OSS 整表快照 |
| lite | `package.json` = `0.1.0` | `lite/v0.1.0` | 三 Tab + 两级压入页；srcdoc/blob/视频、缺失态、筛选 |
| studio | `pubspec.yaml` = `1.0.0+1` | `studio/v0.1.0`、`studio/v0.1.1` | 成果仓库只读页 + `AdminApi.fetchArtifacts`；旧 Schedule/Task/立项页移除 |
| cli | `Cargo.toml` = `0.0.1` | 无 | clap `version` + `learner` 命令组；`src/api.rs`(ureq) |

线上数据（2026-12-29 查）：`/classes` 5 个，仅 `production-internship-1`=running，其余 4 个 recruiting；`/learners` 7；`/enrollments` 匿名 401（符合现状）。首试班：主 `production-internship-1`，副 `ai-programming-1`。

## 1. 目标技术架构（实现锚点）

四端 + 统一 provider；班委写操作经「班级成员角色 + 班级级授权」，不引入全局班委 admin。

```
Studio(Flutter, 班委主工作台/教师监督) ──┐
Lite(React, 公开只读 + 学员本人只读) ──┼──> provider (Go, 根路径 REST) ──> JSON/OSS 快照; Gitea raw(作品)
cli(Rust, 只读/运维) ─────────────────┘            └──> 身份云 token/sub
```

### 1.1 新增领域契约（provider，兼容增量，不动 toolkit 三语言包）

**ClassMembership（班级角色/任期，独立资源；不写进 `Learner.note`、不塞进 Enrollment）**

- 字段：`id`、`class_id`、`learner_id`、`role`（`monitor`/`vice_monitor`/`study_committee`/`committee`/`assistant`/`representative`/`member`）、`duty[]`（动作域，空=角色默认）、`term_start`/`term_end`、`status`（`appointed`/`active`/`ended`/`revoked`）、`appointed_by`、`created_at`/`updated_at`。
- 端点：`GET /classes/{id}/memberships`、`POST /classes/{id}/memberships`（管理员/教师任命）、`PATCH /memberships/{id}`、`GET /me/memberships`（身份云 `sub`→Learner）。
- 关系：Enrollment 管学籍，Membership 管角色，不互替。

**Assignment / Submission（作业循环）**

- Assignment：`id/class_id/title/brief/due_at/status/created_by/时间戳`。
- Submission：`id/assignment_id/learner_id/url/note/submitted_at/review_state/review_note` + 核对派生 `matched/duplicate/outside_roster`。
- 核对为服务端纯函数：名字 trim + 全半角/大小写归一；输出未交/已交/重复（同 learner 多次只算最新并标 duplicate）/名单外三类+一列。
- issue/PR 仅存 `ref` 字符串，不实现研发治理状态机。

**MeetingNote（周会纪要/交接）**

- `id/class_id/week/body/todos[{owner,due,done}]/created_by/时间戳`；支持列表与 Markdown 导出字段。
- 交接用 membership 批量 end + 新一届任命；审计先用快照内事件记录（actor/动作/时间），不引入独立审计库。

### 1.2 鉴权模型

- 现有：Bearer + 身份云 `/userinfo`，`role=admin` 判全局管理员（教师/运营）。
- 新增：班级级判定 `authorize(learner, class_id, action)`——命中该班 active membership 且 action ∈ 角色 duty（或教师/管理员）。
- 状态码：匿名写 `401 authorization_required`；跨班/越权/非授权任命 `403`；slug/幂等冲突 `409`；错误体沿用 `{error:{code,message}}`，新 code 用 snake_case。
- 班委**不获得**全局 admin token；任命、改角色、跨班、规则外裁决仅教师/管理员。

### 1.3 端位技术边界

- **Studio**：班委全部管理界面（登录/角色路由、作业核对台、班务配置器、纪要、交接）+ 教师监督/配置；一个 Flutter 客户端按角色渲染。Web 优先，窄屏/平板自适应。
- **Lite**：不加管理路由；仅在 provider 学员自助读端点就绪后，`我的` 页只读展示本人报名/提交/评审；保留公开只读守卫测试。
- **cli**：`v0.1.0` learner/artifact 只读核心；`v0.1.1` 巡检/archive；班委只读摘要随 T3 端点以新增子命令加入；不做写操作。

## 2. 预发布列车总览（技术批次 → 支撑的正式业务版）

> 技术批次 T1–T4 是**实现/预发布节奏**；它们映射到 ROADMAP §4 的正式业务版，但**不是 1:1 发版号**。一个正式版由若干 alpha/beta 列车累积，业务验收通过后由用户发令切正式。

| 技术列车 | 预发布建议号（provider / studio） | 技术目标（完成定义） | 支撑的正式业务版 |
| :-- | :-- | :-- | :-- |
| **T1 身份角色** | provider `v0.1.2-alpha.N`；studio `studio/v0.1.2-alpha.N` | ClassMembership 模型/存储/端点、`/me/memberships`、班级鉴权中间件；Studio 登录+角色路由+成员管理页 | `v0.1.2` 的前置（与 T2 共同支撑） |
| **T2 作业闭环** | provider `v0.1.2-beta.N`；studio `studio/v0.1.2-beta.N`；lite 可选 `lite/v0.1.1-alpha/beta` | Assignment/Submission + 核对纯函数 + 学员自助读；Studio 作业台/核对/评审公示；真实脏数据核对正确 | **正式 `v0.1.2`：班委独立收齐核对一次作业** |
| **T3 班务+纪要** | provider `v0.1.3-alpha/beta`；studio `studio/v0.1.3-alpha/beta`；cli `v0.1.1` | 班务配方配置器（端侧优先）、MeetingNote 端点/编辑器/导出、cli 只读摘要 | **正式 `v0.1.3`：每周节奏自转** |
| **T4 监督交接** | provider `v0.1.3`/`v0.1.4` 预发布；studio `studio/v0.1.4-alpha/beta` | 审计时间线、个案队列、交接/批量授权回收、班助总结、托管动作收口 | **正式 `v0.1.4`：换届不丢摊** |
| **T5 复制标准化**（远景） | 视范围进 `v0.2.0-alpha` | 班级运营标准包/模板、第二个班套用所需多班隔离与复制能力 | **正式 `v0.2.0`：班级运营可复制** |

> Studio 历史 tag `studio/v0.1.1` 已占用，班委列车从 `studio/v0.1.2-alpha` 起；`pubspec 1.0.0+1` 与 `0.1.x` 口径统一若需重置留 `studio/v0.2.0`。provider 已正式 `v0.1.1`，新功能走 `v0.1.2` 兼容线（不续 `v0.1.1-alpha`，因该序列已终止）。

## 3. 各列车技术任务（可勾选）

### T1 身份与班级角色

**provider**
- [ ] `internal/domain` 增 `ClassMembership`（本地扩展类型，参照 LearnArtifact 模式 + 字段集对照测试）。
- [ ] store 增 membership 快照读写（与现有 Persister/SnapshotStorage 同构，旧快照零值兼容）。
- [ ] handler + router：4 个 memberships 端点；`/me/memberships` 接身份云 `sub`。
- [ ] 鉴权辅助 `authorize` + 单元测试：角色/duty 矩阵、跨班 403、匿名 401、任命非管理员 403、任期 ended/revoked 失效。
- [ ] 写审计字段 `actor_id/created_at/updated_at`；API 参考补端点与错误码；网关路由登记材料。
- [ ] 闸门：`gofmt -l` 无输出、`go vet ./...`、`go test ./...`。

**studio**
- [ ] 身份云登录/token 注入（复用现有 AdminApi 鉴权）；`MembershipApi.me()` 与模型/JSON 容错。
- [ ] 按角色的路由/导航守卫：班委工作台骨架、教师管理区、无角色无管理入口；401/403 态。
- [ ] 成员角色管理页：列表/任命/改期/回收，对接端点；`flutter analyze` + `flutter test`。

### T2 作业循环最小闭环

**provider**
- [ ] Assignment/Submission 模型、store、端点（CRUD + 列表按 class/assignment）；班委写接 T1 `authorize`。
- [ ] 核对纯函数 `Reconcile(roster, submissions)` + 表驱动测试（空格/全半角/重复/空名单/乱序/名单外）。
- [ ] 学员自助只读端点（仅本人报名/提交/评审）供 lite；不泄漏他人 `note`。
- [ ] issue/PR `ref` 字段；迁移子命令（如需新集合）幂等、dry-run、备份。

**studio**
- [ ] 作业列表/布置表单；提交录入与粘贴；核对结果四列视图（未交/已交/重复/名单外）+ 人工改判留痕。
- [ ] 评审状态与公示视图；issue/PR 引用登记/外链；操作审计。
- [x] 粘贴解析与核对结果展示（`roster_parse` + `AssignmentBoardPage`，beta.1 已上线）；窄屏/平板走查。

### T2.5 正式 v0.1.2 验收收口（2026-12-29 用户定：测试客观验收 + 用户指南）

**集成测试（provider，`go test` + `httptest` 全路由）**
- [x] 完整业务闭环：建班→任命班委→班委布置作业→学员提交→reconcile 四分类→POST review 评审→（公示只读投影）全链路 200/201。
- [x] 鉴权矩阵：匿名写 401、跨班班委 403、非班委学员写 403、ended/revoked 任期失效、学员只能写本人提交。
- [x] FC 兼容契约：POST 动作别名（membership update、submission review）与原 PATCH 行为一致；CORS 预检放行 GET/POST/PATCH/DELETE。
- [x] 脏数据核对表驱动：全/半角空格、大小写、重复只计最新、名单外、空名单、乱序（domain 既有测试 + 集成 reconcile 重复计数）。

**端到端测试（Studio，`flutter test` widget/integration）**
- [x] 班委登录后作业台关键用户流程（布置/粘贴名单与提交/看到正确四分类结果）：`assignment_board_test.dart` 5 例（mock client）。
- [x] 未登录显示登录页、无角色显示无权限页（既有 `admin_test`/角色路由测试覆盖）、401/403/校验错误的可见反馈（403 与空名单用例）。
- [ ] 人工改判/评审/公示 UI（随 beta.3/rc 补齐后）的交互测试。

**用户指南（随 v0.1.2 发布）**
- [x] Studio 班委步骤：登录、确认班级身份、布置、从飞书复制名单/提交、核对、处理未交与名单外；数据一次性计算、重复口径、入口 `learn.cloud.quanttide.com`：`src/studio/doc/guide/committee-assignment.md` + 应用内帮助弹窗。
- [x] 管理员首次任命班委步骤（qtcloud-auth 账号绑定 learner、任命、任期、POST 结束任期）。
- [x] 指南落点 Studio `doc/guide/`，应用内帮助对话框给路径；不含凭据。

**发布**
- [ ] 剩余：人工改判/评审/公示 UI（决定是否纳入 v0.1.2 或顺延 v0.1.3）、网关路由登记、rc 证据汇报；正式 `v0.1.2` tag 与生产发布由用户发令。

**lite（可选，只读）**
- [ ] `我的`页接学员自助读端点展示本人状态；无管理控件；保留只读守卫与 390px 回归；`npm lint/test/build`。

### T3 班务工具箱 + 周会纪要

**studio**
- [ ] 配方配置器：收作业核对（复用 T2）、分派进度板、通知/催交三版、反馈归类、报名问卷差集；选项实时改写提示词（对输出做 diff 测试）、一键复制；端侧 localStorage 优先、敏感数据不上传。
- [ ] MeetingNote 编辑器/列表：周模板、待办 owner/due/done、Markdown 导出、与作业待办轻关联；文案来源标注。

**provider**
- [ ] MeetingNote 模型/端点/存储；导出所需字段；（可选）班务工具默认不入库，仅存必要纪要。

**cli**
- [ ] `artifact check-links/archive`（`v0.1.1`，管理员）；班委只读摘要子命令（本班作业/提交/纪要）随端点新增；mock HTTP 测试与退出码。

### T4 监督、个案与交接

**studio**
- [ ] 监督审计视图（跨班循环/异常/纪要/阻塞/issue·PR/任期时间线）。
- [ ] 规则外个案队列与裁决回写；班助跨周总结（需求→原型仅引用）。
- [ ] 换届交接向导：清单导出、确认、批量 end 旧 membership + 任命新一届、权限回收核对。
- [ ] 作品托管动作 `check-links/check-content/archive`、编辑/授权、slug 409 提示；学员详情-作品区。

**provider**
- [ ] 审计事件查询；个案裁决字段/端点；批量交接操作（管理员授权）；托管动作对齐 v0.1.1。

### T5 复制标准化（远景，另立）

- [ ] 多班模板/标准包数据结构与一键建班；跨班隔离与权限模板；在副试班 `ai-programming-1` 验证。视破坏性决定是否进 `v0.2.0`。

## 4. 预发布节奏与工程闸门

1. **alpha**：契约/字段/端点/鉴权在真实代码中迭代，允许连发与修正；每个 alpha 必须本地闸门绿、可部署到预发布并线上回读核心路径；不承诺稳定。
2. **beta**：契约冻结，只修缺陷与体验；用主试班真实（脱敏）数据验证业务闭环与安全边界；完成对应 ROADMAP 正式版业务验收所需证据。
3. **rc（可选）**：只修阻塞、冻结回归；上一轮 v0.1.1 曾跳过 RC，是否设置由发布时风险与用户决定。
4. **正式**：满足 ROADMAP §5 准入且用户发令；改版本字段 + CHANGELOG + tag（一条一推），盯 CI/部署，线上回读；随后三层 submodule 推送走 `repo-family-push`。
5. **每端闸门命令**：
   - provider：`gofmt -l ./...`（无输出）、`go vet ./...`、`go test ./...`。
   - studio：`flutter analyze`、`flutter test`、`flutter run -d chrome` 手工走查。
   - lite：`npm run lint`、`npm test`、`npm run build` + 390×844 真浏览器回归。
   - cli：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test`。

## 5. 阻塞缺陷（命中即不得切对应正式版）

1. 班委越权写非本班数据、拿到全局 admin token，或写无身份/无审计。
2. 公开响应泄漏 `note/user_id/手机号/名单`；lite 出现管理写控件。
3. 敏感名单被默认上传/公开，或第三方链接失效且无回退致核心流程不可用。
4. 核对把「名单外」并入「未交」、重复计数错误，或与人工复核不一致。
5. 换届后过程记录/权限丢失，重新依赖班委私人记忆/本地文件。
6. 未授权公开含真实学员姓名的作品/纪要到公开仓或 GitHub。
7. provider 迁移在真实快照上非幂等、损坏或不可回滚（迁移前备份快照）。

## 6. 发布与平台事项

- 预发布 tag 触发真实部署：发布后必须线上回读（FC/网关/OSS bundle），冷启动 502 按既有重试判，不把一次 504 当故障。
- 新路由（memberships/assignments/submissions/notes/me）需在跨仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh` 登记并回读；生产网关变更与 terraform apply 需用户发令。
- 存储纪律：状态进 RDS/快照、Git/POSIX 进 NAS、静态资产与备份进 OSS+CDN；环境物理隔离；作品仍按请求从 Gitea 读取，不静态复制。
- 学生「回流」站仅作需求探针/交互参照，不照抄配方、不改其站；吸收具体做法前确认作者与授权。
