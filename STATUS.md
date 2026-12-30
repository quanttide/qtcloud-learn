# qtcloud-learn 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-learn
> 最新提交：见 `git log -1`
> 版本记录：`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，发布历史见各端 `CHANGELOG.md`。

## Scope 状态

| Scope | 当前版本 | 状态 | 最近部署与回读 |
| :-- | :-- | :-- | :-- |
| Provider (`src/provider`) | `v0.2.0-beta.2`（预发布） | tag `provider/v0.2.0-beta.2`；`internal/version/version.go` = `0.2.0-beta.2`；提交记录不再返回上一代评审字段 `review_state` / `review_note`，并清掉上一代遗留的未用错误码 | Deploy Provider run `52744737984` success（Build & Push Image、Terraform Apply）；线上只读回读 `/healthz`=200、`/classes`=200 且不含上一代班级字段、`/classes/{id}/shared` 匿名 401、`/memberships` 与 `/me/memberships` 404；`go test ./... -count=1` 全绿（2026-12-30） |
| Studio (`src/studio`) | `v0.2.0-alpha.2`（预发布） | tag `studio/v0.2.0-alpha.2`；`pubspec.yaml` = `0.2.0-alpha.2+1`；旧原型、旧模型与旧指南已退役，界面与文档为班级工作空间口径 | Deploy Studio run `52738927053` success；线上 `version.json=0.2.0-alpha.2`、首页 200、`main.dart.js` 200；本地 `flutter analyze` 无问题、`flutter test` 17 项通过、Web release 构建通过（2026-12-30） |
| Lite (`src/lite`) | `v0.2.0-alpha.1`（预发布） | tag `lite/v0.2.0-alpha.1`；`package.json` = `0.2.0-alpha.1`；导航为 班级 / 作业 / 我的（作业为默认入口），接入登录、本班共享资源与本人提交 | Deploy Lite run `52740104132` success；线上 `/`、`/assignments/`、`/classes/`、`/me/` 均 200，产物 `index-BrhjkLBh.js` 与本机构建一致，含「我的作业」「登录学习云」「班级进度」，旧「本机身份」「学员作品清单」已不在产物中；本地 `npm run lint`、`npm test`（23 项）、`npm run build` 通过（2026-12-30） |
| CLI (`src/cli`) | `v0.2.0-alpha.1`（预发布） | tag `cli/v0.2.0-alpha.1`；`Cargo.toml` = `0.2.0-alpha.1`；无部署流水线，tag + Release 即发布 | 发布为 GitHub Release 预发布；验收由 tests 套件 pytest 跑通闭环；线上只读冒烟 `class list` 返回真实班级、未带 token 读 `shared get` 退出码 3（2026-12-30） |
| Docs (`docs/`) | `docs/v0.1.0-alpha.2`（文档站线） | 文档站 MyST 建站；本版按以学生为中心重写口径与四分区边界，新增 `docs/CONTRIBUTING.md` 并列入站点目录 | Deploy Docs run `52721892255` success；线上回读首页、`/contributing/`、四分区 200 且新文案命中、旧验收表与旧版本名括注消失（2026-12-30） |
| Tests (`tests/`) | `v0.2.0-alpha.3`（预发布） | tag `tests/v0.2.0-alpha.3`；版本号在根 `pyproject.toml`（项目名 `qtcloud-learn`）；pytest 套件分三类：闭环（alpha.1）、上一代契约退出（alpha.2）、本班共享资源与本人访问（alpha.3） | 仓库根 `pytest` 跑通 16 项（2026-12-30）；tests 无部署流水线，tag + Release 即发布；Studio/Lite 页面链路（真浏览器）尚未建 |

## 在飞预发布

- `tests/v0.2.0-alpha.3` 与 `provider/v0.2.0-beta.2` 已发布（预发布）：上一代契约退出与本班共享资源访问有验收覆盖；旧评审字段已从提交记录退出。下一步是 tests 的 `v0.2.0-beta.1`（真浏览器页面链路）。

## 线上数据事实（2026-12-30 核对）

- Provider 当前班级与作品：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业；17 件作品已关联作业。
- 当前提交数为 0；核对结果全部为未交。主试班还没有发生过一轮真实收作业。
- `v0.1.4-beta.5` 的阻塞修复（run `52551844729` success）已并入 `v0.1.4`：空列表经网关/FC 回读为 `[]`，网关 `assignment_id` 筛选生效。

## 当前文档与实现状态

- 根目录的正式版规划与预发布计划已按 v0.2.0「班级组织版」重排；代码、版本字段、tag 与部署未随规划变更。
