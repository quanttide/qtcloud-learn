# provider TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前状态

- 正式基线：`provider/v0.1.4`（`internal/version/version.go` = `0.1.4`，tag `provider/v0.1.4`）；最新部署 run `52554675708` success。
- `v0.1.4` 已正式发布（内部班级管理基线）；学员 Studio 提交作为过渡验收路径保留，v0.2.0 迁出。
- 阻塞修复证据：`v0.1.4-beta.5` 已发布 run `52551844729` success；空列表 `GET /classes/production-internship/assignments` 与 `/assignments/asn-1/submissions` 经网关/FC 回读为 `[]`；网关 `assignment_id` 筛选线上回读 `asn-1`=5、`asn-2`=1、`asn-8`=3。
- 线上事实：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业、17 件作品已关联；当前提交数为 0，核对结果全为未交——v0.1.4 正式版发布后需主试班跑一轮真实作业观察。
- 预发布规则：alpha/beta 本地闸门绿后发布并回读；rc.1、正式 tag、生产网关变更、生产数据迁移、三层指针需用户发令。

## v0.1.4 正式版

- **当前状态**：已正式发布（用户指令“0.1.4 继续正常发”，跳过 rc.1）；tag `provider/v0.1.4`（commit `7911273`），Deploy Provider run `52554675708` success；线上回读 `production-internship` 作业 `[]`、`asn-1` 提交 `[]`、`assignment_id` 筛选生效。
- **范围**：内部班级管理基线——班级工作空间、作业与作品关联、学籍对账、例外处理；学员 Studio 提交为过渡验收路径；角色简化到学生/班级管理员。
- **出口判据**：provider 闸门全绿；集成/端到端/指南验收；线上回读；用户正式发令（本轮已发令）。
- **非目标**：不新增账号绑定/换绑/解绑接口或写入链路（归 qtclass）；不接课程云/课时；不保留粘贴核对；不做评审/公示/issue/PR 登记。

## 下一正式版 v0.2.0（破坏性更新，待用户发令启动预发布）

目标：学习云收敛为内部管理；普通学员与业务主数据关系归 qtclass；下线历史兼容，只保留单一新契约。初始预发布计划：

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1` | 契约清理：角色只留 `admin` / `member`，删历史细角色/Duty 兼容；删除旧字段、旧公开筛选、别名与 `cmd/migrate` 历史迁移子命令 | 旧角色写入、旧字段/入口按新契约明确失败；`go test ./...` 全绿 |
| `v0.2.0-alpha.2` | 身份与学员入口：按 qtclass provider 主数据关系接口读取身份关系，删 `Learner.user_id` 旧登录映射/写入兼容；移出学员自助提交与本人状态路径 | qtclass 契约联调通过；旧学员路径明确 404/410；不留双读 |
| `v0.2.0-beta.1` | 内部管理验收：管理员登记提交、学籍对账、例外、作品关联闭环；文档与网关收尾 | 集成/端到端/用户指南验收；线上回读；旧契约回归测试失效 |
| `v0.2.0-rc.1` | 只修阻塞、冻结回归 | 用户发令后发布 |
| `v0.2.0` | 正式版 | 用户发令后切版本/tag/部署/三层指针 |

### v0.2.0 任务清单

- [ ] **角色兼容清理**：只保留 `ClassRoleAdmin` 与 `ClassRoleMember`（学生）；删除 `monitor` / `vice_monitor` / `study_committee` / `committee` / `assistant` / `representative` 与 `Duty` 默认动作域兼容分支；旧角色写入必须拒绝。
- [ ] **身份/账号绑定清理**：依赖 qtclass provider 的单一主数据关系契约；删除 `Learner.user_id` 旧登录映射、按 `sub` 查 Learner 的旧路径与 `POST /admin/enrollments` 的旧 `user_id` 分支；不留双读；读取契约未落地前不内建绑定。
- [ ] **旧契约清理**：删除只为旧快照/旧客户端服务的字段、公开读筛选、别名与 `cmd/migrate` 历史迁移子命令；数据迁移/历史数据补丁类业务数据归 qtclass provider（学习云不内置，qtadmin 暂不规划）；确认无兼容层残留。
- [ ] **学员日常入口迁出**：移除学员自助提交/本人作业与状态旧路径；学习云只保留内部管理接口与公开读；旧学员端点在 provider 与网关按新契约返回明确 404/410。
- [ ] **内部管理登记能力**：管理员/班级管理员可在作业下为其学籍学员登记提交（`POST /assignments/{id}/submissions` 的管理侧语义），供核对与例外处理使用；不得新增学员自填学号入口。
- [ ] **测试与文档**：删除旧兼容测试，新增“旧角色/旧字段/旧账号绑定/旧路径明确失败”的契约测试；更新 API 文档与 CHANGELOG 迁移说明；`gofmt` / `go vet` / `go test` 全绿；发布并线上回读。

### 外部依赖

- qtclass provider 提供账号—学员主数据关系读取契约（具体字段与鉴权在 qtclass 侧定义）；学习云只读消费，不写绑定数据。

## v0.1.4 预发布历史（事实）

- 已发布 `provider/v0.1.4-alpha.1`（账号提交底座）、`alpha.2`（学籍对账）、`alpha.3`（例外处理）、`beta.3`（角色极简化）、`beta.4`（作品关联作业）、`beta.5`（空列表阻塞修复）。详情见 `CHANGELOG.md`。