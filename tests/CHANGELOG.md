# tests CHANGELOG

## [0.2.0-alpha.2] - 2026-12-30

### Added
- 新增 tests 的独立维护规则文档，并在根目录 CONTRIBUTING 中明确主 scope 为 Python 项目

### Changed
- 回填 tests v0.2.0-alpha.1 的发布记录

### Removed
- 移除提交记录中上一代评审字段（破坏性变更）
- 移除 tests 中旧契约的退出用例

## [0.2.0-alpha.2] - 2026-12-30（预发布）

### Added

- `tests/test_legacy_exit.py`：上一代契约退出——上一代端点（`/memberships`、`/me/memberships`、提交评审、课时完成度、自助登记学籍、旧粘贴核对）一律 404/405；提交记录不含 `review_state` / `review_note`（单条、列表、我的提交三处）；班级不含 `course` 等展示字段，建班与更新塞上一代字段直接 400；学员不能自助入班；班级管理权限只认班级管理员授权，无双读。
- 该用例发现 provider 仍序列化 `review_state` 字段（alpha.2 只删了端点没删字段），已在 provider `v0.2.0-beta.2` 修掉。

### Changed

- 共享资源的作品投影断言按 API 参考校正：与匿名作品投影一致（含 `note`），不含内部引用字段；学员公开卡不含 `user_id` 与内部备注。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.2`；仓库根 `pytest` 10 项全部通过。

## [Unreleased]

### Added

- `tests/CONTRIBUTING.md`：tests 维护规则——只验跨端、被测链路必须真、主 scope 是 Python 项目（验收用 Python/pytest 写、仓库根一条命令跑）、用例与业务口径对齐、合成夹具与自备前置、跑法与闸门、版本与发布走 `tests/*` tag、链接与历史不改写。
- 仓根 `CONTRIBUTING.md` 写明主 scope 是 Python 项目（根 `pyproject.toml` 项目名=仓库名、`version` 为 tests 版本、pytest 配置），并在工程闸门加入 tests 行；根 `README.md` 结构补 `pyproject.toml` 与跨端验收跑法。

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### Added

- 根 `pyproject.toml`：项目名 `qtcloud-learn`、tests scope 版本号与 pytest 配置（`testpaths = ["tests"]`）。
- `tests/conftest.py`：身份替身（`/qtcloud-auth/userinfo` 与 `/qtcloud-auth/oauth/token` password grant）、本地真实 provider（内存存储、随机端口）、真实 CLI 与 HTTP 客户端的夹具；每个用例一套新栈。
- `tests/test_provider_loop.py`（pytest）：完整闭环（建班与学籍 → 授予班级管理员 → 布置作业 → 学员本人提交 → 管理员补录 → 名单 → 核对 → 例外处理留痕 → 作品关联 → 本班共享资源与班级进度 → 收回授权后再操作被拒 → 匿名 401 / 跨班 403 / 不存在 404 → 上一代契约路径 404/405）、补录拒绝名单外学员、学员不能代他人提交、共享资源不暴露内部字段、匿名与非本班权限矩阵。
- `tests` 作为独立 scope 发版本：版本号在根 `pyproject.toml`，发布走 `tests/*` tag，发布记录写在本文件。

### Removed

- 删除 `tests/accept-provider.sh`（bash 版验收脚本，由 pytest 套件取代）。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.1`（commit `5281c34`），GitHub Release 预发布；tests 无部署流水线——版本号在根 `pyproject.toml`，tag + Release 即发布。
- 验证：仓库根 `pytest` 5 项全部通过（约 7 秒）。

本文件记录 `tests` scope 的变更。`tests` 是独立 scope，走 `tests/*` tag 线发版本；版本号在根 `pyproject.toml`。

## [0.2.0-alpha.3] - 2026-12-30（预发布）

### Added

- `tests/test_member_access.py`：本班共享资源与本人访问——本班学员读共享资源（同学作品、学员公开档案、班级进度）；匿名只读公开投影（共享资源 401、公开作品集不含内部备注与内部引用字段、学员不含账号与备注）；跨班 403 与不存在 404；本人提交与管理员补录都算已交但来源与操作人分得清；多次提交在核对按最新计、在进度只算一人；学籍外补录被拒；我的提交只含本人；同班内容可见不可互改（学员不能建/改/删作品）；学员为别人提交时请求体 `learner_id` 被忽略。
- `tests/support.py`：用例共用的业务前置（建班与学籍、授予、布置作业、学员本人提交）与上一代契约路径清单。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.3`；仓库根 `pytest` 16 项全部通过。

## [0.2.0-alpha.2] - 2026-12-30（预发布）

### Added

- `tests/test_legacy_exit.py`：上一代契约退出——上一代端点（`/memberships`、`/me/memberships`、提交评审、课时完成度、自助登记学籍、旧粘贴核对）一律 404/405；提交记录不含 `review_state` / `review_note`（单条、列表、我的提交三处）；班级不含 `course` 等展示字段，建班与更新塞上一代字段直接 400；学员不能自助入班；班级管理权限只认班级管理员授权，无双读。
- 该用例发现 provider 仍序列化 `review_state` 字段（alpha.2 只删了端点没删字段），已在 provider `v0.2.0-beta.2` 修掉。

### Changed

- 共享资源的作品投影断言按 API 参考校正：与匿名作品投影一致（含 `note`），不含内部引用字段；学员公开卡不含 `user_id` 与内部备注。

### 发布记录（2026-12-30）

- tag `tests/v0.2.0-alpha.2`；仓库根 `pytest` 10 项全部通过。

## [Unreleased]

### Added

- 2026-12-30：建立 `tests` 独立 scope，配齐 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`；明确本 scope 只放跨端验收，不重复各 scope 的单元/组件测试。
- 2026-12-30：登记首条待建能力：v0.2.0 跨端验收套件（确定性本地栈、权限矩阵、本人提交与管理员补录、对账、例外、Lite 回显）。用例尚未建立。
