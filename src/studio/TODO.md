# studio TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前正式版基线

- `studio/v0.1.3` 已发布（`pubspec.yaml` = `0.1.3+1`，tag `studio/v0.1.3`）。
- 已有：身份云登录与角色路由、班委工作台、成员任命/改任期、原生作业核对、学籍对账、例外处理和 beta.1 响应式管理壳（`v0.1.4-beta.1`）。

## v0.1.4 预发布序列

目标：学员用登录账号提交 → 系统以学籍名单对账出已交/未交 → 班委处理例外（业务验收见 [ROADMAP.md](ROADMAP.md)）。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.4-alpha.1`（已完成） | 学员账号提交视图：登录后看本人班级作业并提交，无自填学号 | widget/路由测试、`flutter analyze/test`、Web 构建；线上回读版本与启动 |
| `v0.1.4-alpha.2`（已完成） | 学籍对账：班委核对台改为原生学籍名单对账，移除粘贴框/解析入口 | widget/端到端测试；无粘贴入口；线上回读 |
| `v0.1.4-alpha.3`（已完成） | 例外处理：例外列表与逐条处理（留操作者/时间） | 交互测试覆盖处理动作与权限；线上回读 |
| `v0.1.4-beta.1`（已发布） | 端到端验收、指南收口、旧 AdminShell 信息架构与手机适配（beta.1 中间方案：概览／学员／班级／作业） | 30 个测试、analyze、Web build 全绿；run `52531609674` success；线上 `version.json=0.1.4-beta.1` |
| `v0.1.4-beta.2`（已发布） | 班级工作空间：顶部班级切换器 + 班内概览/学员/作业，撤销班级一级导航 | run `52533408110` success；线上 `version.json=0.1.4-beta.2`、登录页正常、`/me/memberships` 401 |
| `v0.1.4-beta.3`（未完成发布） | 角色极简化：班级内只保留学生与管理员；旧细角色兼容解析，新任命统一为班级管理员 | 代码/本地闸门完成、provider 已发；Studio 部署上传卡住后取消，界面改动并入 beta.4 |
| `v0.1.4-beta.4`（已发布） | 作品并入作业：移除学员模块的作品入口，作品/提交在作业详情内关联与查看；作业独立管理，不接课程云 | run `52543712488` success；`version.json=0.1.4-beta.4`；17 件作品关联到 11 个作业 |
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

## v0.1.4-beta.1（已发布）端到端验收、指南收口与管理壳手机适配

### 做：端到端验收与文档

- [x] 冻结 Studio 页面文案、路由与 API 字段；跑 `flutter analyze`、`flutter test`、`flutter build web --release --target=lib/main_admin.dart`。
- [x] 补/跑关键用户流程测试：学员登录提交 → 班委查看学籍对账 → 处理例外；旧 AdminShell 的概览/学员/作业导航与窄屏布局不回归。
- [x] 指南收口：学员提交、班委学籍对账、例外处理、管理员/平台入口与当前非目标（评审/公示/issue-PR）一致；应用内帮助同步。
- [x] 发布 `studio/v0.1.4-beta.1` 并线上回读：run `52531609674` success；`version.json=0.1.4-beta.1`、index 200；`/me/memberships` 匿名 401。`/classes` 保持公开只读 200。

### 做：AdminShell 信息架构（2026-12-29 用户拍板，含班级一级入口补正）

- [x] 一级导航固定为 **概览 / 学员 / 班级 / 作业**：`成果` 文案、图标（`inventory_2`）与 `ArtifactsPage` 一级入口下线；`学员` 用人员类图标，`班级` 用班级/群组类图标（排在学员之后，因为班级是学员容器），`作业` 使用任务/编辑类图标。位置：`lib/admin/admin_shell.dart`。
- [x] 新增 `ClassesPage`（位置：`lib/admin/pages/classes_page.dart`，并在 `AdminApi` 增加 `fetchClasses()` 读取 `GET /classes`）：展示班级名称、状态、课程/ID；每行提供「查看作业」入口，切换到作业页并把 `AssignmentBoardPage.initialClassId` 设为该班。beta 不新建完整班级详情页。
- [x] `学员` 保留为一级入口；学籍状态/档案未来作为学员模块内二级标签，不占一级导航。位置：`lib/admin/pages/learners_page.dart`（本批只预留信息架构，不新建学籍档案页）。
- [x] `作业` 一级入口复用已验收的 `AssignmentBoardPage`（原生学籍对账 + 例外处理），不为旧 AdminShell 另造一套作业台账；为页面提供已认证的 `AssignmentApi` 与班级列表（复用 `/classes` 或既有班级数据），管理员可查看全部班级。
- [x] 原 `ArtifactsPage` 不删除：降级为 `学员` 模块内的二级「作品/成果」视图或只读入口，保留现有筛选与列表；一级导航不再出现「成果」。

### 做：手机窄屏响应式（390×844 为验收视口；不用底部导航）

- [x] `AdminShell` 保持同一套导航结构并按宽度分流：宽屏（建议 ≥900px）保留固定 `NavigationRail` + 内容区；中屏可收窄 rail（只显图标/紧凑标签）；窄屏（<900px，含 390×844）隐藏固定 rail 与竖线，AppBar 显示汉堡按钮，点击打开 `Drawer`，Drawer 内复用同一组导航项与选中态。
- [x] 手机端导航抽屉宽度用 `min(86vw, 320px)` 左右，顶部保留产品名/当前身份，导航列表可纵向滚动；未来新增导航项时继续使用列表，不引入底部 `BottomNavigationBar`，不受 5 项限制。
- [x] 内容区在窄屏全宽并保留安全区；页面 padding 从 24 降到 16；DataTable/筛选区在窄屏可横向滚动或改为卡片，不挤压导航与主内容。
- [x] `DashboardPage` 统计卡重建：宽屏可三列等宽；中屏/窄屏用 `Wrap` 自适应（每卡 `min-width` 约 220–260）或纵向卡片列表，每卡含指标名称、图标、数值与合理 padding；数值用 `FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft)`、`softWrap: false` 或足够宽度，保证 `17` 不拆成 `1`/`7`。
- [x] 补 widget 测试：390×844 下初始无固定 `NavigationRail`/`VerticalDivider`、无 `BottomNavigationBar`；点汉堡打开 Drawer，四项导航（概览/学员/班级/作业，顺序固定）可见且可切换，选中后 Drawer 关闭；班级可跳到该班作业；统计数值单行/不溢出；桌面宽屏仍显示固定 rail。

### 做：访问安全事实核对

- [x] `studio.learn.cloud.quanttide.com` 已启用 HTTPS，HTTP 会 301 到 HTTPS；`oud.quanttide.com` DNS 不存在，`cloud.quanttide.com` 是量潮云门户且 HTTPS 正常，均不是学习云后台入口。
- [x] beta.1 发布后回读 Studio 入口：HTTPS 200、证书有效至 2027-03-29；当前 HTTP 也返回 200（未强制 301），不影响本批功能，后续单独收口。

### 不做

- 不做评审、公示、issue/PR 登记；不恢复粘贴名单/提交解析；不改 Lite 只读边界；不把「学籍」提升为一级导航；不删除作品只读能力，只降级入口。

### 出口判据

- 手机竖屏：汉堡抽屉承载四项导航（概览/学员/班级/作业，顺序固定）并可切换，班级可跳到该班作业，主内容全宽，统计数值清晰单行；不使用底部导航；桌面端固定侧栏与原管理能力不回归。
- 学员提交→学籍对账→例外处理测试全绿，指南与应用内帮助一致；beta.1 线上回读通过。

**发布记录（2026-12-29）**：commit `2f76586`，tag `studio/v0.1.4-beta.1`，Deploy Studio run `52531609674` success；线上 `version.json=0.1.4-beta.1`、index 200，`/me/memberships` 匿名 401。

## v0.1.4-beta.2（已发布）班级工作空间（顶部切班，撤销班级一级导航）

### 做：信息架构与状态

- [x] `AdminShell` 从「概览 / 学员 / 班级 / 作业」改为 **概览 / 学员 / 作业** 三个空间内入口；删除/停用 `NavigationRail` 与手机 `Drawer` 中的「班级」项；`ClassesPage` 不再作为一级页面，其 `GET /classes` 数据保留给顶部切换器。位置：`lib/admin/admin_shell.dart`、`lib/admin/pages/classes_page.dart`。
- [x] 新增 `ClassWorkspaceSwitcher`（建议 `lib/admin/widgets/class_workspace_switcher.dart`）：桌面端放 AppBar 标题右侧或其下方工具条；手机端放 AppBar 下方全宽紧凑选择器，避免与汉堡按钮/标题挤在同一行。选择器显示当前班级名称与状态，支持搜索/下拉切换；加载中、空列表、失败重试三态完整。
- [x] `AdminShell` 持有唯一 `selectedClassId`，初始化优先级为：显式初始班级 → `/me/memberships` 第一个在任班级 → `/classes` 第一个 running 班级 → 第一个班级；切换后所有空间内页面共享该状态，不允许各页分别选班。
- [x] 学员页改为当前班级工作空间的学员视图：用 `GET /classes/{id}/enrollments` 作为班内学籍名单，join `GET /learners` 补姓名/备注；保留「学员 / 作品·成果」二级切换，作品列表随当前班级过滤。位置：`lib/admin/pages/learners_page.dart`、`lib/admin/admin_api.dart`。
- [x] 作业页受控接收当前 `classId`：移除或隐藏页面内独立班级选择器，保留作业列表、布置、核对与例外处理；切换顶部班级时清空上一班的 summary/exceptions/筛选并重新加载。位置：`lib/admin/pages/assignment_board_page.dart`。
- [x] 概览页默认呈现当前班级工作空间摘要（学员数、作业数、待处理例外等可获得指标）；不再把全局班级列表作为一级内容。若全局聚合暂不可靠，本批只展示当前班，不编造跨班统计。

### 做：响应式适配与测试

- [x] 桌面宽屏：固定侧栏只显示三个一级入口，顶部切换器始终可见且当前班名称不被挤压；中屏 rail 可收为图标，切换器占剩余宽度。
- [x] 手机 390×844：AppBar 保留汉堡与标题；班级切换器放在 AppBar 下方独立一行；汉堡 Drawer 只有概览/学员/作业，不出现「班级」，也不出现 `BottomNavigationBar`；学员表/作业筛选区可横向滚动或卡片化。
- [x] 测试：桌面与手机均断言无「班级」一级导航；切换器选择班级后，学员页请求/展示该班学籍，作业页请求该班作业；手机抽屉三项顺序为概览/学员/作业；切班后旧班核对结果被清空；无班级/无权限/加载失败有可读状态。
- [x] 指南与应用内帮助更新为「先在顶部选择班级工作空间，再看学员/作业」；执行 `flutter analyze`、`flutter test`、`flutter build web --release --target=lib/main_admin.dart`。
- [x] 发布 `studio/v0.1.4-beta.2` 并线上回读：run `52533408110` success；`version.json=0.1.4-beta.2`；真浏览器登录页正常；`/me/memberships` 匿名 401。

### 不做

- 不使用 `DataSpace` 命名；不恢复班级一级导航；不做完整班级设置/详情页、跨班总览看板、班级模板复制；不做评审、公示、issue/PR；不恢复粘贴核对；不改 Lite 只读边界。

### 出口判据

- 班委能在顶部切换班级，学员名单与作业核对上下文随班变化；电脑和手机均无「班级」一级导航，手机无底部导航；测试、构建、线上回读通过。

**发布记录（2026-12-29）**：commit `7aeffb8`，tag `studio/v0.1.4-beta.2`，Deploy Studio run `52533408110` success；线上 `version.json=0.1.4-beta.2`、index 200，真浏览器渲染登录页正常，`/me/memberships` 匿名 401。

## v0.1.4-beta.3（未完成 Studio 发布）角色极简化

- [x] `ClassMembership` 模型把 `admin` 与历史班委角色统一展示/识别为班级管理员；`member`、`representative` 展示为学生/非管理员。
- [x] `MembersPage` 移除七类角色选择，任命动作固定提交 `role=admin`，按钮与提示改为「任命管理员」。
- [x] `AdminEntry`/角色路由继续把有有效班级管理任命的账号送入班级管理工作台；测试文案改为「班级管理员」。
- [x] 全量 `flutter analyze`、`flutter test`（29）与 `flutter build web --release --target=lib/main_admin.dart` 通过。
- [x] provider `v0.1.4-beta.3` 已发布；Studio 发布 run `52540578812` 卡在 OSS 长缓存上传，已取消，Studio 部分并入 `v0.1.4-beta.4`。


## v0.1.4-beta.4（已发布）作品并入作业

### 做：模型与接口

- [x] `LearnArtifact` 新增可选 `assignment_id`（JSON `assignment_id,omitempty`）；历史作品缺省为空，保持旧数据可读。位置：`src/provider/internal/domain/models.go`。
- [x] `GET /artifacts` 支持 `assignment_id` 查询参数并下推到 `ArtifactStore.ListFiltered`；保持 `class_id` / `learner_id` / `class_name` 既有筛选。
- [x] 作业详情/作业列表接口保持独立，不新增 `lesson_id`、`course_id`、`course_lesson_id`；学习云不调用 qtcloud-course。
- [x] 数据订正：为现有 17 件作品建立/选择学习云内对应作业并回填 `assignment_id`；映射依据只使用学习云内作品标题、班级和已登记作业，不查课程云课时。若对应作业不存在，先在本班创建独立作业再关联。

### 做：Studio 界面

- [x] `LearnersPage` 删除「学员 / 作品·成果」SegmentedButton 与 `ArtifactsPage` 嵌入；学员模块只保留学籍名单。
- [x] `AdminApi.fetchArtifacts` 增加 `assignmentId` 参数；`LearnArtifact` 模型解析 `assignment_id`。
- [x] 作业工作台的每份作业提供「作品/提交」详情区：展示该作业的学生提交链接、关联作品标题/链接/作者/状态；无作品时显示空状态。
- [x] 作业列表保留布置、查看核对、例外处理；作品区与对账结果都在作业上下文内，不新增一级/二级「作品」导航。
- [x] 更新 widget 测试：学员页无作品切换；作业详情按 `assignment_id` 拉取并展示作品；保留手机 390×844 抽屉与切班测试。
- [x] `flutter analyze`、`flutter test`、`flutter build web --release --target=lib/main_admin.dart` 全绿；发布 `studio/v0.1.4-beta.4` 并线上回读。

### 不做 / 边界

- 不关联课程云、不同步课时、不保存课时外键；课时—作业映射归上层量潮课堂主数据。
- 不把作品重新放回学员模块；不做跨班作品总览、评审、公示、导入导出。

**发布记录（2026-12-29）**：commit `f9d9580`，tag `studio/v0.1.4-beta.4`，Deploy Studio run `52543712488` success；线上 `version.json=0.1.4-beta.4`、`/me/memberships` 匿名 401。数据订正：AI编程班 7 个作业、AI创意班 4 个作业，17 件作品全部回填 `assignment_id`。 网关修复：平台 `deploy.sh` 补 `assignment_id` 透传并强制刷新线上 API，公网回读 `asn-1`=5、`asn-2`=1、`asn-8`=3。

## rc.1 / v0.1.4

- **rc.1**：只修阻塞；回归全绿；不新增账号绑定/换绑/解绑入口或界面（账号绑定归 qtclass）；用户发令后发 `studio/v0.1.4-rc.1`。
- **v0.1.4**：用户发令后切版本字段、CHANGELOG 正式节、tag、部署与三层指针。

## v0.2.0（破坏性预发布，待 v0.1.4 正式版验收后发令）

目标：Studio 收敛为内部管理端；普通学员入口归 qtclass；下线历史兼容。

- [ ] 删除学员视图与路由：移除 `StudentHomePage`、`StudentApi`、学员分流与旧学生测试；Studio 只接收平台管理员/班级管理员；普通学员不被引导进入学习云。
- [ ] 角色兼容清理：删除旧细角色/`Duty` 展示兼容与旧角色枚举，UI 只识别 `admin` 与 `member`；旧角色写入按新契约失败。
- [ ] 入口/契约清理：删除旧作品/学员入口、旧参数与迁移说明的残留路径；按 provider v0.2 单一契约切换，不保留双读/双写或兼容开关。
- [ ] 文档与测试：更新帮助、用户指南和 README，明确学习云不承载普通学员；删除兼容用例，新增旧路由/旧角色失败用例；`flutter analyze` / `flutter test` / `flutter build web --release --target=lib/main_admin.dart` 全绿；发布并回读。
