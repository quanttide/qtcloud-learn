# qtcloud-learn 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-learn
> 最新提交：见 `git log -1`
> 版本记录：`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，发布历史见各端 `CHANGELOG.md`。

## Scope 状态

| Scope | 当前版本 | 状态 | 最近部署与回读 |
| :-- | :-- | :-- | :-- |
| Provider (`src/provider`) | `v0.2.0-beta.4`（预发布） | tag `provider/v0.2.0-beta.4`；`internal/version/version.go` = `0.2.0-beta.4`；本人报名端点 `POST /classes/{id}/enrollments`（登录即报名入班：身份只取令牌、请求体只收空 JSON，首次 201 建档学习者并记学籍，重复 200 幂等，非招生班 409、未知班 404、未定义字段 400） | Deploy Provider run `52949136552` success（Build & Push Image、Terraform Apply）；线上回读公网匿名 `POST /classes/vibe-coding/enrollments` 401（网关已登记，路由已通）、带真令牌打未知班 `probe-nonexistent-class` 404 `class_not_found`；真实招生班的首次报名改由 tests 端到端测试模拟（本地真栈，不往线上写数据）；`go test ./... -count=1` 全绿（2026-12-31） |
| Studio (`src/studio`) | `v0.2.0-beta.1`（预发布） | tag `studio/v0.2.0-beta.1`；`pubspec.yaml` = `0.2.0-beta.1+1`；作品对话框「解除」按该作品编号解除关联，界面与指南为班级工作空间口径 | Deploy Studio run `52911154446` success；线上 `version.json=0.2.0-beta.1`、首页 200、`main.dart.js` 200；本地 `flutter analyze` 无问题、`flutter test` 17 项通过、Web release 构建通过（2026-12-31） |
| Lite (`src/lite`) | `v0.2.0-beta.1`（预发布） | tag `lite/v0.2.0-beta.1`；`package.json` = `0.2.0-beta.1`；导航为 班级 / 作业 / 我的（作业为默认入口），旧 `?learner=` 档案入口退役、旧 `/works` 改写地址到班级页 | Deploy Lite run `52931826400` success（Terraform Apply、Build Web & Deploy to OSS）；线上 `/`、`/assignments/`、`/classes/`、`/me/`、`/learners/stu-jia/`、`/works/` 均 200，产物 `index-Cw-SuUNP.js` 与本机构建一致，旧「学习者公开档案」「本机身份」已不在产物中；本地 `npm run lint`、`npm test`（26 项）、`npm run build` 通过（2026-12-31） |
| CLI (`src/cli`) | `v0.2.0-beta.1`（预发布） | tag `cli/v0.2.0-beta.1`；`Cargo.toml` = `0.2.0-beta.1`；权限类错误多打一行中文提示，README 补齐命令清单、退出码表与 AI 调用示例；无部署流水线，tag + Release 即发布 | 发布为 GitHub Release 预发布；线上只读冒烟 `class list --json` 返回真实班级、`class get` 存在与不存在分别退出码 0/5、未带 token 读 `shared get` 退出码 3（2026-12-31）；`cargo fmt --check`、`clippy -D warnings`、`cargo test`（4 项）全绿；跨平台构建未做（无发布流水线） |
| Docs (`docs/`) | `docs/v0.1.0-beta.2`（文档站线） | 文档站 MyST 建站；用户指南按跨端端到端验收（tests `v0.2.0-beta.3`）跑通的页面行为重写到页面级，新增「一轮收作业从头到尾长什么样」走查与两条常见问题 | Deploy Docs run `52935630097` success（Terraform Apply、Build Docs & Deploy to OSS）；线上首页、四分区与 `/contributing/` 均 200，新文案「作业核对怎么用」「一轮收作业从头到尾长什么样」「班级进度：已交」「管理员补录（操作人」「打开导航」命中；全库相对链接自检 91 条无坏链（2026-12-31） |
| Tests (`tests/`) | `v0.2.0-beta.3`（预发布） | tag `tests/v0.2.0-beta.3`；版本号在根 `pyproject.toml`（项目名 `qtcloud-learn`）；pytest 套件六类：闭环、旧契约退出、本班共享资源与本人访问、Lite 学员链路真浏览器、Studio 管理链路真浏览器、跨页面的一轮完整收作业 | 仓库根 `pytest` 跑通 28 项（约 3 分半，含 11 项无头 Chromium 页面用例，2026-12-31）；tests 无部署流水线，tag + Release 即发布 |

## 在飞预发布

- provider / studio / lite / cli / docs 的预发布批次已走完；tests 的跨页面端到端验收（`v0.2.0-beta.3`）已替代原计划的真实班级试跑，不往线上写数据。下一步是各端与 tests 的冻结回归（`v0.2.0-rc.1`），再到需用户发令的 `v0.2.0` 正式版。

## 线上数据事实（2026-12-30 核对）

- Provider 当前班级与作品：`vibe-coding` 7 个作业、`vibe-creating` 4 个作业；17 件作品已关联作业。
- 当前提交数为 0；核对结果全部为未交。主试班还没有发生过一轮真实收作业。
- `v0.1.4-beta.5` 的阻塞修复（run `52551844729` success）已并入 `v0.1.4`：空列表经网关/FC 回读为 `[]`，网关 `assignment_id` 筛选生效。

## 当前文档与实现状态

- 根目录的正式版规划与预发布计划已按 v0.2.0「班级组织版」重排；代码、版本字段、tag 与部署未随规划变更。
