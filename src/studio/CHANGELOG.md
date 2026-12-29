# CHANGELOG

## [0.1.2-alpha.1] - 2026-12-29

### Added（班委主战场：登录 → 角色分流 → 工作台骨架）

- 身份云登录：`AuthApi` 走 qtcloud-auth `oauth/token`（password grant）并可拉 `/userinfo` 判平台 `role=admin`；新增可注入的内存 `AuthStore`（token/用户名，测试免插件；持久化留后续）。
- 班级角色：`ClassMembership` 模型（7 种角色中文标签、在任判定）、`MembershipApi`（`/me/memberships`、班级名单、任命、改任期，全部带 Bearer）与 `LearnersApi`（任命选学员）。
- 角色分流 `decideHome`：平台 admin → 现有 `AdminShell`；有在任班级角色 → 新增 `CommitteeBoardPage`（按班显示角色 Chip + 作业/工具/纪要/交接「待接入」占位）；无角色 → 无权限页。
- 成员管理 `MembersPage`：班级名单、任命底部弹层（选学员或手填 ID + 角色）、结束/恢复任期；对接 provider `v0.1.2-alpha.1` 新端点。
- 生产入口改为 `LearnStudioAdminApp → AdminEntry`（登录/加载/错误重试/退出）；保留 `AdminApp` 无登录外壳，既有后台测试不破坏。

### 验证

- `flutter analyze` No issues found；`flutter test` 19 全过（新增 6：角色分流 4 + AdminEntry 班委/无权限 2）。
- `flutter build web --release --target=lib/main_admin.dart` 成功（与 deploy-studio 同一构建命令）。

### 已知外部依赖 / 不在本批

- 真实班委账号需已在 qtcloud-auth 开通并由管理员在成员页任命；否则登录后落到无权限页（符合预期）。
- 本批未做 token 持久化（刷新需重登）、作业核对界面（随 provider `v0.1.2-beta.1`）、网关 membership 路由登记（发布收尾；部署期 `QTCLOUD_LEARN_API_URL` 需指向可达 provider，当前公网网关 membership 为 404）。

## [Unreleased]

### Added

- 成果仓库页（只读）：展示学生作品，支持按班级与学员筛选
- `LearnArtifact` 模型与 `AdminApi.fetchArtifacts`，请求 `GET /artifacts`

### Changed

- 后台 API 对齐学习云 provider：`GET /learners` 与 `GET /artifacts`，去掉 `/api` 前缀与 `/api/v1` 注释；响应按数组解析
- 后台菜单由概览 / 学员 / 立项改为概览 / 学员 / 成果；概览统计改为学员数 / 作品数 / 有作品学员
- 后台 `Learner` 模型对齐学习云字段（`id` / `user_id` / `name` / `badge` / `note`），学员表列改为学员 / 标识 / 计数 / 备注
- 移除无后端支撑的立项页与 `Application` 模型

### Removed

- 移除 LMS 后台「训练营」页及 Schedule / Task 相关 API 与模型（学习云旧接口已下线）

## [0.1.1] - 2026-08-17

### Changed

- LMS 后台网页标题更新（`web/index.html`）

## [0.1.0] - 2026-08-16

### Added

- LMS 管理后台首发（对应 tag `studio/v0.1.0`）：概览 / 学员 / 进度 / 立项 四页
- 独立入口 `lib/main_admin.dart`，与学员端（`main.dart`）分离部署，前后台各构建一个 HTML
- 学员管理（进度 / 立项）与立项管理（组队 / 删除 / 历史），对齐赵原型
- 部署 workflow：`studio/*` tag → Flutter Web 构建（`--target=lib/main_admin.dart`）→ OSS 桶（qtcloud-learn-studio）→ CDN（learn.cloud.quanttide.com）
