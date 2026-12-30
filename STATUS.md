# qtcloud-learn 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-learn
> 最新提交：见 `git log -1`
> 版本记录：`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，发布历史见各端 `CHANGELOG.md`。

## Scope 状态

| Scope | 当前版本 | 状态 | 最近部署与回读 |
| :-- | :-- | :-- | :-- |
| Provider (`src/provider`) | `v0.2.0-beta.1`（预发布，内部管理验收） | tag `provider/v0.2.0-beta.1`；`internal/version/version.go` = `0.2.0-beta.1`；本批无接口改动，闭环经 CLI 真实接入验收 | Deploy Provider run `52735174904` success；线上只读回读 `/healthz`=200、`/classes`=200、`/classes/{id}/shared` 匿名 401、`/memberships` 404；闭环证据为 `bash tests/accept-provider.sh` 输出 ACCEPT OK（2026-12-30） |
| Studio (`src/studio`) | `v0.2.0-alpha.1`（预发布） | tag `studio/v0.2.0-alpha.1`；`pubspec.yaml` = `0.2.0-alpha.1+1`；页面为统一班级工作空间，含管理员授权页与补录提交入口 | Deploy Studio run `52737867018` success；线上 `version.json=0.2.0-alpha.1`、首页 200、`main.dart.js` 200、平台 `/me/admin-classes` 匿名 401、旧 `/me/memberships` 与 `/memberships` 404；本地 `flutter analyze` 无问题、`flutter test` 28 项通过、Web release 构建通过（2026-12-30） |
| Lite (`src/lite`) | `v0.1.0` | 已发布正式版；tag `lite/v0.1.0`；`package.json` = `0.1.0` | 部署 `lite.learn.cloud.quanttide.com`；当前为底部三 Tab：班级 / 作品 / 我的，「我的」是本机身份选择，不是登录班级成员访问 |
| CLI (`src/cli`) | `v0.2.0-alpha.1`（预发布） | tag `cli/v0.2.0-alpha.1`；`Cargo.toml` = `0.2.0-alpha.1`；无部署流水线，tag + Release 即发布 | 发布为 GitHub Release 预发布；验收 `bash tests/accept-provider.sh` 输出 ACCEPT OK；线上只读冒烟 `class list` 返回真实班级、未带 token 读 `shared get` 退出码 3（2026-12-30） |
| Docs (`docs/`) | `docs/v0.1.0-alpha.2`（文档站线） | 文档站 MyST 建站；本版按以学生为中心重写口径与四分区边界，新增 `docs/CONTRIBUTING.md` 并列入站点目录 | Deploy Docs run `52721892255` success；线上回读首页、`/contributing/`、四分区 200 且新文案命中、旧验收表与旧版本名括注消失（2026-12-30） |
| Tests (`tests/`) | 无独立版本/tag | `tests/accept-provider.sh` 已建立：CLI 驱动本地真实 provider 跑 v0.2.0 闭环 | 脚本 2026-12-30 运行通过（ACCEPT OK）；Studio/Lite 页面链路尚未建 |

## 在飞预发布

- `studio/v0.2.0-alpha.1` 已发布（预发布）：Studio 统一班级工作空间已上线。Lite 的 `v0.2.0` 批次未启动；Studio 下一批为 `studio/v0.2.0-alpha.2`（文案切换与旧原型退役）。

## 线上数据事实（2026-12-30 核对）

- Provider 当前班级与作品：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业；17 件作品已关联作业。
- 当前提交数为 0；核对结果全部为未交。主试班还没有发生过一轮真实收作业。
- `v0.1.4-beta.5` 的阻塞修复（run `52551844729` success）已并入 `v0.1.4`：空列表经网关/FC 回读为 `[]`，网关 `assignment_id` 筛选生效。

## 当前文档与实现状态

- 现行 Studio 指南与 `src/studio/doc` 的实验室原型仍描述了上一代界面与说法；其重写/退役在 v0.2.0 计划内，尚未执行。
- 根目录的正式版规划与预发布计划已按 v0.2.0「班级组织版」重排；代码、版本字段、tag 与部署未随规划变更。
