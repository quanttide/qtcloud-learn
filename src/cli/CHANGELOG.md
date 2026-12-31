# CHANGELOG

## [0.2.0-beta.1] - 2026-12-31（预发布）

### Added

- 权限类错误多打一行中文提示（`api::hint_for`）：`admin_required` 说明哪些动作只归平台管理员，`class_forbidden` 说明班级管理员只在自己被授权的班级内操作，`authorization_required` 提示传 token 的方式；退出码不变，脚本仍按退出码分支。
- README 补齐命令清单（每条命令能做什么、归谁）、退出码表与 AI 调用示例（建班 → 建档 → 导入学籍 → 授予 → 布置 → 补录 → 核对 → 处理例外，并按退出码分支）。

### Changed

- 版本号 `0.2.0-beta.1`；原计划 `alpha.2` 的文档收口并入本批。
- 命令面复核：当前只保留 v0.2.0 的内部管理命令（班级、管理员授权、学籍、作业、提交、核对、例外、作品、本班共享资源、学习者与版本），没有上一代只读命令、旧字段、旧参数或旧别名可移除。

### 发布记录（2026-12-31）

- tag `cli/v0.2.0-beta.1`；`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test`（4 项）全绿。
- 线上只读冒烟：`class list --json` 返回真实班级（退出码 0）；`class get production-internship` 成功、`class get no-such-class` 退出码 5；未带 token 读 `shared get` 退出码 3 并给出 token 提示。
- 跨平台构建未做：本仓没有 CLI 发布流水线，本机只装了 linux 目标，三平台产物留待建流水线后补。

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
