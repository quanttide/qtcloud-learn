# tests CHANGELOG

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

## [Unreleased]

### Added

- 2026-12-30：建立 `tests` 独立 scope，配齐 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`；明确本 scope 只放跨端验收，不重复各 scope 的单元/组件测试。
- 2026-12-30：登记首条待建能力：v0.2.0 跨端验收套件（确定性本地栈、权限矩阵、本人提交与管理员补录、对账、例外、Lite 回显）。用例尚未建立。
