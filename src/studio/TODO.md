# studio TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前正式版基线

- `studio/v0.1.3` 已发布（`pubspec.yaml` = `0.1.3+1`，tag `studio/v0.1.3`）。
- 已有：身份云登录与角色路由、班委工作台、成员任命/改任期、作业核对台（暂时保留 v0.1.2 的粘贴过渡形态）。

## v0.1.4 预发布序列

目标：学员用登录账号提交 → 系统以学籍名单对账出已交/未交 → 班委处理例外（业务验收见 [ROADMAP.md](ROADMAP.md)）。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.4-alpha.1`（已完成） | 学员账号提交视图：登录后看本人班级作业并提交，无自填学号 | widget/路由测试、`flutter analyze/test`、Web 构建；线上回读版本与启动 |
| `v0.1.4-alpha.2`（已完成） | 学籍对账：班委核对台改为原生学籍名单对账，移除粘贴框/解析入口 | widget/端到端测试；无粘贴入口；线上回读 |
| `v0.1.4-alpha.3`（已完成） | 例外处理：例外列表与逐条处理（留操作者/时间） | 交互测试覆盖处理动作与权限；线上回读 |
| `v0.1.4-beta.1`（下一批） | 端到端验收与指南更新 | 学员提交→学籍对账→例外处理全链路测试；指南改写；Web 构建；线上回读 |
| `v0.1.4-rc.1` | 只修阻塞、冻结回归 | 用户发令后发布 |
| `v0.1.4` | 正式 | 用户发令后切版本/tag/部署/三层指针 |

---

## v0.1.4-alpha.1（已完成）学员账号提交视图

### 做

- [x] **学员识别路由**：登录后若不在班委角色列表，查询本人学籍（`GET /enrollments` 的本人报名），有在班学籍则进学员视图，否则维持无权限页；管理员/班委流转不变。位置：`lib/admin/admin_entry.dart`、`lib/admin/role_router.dart`（或新增学员路由 helper）。验收：有学籍学员进入提交页、无学籍显示无权限页；无班委管理按钮。
- [x] **学员提交页**：列出本人班级与作业，提交表单只填提交链接/说明（或按作业要求），不出现学号/姓名/`learner_id` 输入框；调用 provider `POST /assignments/{id}/submissions`，身份由登录令牌决定。位置：新增学员页 + `lib/admin/assignment_api.dart`（新增提交与本人提交读取方法）。验收：提交成功后可见回执/本人状态；匿名无入口；401/403 有可读提示。
- [x] **角色/接口边界**：Lite 不改；学员提交入口只在 Studio 学员视图；不增加任何班委写权限或 AdminShell 入口。
- [x] **测试**：widget/路由测试覆盖「学员登录→看到作业→提交成功」；断言页面没有 learner_id/学号输入框；既有班委与管理员测试不回归。闸门：`flutter analyze`、`flutter test`、`flutter build web --release --target=lib/main_admin.dart`。
- [x] **发布**：发 `studio/v0.1.4-alpha.1` 并线上回读 `version.json` 与浏览器启动。

### 不做

- 不做粘贴名单/提交解析，不新增飞书运行时数据；不做评审、公示、issue/PR 登记；不改 Lite 只读边界。

### 出口判据

- 学员用学习云账号登录后能提交本人作业；无自填学号输入；本地测试/构建绿、线上回读通过。

**发布记录（2026-12-29）**：commit `76a950c`，tag `studio/v0.1.4-alpha.1`，Deploy Studio run `52522994866` success；线上 `version.json=0.1.4-alpha.1`、`index` 200、浏览器启动正常；新老域名版本一致。

## v0.1.4-alpha.2（已完成）学籍对账（去粘贴）

- [x] `AssignmentApi.reconcile` 改为 `GET /assignments/{id}/reconcile`（无请求体）。
- [x] 核对台改为选作业→「查看核对」→显示已交/未交/名单外与逐行结果；删除粘贴框、粘贴按钮与「开始核对」。
- [x] 删除 `roster_parse.dart` 与解析测试，粘贴能力彻底退出 Studio。
- [x] 应用内帮助与用户指南改写为「账号提交 + 学籍对账」；边界注明例外处理/评审/公示尚未上线。
- [x] 测试：核对台测试重写并断言无粘贴入口/无学号输入；analyze/test/build 全绿。

**发布记录（2026-12-29）**：commit `9d0e0d5`，tag `studio/v0.1.4-alpha.2`，Deploy Studio run `52525218487` success；线上 `version.json=0.1.4-alpha.2`、index 200、浏览器启动正常。

## v0.1.4-alpha.3（已完成）例外处理

- [x] `ReconcileException` 模型 + `AssignmentApi.listExceptions` / `handleException`。
- [x] 核对结果下方新增「例外处理」区：未交/未绑定/名单外逐条显示；处理对话框可选结论（已确认/豁免/仅备注）+ 备注，保存后刷新。
- [x] 已处理条显示操作者/时间/备注并可再处理；核对台帮助与用户指南同步。
- [x] widget 测试新增逐条处理（选结论+备注→保存→已处理留痕）；analyze 零问题、28 测试全绿、Web 构建通过。

**发布记录（2026-12-29）**：commit `767da62`，tag `studio/v0.1.4-alpha.3`，Deploy Studio run `52527368705` success；线上 `version.json=0.1.4-alpha.3`、index 200、浏览器启动正常。

## v0.1.4-beta.1（下一批，待细化）/ rc.1 / v0.1.4

- **beta.1**：冻结页面与接口；端到端测试覆盖「学员登录提交→班委学籍对账→处理例外」；指南收口；Web 构建；发 `studio/v0.1.4-beta.1` 并回读。
- **rc.1**：只修阻塞；回归全绿；用户发令后发 `studio/v0.1.4-rc.1`。
- **v0.1.4**：用户发令后切版本字段、CHANGELOG 正式节、tag、部署与三层指针。
