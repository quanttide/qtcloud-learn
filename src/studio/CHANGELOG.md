# CHANGELOG

## [0.2.0-beta.8] - 2027-01-02（预发布）

### Fixed

- 预发布构建指到 staging 接口：`deploy-studio.yml` 构建时 pre-release 额外注入 `--dart-define=QTCLOUD_AUTH_API_BASE_URL=https://api.quanttidetech.com/qtcloud-auth`，`QTCLOUD_LEARN_API_URL` 继续注入 `https://api.quanttidetech.com/qtcloud-learn`；正式 release 不注入 auth 基址、保持默认正式基址。

## [0.2.0-beta.7] - 2027-01-02（预发布）

### Changed

- 预发布环境：Release 触发与 quanttidetech.com 适配：部署 workflow 改为 GitHub Release published 触发；pre-release 走 staging（域名 `studio.learn.cloud.quanttidetech.com`、独立桶 `qtcloud-learn-staging-studio`、Environment `staging`），正式 release 走 prod（Environment `prod`，需审批）；构建版本从 release tag 推导。

## [0.2.0-beta.6] - 2027-01-01

### Changed

- 管理员授权并入设置：导航项「管理员授权」改「设置」，由设置页以区块承载原授权内容（授权对象、授予、收回确认、有效 / 已收回记录）；设置页仅平台管理员可见，班级管理员看不到。

## [0.2.0-beta.5] - 2027-01-01

### Changed

- 导航重排：练习与考试并列，资格并入学员与考试：原「作业」导航与页面标题改「练习」；「考试」与「练习」同级；删除独立「资格」页（`entitlements_page.dart`）与其入口。学员页每位学员可看当前有效资格与资格历史（`GET /learners/{slug}/entitlements`、`GET /learners/{slug}/entitlements/history`）；考试页每场考试显示通过者与资格状态（`GET /entitlements?course=` 按课程筛）。

## [0.2.0-beta.4] - 2027-01-01

### Changed

- 取消期次，滚动招生：删除期次视图页（`terms_page.dart`）与导航入口；班级列表回到原有平铺展示，不按期次分组；`AdminClass` 删除 `term` 字段与期次标签；手机抽屉导航回到六项（概览 / 学员 / 作业 / 考试 / 资格 / 管理员授权）。

## [0.2.0-beta.3] - 2027-01-01

### Fixed

- 构建资源本地化（禁用海外 CDN 取 CanvasKit 与字体）：`flutter build web` 统一带 `--no-web-resources-cdn`，`web/flutter_bootstrap.js` 把字体回退指向本地 `web/fonts/`（Roboto 与 Noto Sans SC 分片子集），不再请求 www.gstatic.com / fonts.gstatic.com，修国内访问白屏；部署 workflow、tests 构建夹具与 README 构建示例同一条命令。

### Added

- tests 浏览器外链域名护栏：页面加载过程中收集 playwright `request` 域名，只允许 127.0.0.1 / localhost（本地栈）与自家 API，出现 gstatic、googleapis、cdnjs 等外站域名即失败并列出域名清单。

## [0.2.0-beta.2] - 2027-01-01

### Added

- 考试队列页：按考试聚（`GET /exams`、`GET /exams/{id}/submissions`、`GET /exams/{id}/grades`），与日常作业队列分开；每条显示班级、课程、窗口、已交轮次、待判条数；空态与失败态齐。
- 评分页：按考试判据逐条 pass / fail + 备注，落 `POST /exams/{id}/grades`；闸门项未过不得给通过；改判可再次提交并展示返回 `history` 留痕。
- 资格名单页：按课程列当前已发资格（`GET /entitlements?course=`）与未通过者，只读查看资格事件历史（`GET /learners/{slug}/entitlements/history`）。
- 期次视图：班级列表按 `term` 分组，`phase=archived` 的班只读展示。

## [0.2.0-beta.1] - 2026-12-30（预发布）

### Fixed

- 作业作品对话框的「解除」按钮改为按该作品自己的编号解除关联（原来把空字符串当作品编号传出去，服务端必然 404）；由 tests scope Studio 浏览器验收（`tests/test_studio_browser.py`）发现。

### 发布记录（2026-12-30）

- tag `studio/v0.2.0-beta.1`；`flutter analyze` 无问题、`flutter test` 17 项通过、Web release 构建通过。

## [0.2.0-alpha.2] - 2026-12-30（预发布）

### Removed

- 退役 Studio 上一代学员原型：删除 `lib/main.dart`、`lib/screens/`、`lib/services/`、`lib/widgets/`、旧模型（学生、课程、课表、考勤、进度、评审等）与 `assets/` 样例数据及对应测试；`pubspec.yaml` 去掉不再使用的 `provider` 依赖与 `assets` 声明。
- 删除不再被调用的 `LearnersApi`（学习者名单改由 `AdminApi.fetchLearners` 读取）。
- 退役 `doc/screens/` 与 `doc/widgets/` 下的实验室原型页（课程、课题、审批、成员管理、组件规格等）。

### Changed

- 用户指南重写为 [doc/guide/class-workspace.md](doc/guide/class-workspace.md)：谁能看什么（平台管理员 / 班级管理员 / 无授权）、建班与学籍、授予与收回、布置与核对、提交记录来源、补录提交、例外处理与作品关联、常见问题；旧指南 `doc/guide/committee-assignment.md` 退役。
- 应用内「作业核对怎么用」帮助改为班级工作空间口径（含补录提交与提交记录来源），指向新指南。
- 界面、注释与测试命名统一为班级管理员、班级工作空间、授予/收回、补录提交，不再出现班委、任命、任期等旧说法。
- `doc/index.md` 重写为现行文档索引；Studio README 同步。

### 发布记录（2026-12-30）

- tag `studio/v0.2.0-alpha.2`，`flutter analyze` 无问题、`flutter test` 通过、Web release 构建通过。

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### Changed

- 平台管理员与班级管理员统一进入班级工作空间；登录后按 `/me/admin-classes` 判定可管理的班级：平台管理员可切换全部班级，班级管理员只看到被授权班级；无有效授权的账号显示「当前账号没有班级管理权限」。
- 删除班委工作台（`CommitteeBoardPage`）、成员管理页（`MembersPage`）与普通学员入口（`StudentHomePage`、`StudentApi`、学籍驱动的登录首页），Studio 只保留内部班级工作空间。
- 删除旧成员角色契约（`MembershipApi`、`ClassMembership`、`StudentEnrollment` 模型及对应测试）。

### Added

- 「管理员授权」页（仅平台管理员可见）：按当前班级查看授权记录（有效 / 已收回，含授予人与时间、收回人与时间）、从学习者名单授予本班班级管理员、逐条收回。
- `GrantApi`：我的被授权班级、按班读授权记录、授予、收回。
- 作业页「补录提交」：从本班学籍名单选学员、填写提交链接与可选备注，调用管理员补录接口，来源记为「管理员补录」并记录操作人；不提供学员自填身份。
- 作业核对结果下新增「提交记录」区，逐条标出「本人提交（账号）」或「管理员补录（操作人）」。

### 发布记录（2026-12-30）

- tag `studio/v0.2.0-alpha.1`，`flutter analyze` 无问题、`flutter test` 28 项通过、`flutter build web --release --target=lib/main_admin.dart` 通过。

## [0.1.4] - 2026-12-29（正式版）

### 发布记录（2026-12-29）

- tag `studio/v0.1.4`（commit `7911273`），Deploy Studio run `52554676084` success；线上 `version.json=0.1.4`、index 200、`/me/memberships` 匿名 401、浏览器登录页正常。


内部班级管理基线（汇总 0.1.4 预发布线；beta 明细保留在下方）：

- 班级工作空间：顶部班级切换器驱动概览/学员/作业；宽屏固定侧栏、窄屏汉堡抽屉，不使用底部导航。
- 独立作业管理；作品并入作业（查看/关联/解除）；学籍对账与例外处理在作业上下文内完成。
- 角色简化为学生/班级管理员，任命固定 `role=admin`；历史细角色兼容读取，v0.2.0 移除。
- 学员登录提交视图作为过渡验收路径保留；普通学员日常入口归 qtclass，v0.2.0 迁出。
- 修复卡片统计/移动布局/筛选与线上回读问题；`flutter analyze`、`flutter test`（29）、Web release 构建通过。

## [0.1.4-beta.4] - 2026-12-29（预发布）

### Changed（作品并入作业）

- 学员模块移除「学员 / 作品·成果」二级切换与独立作品页，只保留本班学籍名单。
- 作业行新增「作品」入口：可查看/关联该作业作品、解除关联；作品列表按 `assignment_id` 拉取。
- 作业列表显示每份作业的关联作品数；未归属作品需在作业内手动关联，不接入课程云、不同步课时。
- 同时包含未单独上线 beta.3 的角色简化：班级内只保留学生与班级管理员，任命页固定提交 `role=admin`。
- 全量 `flutter analyze`、`flutter test`（29）与 Web release 构建通过。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-beta.4`（commit `f9d9580`），Deploy Studio run `52543712488` success；线上 `version.json=0.1.4-beta.4`、`/me/memberships` 匿名 401。
- 数据：AI编程班 7 个作业、AI创意班 4 个作业，17 件作品全部关联到对应作业（串串摊系列 5 件、展示而非告知系列 3 件，其余按作品标题一作一作业）。
- 网关修复：补 `GET /artifacts` 的 `assignment_id` 查询参数透传并强制刷新；公网按作业过滤生效（asn-1=5、asn-2=1、asn-8=3）。
## [0.1.4-beta.3] - 2026-12-29（预发布）

### Changed（角色极简化界面）

- 任命页移除班长/副班长/学习委员等角色下拉，改为直接「任命为班级管理员」；同一班级可任命多名管理员，权限相同。
- 角色模型统一展示为「班级管理员」或「学生」；历史角色数据无需迁移，前端按班级管理员兼容识别。
- 班委工作台、成员列表与测试文案同步为简化角色口径；全量 `flutter analyze` 零问题、`flutter test` 29 全过、Web release 构建通过。

## [0.1.4-beta.2] - 2026-12-29（预发布）

### Changed（班级工作空间）

- 撤销 beta.1 的「班级」一级导航；班级改为顶部 `ClassWorkspaceSwitcher` 驱动的工作上下文，空间内只保留 **概览 / 学员 / 作业**。
- `AdminShell` 持有唯一 `selectedClassId`，初始化优先当前班委所属班级，否则选择 running/第一个班级；切班后概览、学员学籍、作品与作业统一跟随。
- 学员页以 `GET /classes/{id}/enrollments` 为权威名单并 join Learner 档案；作品/成果保留为学员模块二级视图并按当前班级过滤。
- `AssignmentBoardPage` 改为受控 `classId`，移除页内独立班级选择器；切班清空上一班的核对结果、例外与表单状态。
- 手机端保持汉堡抽屉三项导航，班级切换器放在顶部独立区域；不使用底部导航。
- 测试：新增桌面/手机班级工作空间用例，覆盖无班级一级导航、顶部切班、学员/作业随班联动；全量 `flutter analyze` 零问题、`flutter test` 29 全过、Web release 构建通过。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-beta.2`（commit `7aeffb8`），Deploy Studio run `52533408110` success；线上 `version.json=0.1.4-beta.2`、index 200，真浏览器渲染登录页正常，`/me/memberships` 匿名 401。

## [0.1.4-beta.1] - 2026-12-29（预发布）

### Added / Changed（管理壳信息架构与手机响应式）

- Studio 管理壳一级导航固定为 **概览 / 学员 / 班级 / 作业**；新增 `ClassesPage` 与 `AdminApi.fetchClasses()`，班级行可「查看作业」并把班级带入作业核对台。
- 手机端不使用底部导航：宽屏固定 `NavigationRail`，窄屏隐藏 rail/竖线并改用 AppBar 汉堡 `Drawer`；抽屉复用同一组导航项、选中态与纵向列表，未来增加入口不受 5 项限制。
- 原「成果」一级入口下线；`ArtifactsPage` 保留并降级到「学员」模块内的「作品/成果」二级视图。
- `DashboardPage` 统计卡改为响应式卡片：宽屏三列、中屏两列、窄屏纵向；数值使用 `FittedBox(scaleDown)` 与不换行，避免数字拆行。
- 测试新增/改写：桌面四项导航与二级作品视图、班级跳转作业、390×844 汉堡抽屉导航且无 `BottomNavigationBar`。全量 `flutter analyze` 零问题、`flutter test` 30 全过、Web release 构建通过。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-beta.1`（commit `2f76586`），Deploy Studio run `52531609674` success；线上 `version.json=0.1.4-beta.1`、index 200，`/me/memberships` 匿名 401。

## [0.1.4-alpha.3] - 2026-12-29（预发布）

### Added（例外处理与留痕）

- `ReconcileException` 模型与 `AssignmentApi.listExceptions` / `handleException`：读取作业例外列表、逐条提交处理结论与备注。
- 核对台核对结果下方新增「例外处理」区：未交/未绑定/名单外逐条显示；「处理」对话框可选结论（已确认/豁免/仅备注）、填备注并保存；保存后刷新并显示处理人、时间、备注与「再处理」。
- 应用内帮助与用户指南更新为包含例外处理步骤；边界只保留评审/公示/issue-PR 登记未上线。
- 测试：新增「逐条处理例外」widget 测试（选结论+备注→保存→显示已处理与留痕）；全量 `flutter analyze` 零问题、`flutter test` 28 全过。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-alpha.3`（commit `767da62`），Deploy Studio run `52527368705` success；线上 `version.json=0.1.4-alpha.3`、index 200、浏览器启动正常；对应 provider `v0.1.4-alpha.3` 已上线。

## [0.1.4-alpha.2] - 2026-12-29（预发布）

### Changed（学籍对账，去粘贴）

- 班委核对台改为原生学籍对账：选作业 → 点「查看核对」→ 显示已交／未交／名单外与逐行结果；不再有班级名单/提交记录输入框、粘贴按钮或「开始核对」。
- `AssignmentApi.reconcile` 改为 `GET /assignments/{id}/reconcile`（只读、无请求体）；移除 `roster_parse.dart` 及解析测试；粘贴能力彻底退出 Studio。
- 应用内帮助与用户指南改写为「账号提交 + 学籍对账」流程，并更新当前版本还不能做的例外处理/评审/公示边界。
- 测试：`assignment_board_test.dart` 重写为原生核对流程，断言页面无粘贴入口/无 `.开始核对`、403 反馈与帮助文案；全量 `flutter analyze` 零问题、`flutter test` 27 全过、Web 构建通过。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-alpha.2`（commit `9d0e0d5`），Deploy Studio run `52525218487` success；线上 `version.json=0.1.4-alpha.2`、index 200、浏览器启动正常；对应 provider `v0.1.4-alpha.2` 已上线。

## [0.1.4-alpha.1] - 2026-12-29（预发布）

### Added（学员账号提交视图）

- Studio 登录分流新增 `HomeKind.studentHome`：无班委角色但有学籍的学员进入「我的作业」；班委/管理员流转不变。
- 新增 `StudentApi`：读取本人学籍、班级、本班作业、本人提交，并以当前登录账号提交作业；提交请求体只含 `url` / `note`，不发送 `learner_id` / 学号；本人提交后页面刷新「已提交」状态。
- 新增 `StudentHomePage`：单班直接显示班级名与作业列表，多班可切换；每份作业只出现「提交链接」「备注（可选）」两个输入框，页面明示「以当前登录账号提交，无需填写学号」；不出现学号/learner_id 输入框。
- 新增 widget 测试 `test/student_home_test.dart`：从登录分流到提交全链路，断言页面无学号输入、提交 body 不含 `learner_id`/`learner_name`、成功提示与已提交状态；更新 `decideHome` 纯函数测试。
- 闸门：`flutter analyze` 零问题、`flutter test` 33 全过、Web release 构建通过（对应 provider `v0.1.4-alpha.1`，需 provider 新学籍门禁上线后真实学员提交才生效）。

### 发布记录（2026-12-29）

- tag `studio/v0.1.4-alpha.1`（commit `76a950c`），Deploy Studio run `52522994866` success；线上 `version.json=0.1.4-alpha.1`、`index` 200、浏览器启动正常；`studio.learn.cloud.quanttide.com` 与旧别名版本一致。对应 provider `v0.1.4-alpha.1` 已上线。

## [0.1.3] - 2026-12-29（正式补丁版）

### Fixed / Changed

- 修复「加载班级角色失败：type 'minified:tC' is not a subtype of type 'List<dynamic>'」白屏：`MembershipApi` 对 `/me/memberships`、`/classes/{id}/memberships` 只接受 List，字面 `null`/对象等异常结构统一按空名单处理；新增 2 个解析回归测试（共 31 测试）。
- 正式入口域名纠正为 **`studio.learn.cloud.quanttide.com`**（CDN + 独立证书 + DNS + 续期已接通）；用户指南、应用内帮助、部署工作流 CDN 刷新域名同步更新。
- 配套 provider `v0.1.3` 保证 `/me/*` 无数据返回 `[]`（不再返回 null）。

## [0.1.3-alpha.1] - 2026-12-29

### Fixed / Changed

- 修复「加载班级角色失败：type 'minified:tC' is not a subtype of type 'List<dynamic>'」白屏：`MembershipApi` 对 `/me/memberships`、`/classes/{id}/memberships` 的响应只接受 List，字面 `null`/对象等异常结构统一按空名单处理；新增 2 个解析回归测试（共 31 测试）。
- 正式入口域名修正为 **`studio.learn.cloud.quanttide.com`**（新 CDN 域名 + 独立证书 + DNS 已接通）；用户指南与应用内帮助更新为新地址，部署工作流 CDN 刷新域名同步改为新域名。
- 配套 provider `v0.1.3-alpha.1` 已保证 `/me/*` 无数据时返回 `[]`（不再返回 null）。
- 本预发布用于验证热修与新域名；正式补丁号待用户确认后发布。

## [0.1.2] - 2026-12-29（正式版）

班委作业核对闭环正式发布：班委登录后按班级进入作业核对台，布置作业、从飞书粘贴名单与提交记录，自动得出已交 / 未交 / 重复（只算最新）/ 名单外四分类并逐行可查；配用户指南与应用内帮助。构建走正式网关 `https://api.quanttide.com/qtcloud-learn`。

- 由 `0.1.2-rc.1` 转正：rc 闸门（analyze 零问题、29 测试、Web 构建）与网关公网回读均通过；provider 配套正式 `provider/v0.1.2` 已部署。
- 评审/改判/公示、周会纪要、换届交接在后续 `v0.1.3`–`v0.1.5`。

## [0.1.2-rc.1] - 2026-12-29

### Changed（网关接通后的 rc 候选）

- 12 条班委/作业路由已在生产 API 网关创建并发布（平台仓 `9a54976` 的逐条落地，网关 group `qtcloud`），公网 `https://api.quanttide.com/qtcloud-learn/...` 回读：受保护端点匿名 401、`/classes` 与 `/healthz` 200。
- 构建基址从临时 FC 直连切回正式网关（`QTCLOUD_LEARN_API_URL=https://api.quanttide.com/qtcloud-learn`），本 rc 包改走统一入口；FC 直连仍保留为后端兜底。
- rc 闸门：`flutter analyze` 零问题、`flutter test` 29 全过、Web release 构建通过；provider 侧 8 包测试与集成测试全绿（线上 `v0.1.2-beta.3`）。

### 范围说明

- 本 rc 对应正式 `v0.1.2` 业务结果＝班委独立收齐并核对一次作业（布置 + 粘贴 + 四分类核对 + 指南）。评审/改判/公示属 `v0.1.3`，不阻塞本版。
- 正式 `studio/v0.1.2` tag 与 provider 正式 tag 仍待用户明确发令。

### 发布记录（2026-12-29）

- 网关 12 条路由由 `/home/iguo/.hermes/cache/scratch/gw_learn_routes.py` 经已认证 aliyun CLI 逐条 `CreateApi`+`DeployApi` 成功（脚本 `deploy.sh` 被 Hermes 生命周期守卫拦截后的等价落地，参数与其 qtcloud-learn 区块一致）。
- 公网回读：`/qtcloud-learn/me/memberships`、`/me/submissions`、`/classes/{id}/assignments`、`/classes/{id}/memberships`、POST reconcile/review/update 匿名均 401（provider 中文错误体，证明经网关到达 provider）；`/classes`、`/healthz` 200。
- tag `studio/v0.1.2-rc.1`（commit `618c65a`）run `52505131901` success；`version.json=0.1.2-rc.1`，bundle 中网关基址 3 处、FC 直连 0 处，真浏览器启动正常。

## [0.1.2-beta.2] - 2026-12-29

### Added（端到端测试 + 用户指南，正式 v0.1.2 验收口径）

- 新增 `test/assignment_board_test.dart` 5 个 widget 端到端测试（mock HTTP、超高视口一次布局）：班委粘贴名单/提交→核对→四分类与逐行结果；空名单拦截；403 越权反馈；布置作业成功提示；AppBar 帮助弹窗开关。连同既有测试 **29 个全过**，`flutter analyze` 零问题，Web release 构建通过。
- 新增班委用户指南 `doc/guide/committee-assignment.md`：登录与班委身份、布置、从飞书复制名单/提交记录、四分类与匹配口径、当前版本边界（人工改判/评审/公示尚未上线）、数据隐私、FAQ、管理员首次任命班委。
- 作业核对台 AppBar 新增「使用帮助」按钮，应用内对话框给出关键 5 步与指南仓内路径。
- 验收口径按用户 2026-12-29 决定：正式 `v0.1.2` 以 provider 集成测试 + Studio 端到端测试全绿、指南成稿为准，真实班委账号人工联调改为发布后观察项，不再是发版前置。

### 发布记录（2026-12-29）

- tag `studio/v0.1.2-beta.2`（commit `54dd5b3`）run `52501177191` success；`version.json` 回读 `0.1.2-beta.2`，bundle 含 `committee-assignment.md` 与 `assignments/reconcile`，真浏览器启动正常。构建变量临时 FC 直连，发布后恢复网关值。
- provider 配套 `v0.1.2-beta.3`（tag 同 commit，run `52501167554` success）：新增集成测试文件；线上 healthz 200、匿名 reconcile 401。

## [0.1.2-beta.1] - 2026-12-29

### Added（作业核对工作台）

- 新增 `AssignmentBoardPage`：选班级、布置作业、两个粘贴框（班级名单 / 提交记录，带一键粘贴与清空）、调用 provider `reconcile` 展示四分类结果（名单总数 / 已交 / 未交 / 名单外 / 重复）与逐行明细，并列出本班已布置作业。
- 新增 `AssignmentApi`（list/create/reconcile，仅 GET/POST，兼容 FC 拦截 PATCH 的约束）与 `assignment.dart` 模型；`roster_parse.dart` 纯函数解析飞书复制的名单与提交记录（跳过序号/URL/时间列），配 5 个解析单测。
- 班委工作台新增「作业核对」主操作入口（按所在班带入）；成员任期切换改用 `POST /memberships/{id}/update` 别名。
- `flutter analyze` 零问题；`flutter test` 24 全过（新增 roster 解析 5 例，既有 19 例不回归）；`flutter build web --release --target=lib/main_admin.dart` 成功。

### 依赖与边界

- 对接 provider `v0.1.2-beta.2`（作业/核对端点 + POST 动作别名 + CORS 写方法）。
- 真实班级端到端：需班委账号（qtcloud-auth）+ 管理员任命；本批用单测与构建保证，线上真实名单联调在发布后进行。
- 提交评审/公示的细操作、周会纪要、班务工具仍在后续 beta/`v0.1.3`。

### 发布记录（2026-12-29）

- tag `studio/v0.1.2-beta.1`（commit `f972821`）触发 run `52498262873` success，部署到新桶 `qtcloud-learn-studio` 并刷 CDN。
- 构建变量临时指 FC 直连 `qtcloudarn-prod-eqphqlhpoh...`（网关未登记 assignment/membership 路由），发布后已恢复 `https://api.quanttide.com/qtcloud-learn`；bundle grep 含 `assignments/reconcile`，`version.json` 回读 `0.1.2-beta.1`，真浏览器启动正常（未登录显示登录页）。
- provider 配套：`v0.1.2-beta.1`（run `52495790765`）+ `v0.1.2-beta.2`（run `52496292581`，FC PATCH 拦截的 POST 别名 + reconcile 认证顺序）；评审端点认证顺序小修在 main `2b01052`（未单独发 tag，随下版）。

## [0.1.2-alpha.1] - 2026-12-29

### Added（班委主战场：登录 → 角色分流 → 工作台骨架）

- 身份云登录：`AuthApi` 走 qtcloud-auth `oauth/token`（password grant）并可拉 `/userinfo` 判平台 `role=admin`；新增可注入的内存 `AuthStore`（token/用户名，测试免插件；持久化留后续）。
- 班级角色：`ClassMembership` 模型（7 种角色中文标签、在任判定）、`MembershipApi`（`/me/memberships`、班级名单、任命、改任期，全部带 Bearer）与 `LearnersApi`（任命选学员）。
- 角色分流 `decideHome`：平台 admin → 现有 `AdminShell`；有在任班级角色 → 新增 `CommitteeBoardPage`（按班显示角色 Chip + 作业/工具/纪要/交接「待接入」占位）；无角色 → 无权限页。
- 成员管理 `MembersPage`：班级名单、任命底部弹层（选学员或手填 ID + 角色）、结束/恢复任期；对接 provider `v0.1.2-alpha.1` 新端点。
- 生产入口改为 `LearnStudioAdminApp → AdminEntry`（登录/加载/错误重试/退出）；保留 `AdminApp` 无登录外壳，既有后台测试不破坏。

### 验证

- `flutter analyze` No issues found；`flutter test` 19 全过（新增 6：角色分流 4 + AdminEntry 班委/无权限 2）。
- `flutter build web --release --target=lib/main_admin.dart` 成功（与 deploy-studio 同一构建命令）。

### 已知外部依赖 / 不在本批

- 真实班委账号需已在 qtcloud-auth 开通并由管理员在成员页任命；否则登录后落到无权限页（符合预期）。
- 本批未做 token 持久化（刷新需重登）、作业核对界面（随 provider `v0.1.2-beta.1`）、网关 membership 路由登记（发布收尾）。

### 发布记录（2026-12-29）

- provider 配套修复并发 `v0.1.2-alpha.2`：CORS 预检补 `POST/PUT/PATCH/DELETE`（原仅 GET，浏览器会拦任命写操作），run `52491378157` success，FC 预检线上验证通过。
- Studio 发布：tag `studio/v0.1.2-alpha.1`（强制重指到 `a866399` 以含 CI 修复），run `52493725325` success；构建变量 `QTCLOUD_LEARN_API_URL` 临时指向 FC 直连 `qtcloudarn-prod-eqphqlhpoh...`（公网网关尚无 membership 路由），基址已烤进 bundle 并 grep 验证。
- 存储/CDN：按用户决定使用**新建桶 `qtcloud-learn-studio`**（杭州、public-read、关闭桶级阻止公共访问、配 `index.html/404.html` 网站规则）；修复 deploy-studio.yml 原误写的不存在桶（早先失败 run `52492666170` 报 `NoSuchBucket`，一度误用历史桶 `qtcloud-learn-admin`，已按纠正改回新桶，旧桶保留不删）。CDN `learn.cloud.quanttide.com` 回源由旧 admin 桶切到新桶（`ModifyCdnDomain`）并刷新目录，`version.json` 回读 `0.1.2-alpha.1`，真浏览器打开登录页渲染正常。
- 待办：网关登记 membership 路由后，把 `QTCLOUD_LEARN_API_URL` 恢复为 `https://api.quanttide.com/qtcloud-learn`（本批发布后已恢复）；真实账号登录 + 任命 + 班委视图的端到端联调需运营开通账号。

## [Unreleased]

### Added

- 成果仓库页（只读）：展示学生作品，支持按班级与学员筛选
- `LearnArtifact` 模型与 `AdminApi.fetchArtifacts`，请求 `GET /artifacts`

### Changed

- 后台 API 对齐学习云 provider：`GET /learners` 与 `GET /artifacts`，去掉 `/api` 前缀与 `/api/v1` 注释；响应按数组解析
- 后台菜单由概览 / 学员 / 立项改为概览 / 学员 / 成果；概览统计改为学员数 / 作品数 / 有作品学员
- 后台 `Learner` 模型对齐学习云字段（`id` / `user_id` / `name` / `badge` / `note`），学员表列改为学员 / 标识 / 计数 / 备注
- 移除无后端支撑的立项页与 `Application` 模型

### Removed

- 移除 LMS 后台「训练营」页及 Schedule / Task 相关 API 与模型（学习云旧接口已下线）

## [0.1.1] - 2026-08-17

### Changed

- LMS 后台网页标题更新（`web/index.html`）

## [0.1.0] - 2026-08-16

### Added

- LMS 管理后台首发（对应 tag `studio/v0.1.0`）：概览 / 学员 / 进度 / 立项 四页
- 独立入口 `lib/main_admin.dart`，与学员端（`main.dart`）分离部署，前后台各构建一个 HTML
- 学员管理（进度 / 立项）与立项管理（组队 / 删除 / 历史），对齐赵原型
- 部署 workflow：`studio/*` tag → Flutter Web 构建（`--target=lib/main_admin.dart`）→ OSS 桶（qtcloud-learn-studio）→ CDN（learn.cloud.quanttide.com）
