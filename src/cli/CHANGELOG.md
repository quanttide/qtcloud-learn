# CHANGELOG

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### 发布记录（2026-12-30）

- tag `cli/v0.2.0-alpha.1`（commit `59e20a9`），GitHub Release 预发布；CLI 无部署流水线（本地工装，随 tag 发布）。
- 验收：`bash tests/accept-provider.sh` 起身份替身与本地真实 provider 跑完 provider v0.2.0 闭环并输出 ACCEPT OK；线上只读冒烟 `class list` 返回真实班级、未带 token 读 `shared get` 退出码 3。

### Added

- 内部管理完整命令面：`class`（列表、查看、新建、局部更新、删除）、`admin`（读某班授权、授予、收回、我的被授权班级）、`enrollment`（读名单、按名单导入、学籍列表）、`assignment`（列表、查看、布置）、`submission`（提交列表、管理员补录、本人提交列表）、`reconcile show`（学籍核对）、`exception`（列表、逐条处理）、`artifact`（列表、查看、新建、局部更新含关联作业、删除）、`shared get`（本班共享资源：作品、学员公开档案、班级进度）、`learner`（新增局部更新与删除）。
- 统一 API 客户端：`--base-url` > `QTCLOUD_LEARN_API_BASE` > 线上网关；`--token` > `QTCLOUD_LEARN_TOKEN` 注入 Bearer；`--json` 输出 provider 原始结果；错误按统一错误体 `{error:{code,message}}` 解析，退出码 0 成功、1 一般、3 未登录、4 无权限、5 不存在、6 冲突。
- 删除、收回等不可逆写命令要求 `--confirm`。
- `tests/accept-provider.sh`：起身份替身与本地真实 provider，用 CLI 命令走完 v0.2.0 整轮闭环，作为 provider beta 验收接入。

## [Unreleased]

### Changed

- Learner 子命令改为 `user_id` / `name` / `badge` / `note`，移除 `schedule_id`
- 领域模型对齐“Class / Enrollment / Learner / LearnArtifact”，文档更新

### Removed

- 移除旧 Completion、Import（Schedule / Task 种子）子命令；旧接口已从 provider 下线
- 移除已从 provider 砍掉的子命令：student / class / enrollment / progress / assessment

## [0.1.0] - 2026-08-01

### Added

- 学员侧子命令：student / class / enrollment / progress / assessment（承接 `qtcloud-course` cli 规划能力）
- Provider API 客户端（ureq，`/api/v1` 前缀，`--base-url` 可配置）
- 集成测试：进程内迷你 provider（内存 CRUD）端到端验证各子命令

## [0.0.1] - 2026-08-01

### Added

- CLI 入口，`version` 子命令
