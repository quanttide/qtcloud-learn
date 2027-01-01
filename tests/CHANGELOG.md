# tests CHANGELOG

本文件记录 `tests` scope 的变更。`tests` 是独立 scope，走 `tests/*` tag 线发版本；版本号在根 `pyproject.toml`。

## [0.2.0-beta.6] - 2027-01-01

### Added

- `tests/test_class_lifecycle.py`：班级生命周期端到端验收——建班带 `term` 与 `phase` → 匿名报名 401 / 登录学员报名（课堂报名 / 学习中）→ 练习与考试各一条作业 → `GET /classes/{id}/progress` 只算练习、考试类提交不进进度 → 结业记录写入与读取 → 归档后作业与提交写操作 409 `class_archived`、读仍 200。

### Changed

- `tests/test_exam_loop.py`：并发用例去掉 xfail，断言一次 201、一次 409 `exam_attempts_exhausted`、round 无重复；新增资格历史用例（grant / supersede / revoke 事件可查、撤回后当前有效为空）；课程版本过期用例按新口径断言当前有效为空、历史含 expire、v2 通过后新资格取代。

## [0.2.0-beta.5] - 2027-01-01

### Added

- `tests/course_catalog.py`：课程云替身（生产实习期末考四课时 id 与六条判据 id，含闸门判据）；`tests/test_exam_loop.py` 的课时与判据全部从替身取，并断言判分 criterion id 全部来自替身。
- 新增三类模拟用例：窗口边界（now-60s 开、now+2s 关，窗口内成功；sleep 3s 后同 step 再交回 `exam_window_closed` 409）、并发同 step 提交（两线程；存在并发保护缺失时以 `xfail(strict=False)` 记录，reason「并发保护缺失」）、课程版本过期/取代（v1 资格在 v2 建考时标过期，v2 判过后由新资格取代；实现已有该逻辑，断言通过，未设 xfail）。
- `tests/README.md` 新增「不覆盖清单与理由」：FC 冷启动与对象存储驱动差异、邮件与群通知、真身份云登录跳转、判得准不准与真人体验。

### 发布记录（2027-01-01）

- tag `tests/v0.2.0-beta.5`；`uv run pytest tests/test_exam_loop.py -q` 8 项通过（含 1 项 `xfail(strict=False)` 并发保护用例可按实测通过或 xfail）。

## [0.2.0-beta.4] - 2027-01-01

### Added

- `tests/test_exam_loop.py`：考试链路端到端验收（契约级）——考试创建、四步提交（提案/中期/交付/复盘按轮留档）、逐条判定（六条判据）、资格成立；四条否定路径（窗口外提交 409、未过项给通过 400、未判定先查资格为空、重考覆盖资格）。
- 界面冒烟待 lite 考试页。

### 发布记录（2027-01-01）

- tag `tests/v0.2.0-beta.4`；`uv run pytest tests/test_exam_loop.py -q` 5 项通过。

## [0.2.0-beta.3] - 2026-12-31（预发布）

### Added

- `tests/test_end_to_end.py`：跨页面端到端验收——一套真栈上跑一轮完整收作业：平台管理员经 CLI 建班、建档、导入学籍并授予班级管理员；班级管理员在 Studio 登录布置作业；学员在 Lite 登录提交本人作业；班级管理员在 Studio 核对、补录离线提交、处理例外、把作品关联到作业；学员回到 Lite 看到班级进度「已交 2 / 名单 3」、本班作品与本人提交记录；匿名访客只看公开班级与公开作品。替代此前的「真实班级试跑」，不往线上写数据。

### 发布记录（2026-12-31）

- tag `tests/v0.2.0-beta.3`；仓库根 `pytest` 28 项全部通过。

## [0.2.0-beta.2] - 2026-12-30（预发布）

### Added

- `tests/test_studio_browser.py`：Studio 管理链路真浏览器验收（真 provider、真身份替身、按本地栈基址编译的 Studio 网页产物、无头 Chromium 语义树）——平台管理员在授权页授予与收回班级管理员（服务端同步、收回后无权）；班级管理员只进被授权班、看不到授权页、学籍名单只读；班级管理员布置作业、看学员本人提交、从学籍名单补录离线提交、核对并处理例外（结论与操作人落到服务端）；作品关联到作业与解除；390×844 手机视口下从抽屉切页并布置作业、看核对。
- `tests/flutter_ui.py`：Flutter 网页产物的浏览器操作辅助（打开语义树、按可见文案与输入框标签点选与输入，处理窄屏标签合并与节点重建）。
- `tests/conftest.py` 扩充：`studio_dist`（按本地栈基址编译 Studio）、`studio_site`（静态站），与 Lite 共用站点托管。
- 浏览器验收发现两处真实缺陷：班级管理员在 Studio 关联作品时被 provider 以 403 拒绝（修于 provider `v0.2.0-beta.3`）；Studio 作品对话框的「解除」传错参数导致 404（修于 studio `v0.2.0-beta.1`）。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-beta.2`；仓库根 `pytest` 26 项全部通过（含 5 项 Lite 与 5 项 Studio 浏览器用例）。

## [0.2.0-beta.1] - 2026-12-30（预发布）

### Added

- `tests/test_lite_browser.py`：Lite 学员链路的真浏览器验收（真 provider、真身份替身、按本地栈基址编译的 Lite 产物、无头 Chromium）——作业入口走真登录表单 → 看到未提交与班级进度 → 填入提交链接提交 → 页面显示已交且服务端确有来源为学员本人的提交；班级页看到本班学员、班级进度与同学作品（含作品说明、不含来源与内部标识）；「我的」只有本人提交记录；匿名只读公开班级与公开作品（不出现本班共享资源）；有账号无学籍时不给填报、提示联系班级管理员；390×844 手机视口复跑登录与提交，底部三 Tab 顺序为 班级 / 作业 / 我的。
- `tests/conftest.py` 扩充：会话级固定端口（前端产物按基址编译一次、各用例在同一端口重启真栈）、`lite_dist`（按本地栈基址编译 Lite）、`lite_site`（单页静态站）、`browser_page`（无头 Chromium；失败时截图、打印控制台与页面文案；缺 Playwright 或没有可用浏览器时明确跳过并说明原因）；身份替身补跨源放行与预检，供浏览器跨源登录。
- 根 `pyproject.toml` 依赖增加 `playwright`。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-beta.1`；仓库根 `pytest` 21 项全部通过（含 5 项浏览器用例）。

## [0.2.0-alpha.3] - 2026-12-30（预发布）

### Added

- `tests/test_member_access.py`：本班共享资源与本人访问——本班学员读共享资源（同学作品、学员公开档案、班级进度）；匿名只读公开投影（共享资源 401、公开作品集不含内部备注与内部引用字段、学员不含账号与备注）；跨班 403 与不存在 404；本人提交与管理员补录都算已交但来源与操作人分得清；多次提交在核对按最新计、在进度只算一人；学籍外补录被拒；我的提交只含本人；同班内容可见不可互改（学员不能建/改/删作品）；学员为别人提交时请求体 `learner_id` 被忽略。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.3`；仓库根 `pytest` 16 项全部通过。

## [0.2.0-alpha.2] - 2026-12-30（预发布）

### Added

- `tests/test_legacy_exit.py`：上一代契约退出——上一代端点（`/memberships`、`/me/memberships`、提交评审、课时完成度、自助登记学籍、旧粘贴核对）一律 404/405；提交记录不含 `review_state` / `review_note`（单条、列表、我的提交三处）；班级不含 `course` 等展示字段，建班与更新塞上一代字段直接 400；学员不能自助入班；班级管理权限只认班级管理员授权，无双读。
- 该用例发现 provider 仍序列化 `review_state` 字段（provider alpha.2 只删了端点没删字段），已在 provider `v0.2.0-beta.2` 修掉。
- `tests/support.py`：用例共用的业务前置（建班与学籍、授予、布置作业、学员本人提交）与上一代契约路径清单。
- `tests/CONTRIBUTING.md`：tests 独立维护规则（只验跨端、被测链路必须真、主 scope 是 Python 项目、用例与业务口径对齐、合成夹具与自备前置、跑法与闸门、版本与发布、链接与历史）。

### Changed

- 共享资源的作品投影断言按 API 参考校正：与匿名作品投影一致（含 `note`），不含内部引用字段；学员公开卡不含 `user_id` 与内部备注。
- 根 `CONTRIBUTING.md` 写明主 scope 是 Python 项目（根 `pyproject.toml` 项目名=仓库名、`version` 为 tests 版本、pytest 配置），并在工程闸门加入 tests 行；根 `README.md` 结构补 `pyproject.toml` 与跨端验收跑法。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.2`；仓库根 `pytest` 10 项全部通过。

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### Added

- 根 `pyproject.toml`：项目名 `qtcloud-learn`、tests scope 版本号与 pytest 配置（`testpaths = ["tests"]`）。
- `tests/conftest.py`：身份替身（`/qtcloud-auth/userinfo` 与 `/qtcloud-auth/oauth/token` password grant）、本地真实 provider（内存存储、随机端口）、真实 CLI 与 HTTP 客户端的夹具；每个用例一套新栈。
- `tests/test_provider_loop.py`（pytest）：完整闭环（建班与学籍 → 授予班级管理员 → 布置作业 → 学员本人提交 → 管理员补录 → 名单 → 核对 → 例外处理留痕 → 作品关联 → 本班共享资源与班级进度 → 收回授权后再操作被拒 → 匿名 401 / 跨班 403 / 不存在 404 → 上一代契约路径 404/405）、补录拒绝名单外学员、学员不能代他人提交、共享资源不暴露内部字段、匿名与非本班权限矩阵。
- `tests` 作为独立 scope 发版本：版本号在根 `pyproject.toml`，发布走 `tests/*` tag，发布记录写在本文件。

### Removed

- 删除 `tests/accept-provider.sh`（bash 版验收脚本，由 pytest 套件取代）。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.1`（commit `5281c34`），GitHub Release 预发布；tests 无部署流水线。
- 验证：仓库根 `pytest` 5 项全部通过。
