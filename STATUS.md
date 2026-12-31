# qtcloud-learn 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-learn
> 最新提交：见 `git log -1`
> 版本记录：`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，发布历史见各端 `CHANGELOG.md`。

## Scope 状态

| Scope | 当前版本 | 状态 | 最近部署与回读 |
| :-- | :-- | :-- | :-- |
| Provider (`src/provider`) | `v0.2.0-beta.3`（预发布） | tag `provider/v0.2.0-beta.3`；`internal/version/version.go` = `0.2.0-beta.3`；本班班级管理员可更新本班作品（关联/解除作业），不得改到别班、不得建档或删除 | Deploy Provider run `52911149267` success（Build & Push Image、Terraform Apply）；线上只读回读 `/healthz`=200、`/classes`=200、`/classes/{id}/shared` 匿名 401、`/memberships` 404；`go test ./... -count=1` 全绿（2026-12-31） |
| Studio (`src/studio`) | `v0.2.0-beta.1`（预发布） | tag `studio/v0.2.0-beta.1`；`pubspec.yaml` = `0.2.0-beta.1+1`；作品对话框「解除」按该作品编号解除关联，界面与指南为班级工作空间口径 | Deploy Studio run `52911154446` success；线上 `version.json=0.2.0-beta.1`、首页 200、`main.dart.js` 200；本地 `flutter analyze` 无问题、`flutter test` 17 项通过、Web release 构建通过（2026-12-31） |
| Lite (`src/lite`) | `v0.2.0-beta.1`（预发布） | tag `lite/v0.2.0-beta.1`；`package.json` = `0.2.0-beta.1`；导航为 班级 / 作业 / 我的（作业为默认入口），旧 `?learner=` 档案入口退役、旧 `/works` 改写地址到班级页 | Deploy Lite run `52931826400` success（Terraform Apply、Build Web & Deploy to OSS）；线上 `/`、`/assignments/`、`/classes/`、`/me/`、`/learners/stu-jia/`、`/works/` 均 200，产物 `index-Cw-SuUNP.js` 与本机构建一致，旧「学习者公开档案」「本机身份」已不在产物中；本地 `npm run lint`、`npm test`（26 项）、`npm run build` 通过（2026-12-31） |
| CLI (`src/cli`) | `v0.2.0-beta.1`（预发布） | tag `cli/v0.2.0-beta.1`；`Cargo.toml` = `0.2.0-beta.1`；权限类错误多打一行中文提示，README 补齐命令清单、退出码表与 AI 调用示例；无部署流水线，tag + Release 即发布 | 发布为 GitHub Release 预发布；线上只读冒烟 `class list --json` 返回真实班级、`class get` 存在与不存在分别退出码 0/5、未带 token 读 `shared get` 退出码 3（2026-12-31）；`cargo fmt --check`、`clippy -D warnings`、`cargo test`（4 项）全绿；跨平台构建未做（无发布流水线） |
| Docs (`docs/`) | `docs/v0.1.0-alpha.2`（文档站线） | 文档站 MyST 建站；本版按以学生为中心重写口径与四分区边界，新增 `docs/CONTRIBUTING.md` 并列入站点目录 | Deploy Docs run `52721892255` success；线上回读首页、`/contributing/`、四分区 200 且新文案命中、旧验收表与旧版本名括注消失（2026-12-30） |
| Tests (`tests/`) | `v0.2.0-beta.2`（预发布） | tag `tests/v0.2.0-beta.2`；版本号在根 `pyproject.toml`（项目名 `qtcloud-learn`）；pytest 套件五类：闭环、旧契约退出、本班共享资源与本人访问、Lite 学员链路真浏览器、Studio 管理链路真浏览器 | 仓库根 `pytest` 跑通 26 项（含 10 项无头 Chromium 页面用例，2026-12-31）；tests 无部署流水线，tag + Release 即发布 |

## 在飞预发布

- `tests/v0.2.0-beta.2`、`studio/v0.2.0-beta.1`、`provider/v0.2.0-beta.3`、`lite/v0.2.0-beta.1` 已发布（预发布）：两条页面链路的真浏览器验收已建；旧链接收口（`?learner=` 退役、`/works` 改写地址）并有验收覆盖。

## 线上数据事实（2026-12-30 核对）

- Provider 当前班级与作品：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业；17 件作品已关联作业。
- 当前提交数为 0；核对结果全部为未交。主试班还没有发生过一轮真实收作业。
- `v0.1.4-beta.5` 的阻塞修复（run `52551844729` success）已并入 `v0.1.4`：空列表经网关/FC 回读为 `[]`，网关 `assignment_id` 筛选生效。

## 当前文档与实现状态

- 根目录的正式版规划与预发布计划已按 v0.2.0「班级组织版」重排；代码、版本字段、tag 与部署未随规划变更。
