# qtcloud-learn 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-learn
> 最新提交：见 `git log -1`
> 版本记录：`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，发布历史见各端 `CHANGELOG.md`。

## Scope 状态

| Scope | 当前版本 | 状态 | 最近部署与回读 |
| :-- | :-- | :-- | :-- |
| Provider (`src/provider`) | `v0.2.0-alpha.2`（预发布） | tag `provider/v0.2.0-alpha.2`；`internal/version/version.go` = `0.2.0-alpha.2`；退出提交评审、课时完成度、自助登记学籍与班级课程/展示字段 | Deploy Provider run `52729924603` success；线上回读 `/healthz`=200、`/classes`=200 且无 `course`/展示字段、旧 `/memberships`、评审、课时完成度、自助登记学籍经网关 404，新授权与补录路由匿名 401；网关登记见 `quanttide-platform` commit `3ee338b` 与 `9b51e10`（2026-12-30） |
| Studio (`src/studio`) | `v0.1.4` | 已发布正式版；tag `studio/v0.1.4`；`pubspec.yaml` = `0.1.4+1` | Deploy Studio run `52554676084` success；`version.json=0.1.4`、受保护端点匿名 401、浏览器渲染登录页正常 |
| Lite (`src/lite`) | `v0.1.0` | 已发布正式版；tag `lite/v0.1.0`；`package.json` = `0.1.0` | 部署 `lite.learn.cloud.quanttide.com`；当前为底部三 Tab：班级 / 作品 / 我的，「我的」是本机身份选择，不是登录班级成员访问 |
| CLI (`src/cli`) | `0.0.1` 骨架 | 无正式 tag、无发布流水线；当前只有 `version` + `learner` 命令组 | 尚未线上部署 |
| Docs (`docs/`) | `docs/v0.1.0-alpha.2`（文档站线） | 文档站 MyST 建站；本版按以学生为中心重写口径与四分区边界，新增 `docs/CONTRIBUTING.md` 并列入站点目录 | Deploy Docs run `52721892255` success；线上回读首页、`/contributing/`、四分区 200 且新文案命中、旧验收表与旧版本名括注消失（2026-12-30） |
| Tests (`tests/`) | 无独立版本/tag | scope 特殊文件已就位；跨端 E2E 套件尚未建立 | 尚无跨端用例可跑 |

## 在飞预发布

- `provider/v0.2.0-alpha.2` 已发布（预发布）；`v0.2.0` 四端列车其余端未启动，下一批为 provider `v0.2.0-alpha.3`。

## 线上数据事实（2026-12-30 核对）

- Provider 当前班级与作品：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业；17 件作品已关联作业。
- 当前提交数为 0；核对结果全部为未交。主试班还没有发生过一轮真实收作业。
- `v0.1.4-beta.5` 的阻塞修复（run `52551844729` success）已并入 `v0.1.4`：空列表经网关/FC 回读为 `[]`，网关 `assignment_id` 筛选生效。

## 当前文档与实现状态

- 现行 Studio 指南与 `src/studio/doc` 的实验室原型仍描述了上一代界面与说法；其重写/退役在 v0.2.0 计划内，尚未执行。
- 根目录的正式版规划与预发布计划已按 v0.2.0「班级组织版」重排；代码、版本字段、tag 与部署未随规划变更。
