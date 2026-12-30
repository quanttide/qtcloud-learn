# studio TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前状态

- 正式基线：`studio/v0.1.4`（`pubspec.yaml` = `0.1.4+1`，tag `studio/v0.1.4`）；最新部署 run `52554676084` success。
- `v0.1.4` 已正式发布（内部班级管理基线）；学员提交路径作为过渡验收保留，v0.2.0 迁出。
- 文档事实：`src/studio/doc/guide/committee-assignment.md` 的旧细角色说法已在本轮清理；正式发布动作执行后回填 tag/run/线上回读。
- 预发布规则：alpha/beta 本地闸门绿后发布并回读；rc.1、正式 tag、生产环境变更、三层指针需用户发令。

## v0.1.4 正式版

- **当前状态**：已正式发布（用户指令“0.1.4 继续正常发”，跳过 rc.1）；tag `studio/v0.1.4`（commit `7911273`），Deploy Studio run `52554676084` success；线上 `version.json=0.1.4`、`/me/memberships` 匿名 401、浏览器渲染登录页正常。
- **范围**：班级工作空间、独立作业管理、作品并入作业、学籍对账、例外处理、班级管理员角色简化、响应式抽屉；学员视图为过渡验收路径。
- **出口判据**：端到端测试、flutter analyze/test、Web 构建、线上回读；用户正式发令（本轮已发令）。
- **非目标**：不新增账号绑定入口（归 qtclass）；不关联课程云/课时；不做评审/公示/issue/PR 登记；不使用 `DataSpace` 命名。

## 下一正式版 v0.2.0（破坏性更新，待用户发令启动预发布）

目标：Studio 收敛为内部管理端；普通学员入口归 qtclass；下线历史兼容。初始预发布计划：

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1` | 内部管理收敛：删学员视图/学生路由/旧学生 API；作业页加内部登记提交入口；角色只留 `admin` / `member` 并在 UI 清理旧角色展示 | widget/路由测试、`flutter analyze/test`、Web 构建；学员路由不再可达；内部管理员可完成登记提交披露 |
| `v0.2.0-alpha.2` | 契约切换：按 provider v0.2 单一新契约联调；移除旧入口/旧参数/迁移说明残留 | 旧入口与旧角色按新契约失败；文档/指南同步 |
| `v0.2.0-beta.1` | 端到端验收与发布回读：内部管理全链路、桌面与 390×844 响应式 | `flutter analyze`、`flutter test`、`flutter build web --release --target=lib/main_admin.dart` 全绿；线上回读 |
| `v0.2.0-rc.1` | 只修阻塞、冻结回归 | 用户发令后发布 |
| `v0.2.0` | 正式版 | 用户发令后切版本/tag/部署/三层指针 |

### v0.2.0 任务清单

- [ ] **删除学员视图与路由**：移除 `StudentHomePage`、`StudentApi`、学员分流与旧学生测试；Studio 只接收平台管理员/班级管理员；普通学员不被引导进入学习云。
- [ ] **内部登记提交**：作业工作台增加管理员为学籍学员登记提交的入口（选学员、提交链接、可选备注），调用 provider `POST /assignments/{id}/submissions` 管理侧语义，核对/例外仍只读对账结果。
- [ ] **角色兼容清理**：删除旧细角色/`Duty` 展示兼容与旧角色枚举，UI 只识别 `admin` 与 `member`；旧角色写入按新契约失败；指南中 `monitor` / `vice_monitor` 等旧说法清空。
- [ ] **入口/契约清理**：删除旧作品/学员入口、旧参数与迁移说明的残留路径；按 provider v0.2 单一契约切换，不保留双读/双写或兼容开关。
- [ ] **清理已否决的换届交接占位**：移除 `CommitteeBoardPage`「即将接入」中的「换届交接」条目与相关注释/文案（班级底账归班，换届只换任期与权限，不做交接包），并改对应测试确认该占位不再出现。
- [ ] **文档与测试**：应用内帮助、`src/studio/doc/guide/committee-assignment.md`、README 与用户指南明确学习云不承载普通学员、内部登记提交与 v0.2 规则；删除兼容用例，新增旧路由/旧角色失败用例；`flutter analyze` / `flutter test` / `flutter build web --release --target=lib/main_admin.dart` 全绿；发布并回读。

## v0.1.4 预发布历史（事实）

- 已发布 `studio/v0.1.4-alpha.1`、`alpha.2`、`alpha.3`、`beta.1`、`beta.2`、`beta.4`；`beta.3` 上传卡住取消，角色极简化并入 beta.4。详情见 `CHANGELOG.md`。