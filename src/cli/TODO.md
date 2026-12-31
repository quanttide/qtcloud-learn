# cli TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

原 `v0.1.0` 只读核心与 `v0.1.1` 运维命令计划并入 `cli/v0.2.0`，不单独发版。

## 下一正式版 v0.2.0（破坏性更新，待用户发令，属 0.2 列车）

目标：CLI 成为 AI 的内部管理完整操作入口，覆盖 provider v0.2.0 对平台管理员与班级管理员的全部业务读与写；不持有学员身份；调用者权限随 token 由 provider 判定；机器可读输出、非交互可脚本化。

本批同时承担 provider 的 beta 验收工具：Studio 与 Lite 的 v0.2.0 批次未启动，provider 的整轮闭环先用 CLI 真实接入来验（建班 → 授予班级管理员 → 布置作业 → 补录 → 学籍名单 → 核对 → 处理例外 → 关联作品 → 读本班共享资源与班级进度 → 收回授权后再操作被拒），学员本人提交由 provider 集成测试与学员 token 调用覆盖。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1`（已发布，tag `cli/v0.2.0-alpha.1`） | 完整内部管理命令面：平台管理与班级管理的读/写命令（班级、管理员授权与我的被授权班级、学籍名单与导入、作业、补录提交、学籍核对、例外列表与处理、作品与关联、本班共享资源读取）；统一 API 客户端、token、`--json` 与退出码 | 命令覆盖率矩阵覆盖 provider v0.2.0 内部管理业务动作且空缺为 0；mock 测试全绿；三闸门绿；能在真实 provider 上跑完整轮闭环并留下机器可读输出 |
| `v0.2.0-beta.1`（已发布） | 收口与线上冒烟（原 `alpha.2` 并入本批）：权限类错误的中文提示、README 命令清单与退出码表、AI 调用示例；命令面复核确认无上一代只读命令/旧字段/旧参数/旧别名；线上只读冒烟 | 文档与命令一致；退出码与错误提示可判；线上只读冒烟通过并留存 `--json` 输出；未带 token 退出码 3、不存在 5；闸门全绿；发布并回读。三平台构建未做（本仓无发布流水线、本机只有 linux 目标） |
| `v0.2.0-rc.1` | 只修阻塞、冻结命令契约、release 流水线与 CHANGELOG | 用户发令后发布 |
| `v0.2.0` | 正式版 | 用户发令后切版本/tag/发布 |

### v0.2.0-alpha.1 任务清单

- [x] **命令覆盖率矩阵**：列清 provider v0.2.0 的内部管理全部业务读/写动作（平台管理员与班级管理员），逐条对应 CLI 命令；验收时矩阵空缺为 0；不代学员身份。
- [x] **完整管理命令**：覆盖班级与管理员授权（平台管理员）、学籍名单、作业、补录提交、学籍核对、例外处理、作品关联与巡检；读命令含班级、学员、作业、提交、核对与作品。
- [x] **API 客户端**：`--base-url` > `QTCLOUD_LEARN_API_BASE` > 默认 `https://api.quanttide.com/qtcloud-learn`；统一解析 JSON 与 `{error:{code,message}}`，按状态与传输错误映射退出码。
- [x] **token 与权限**：`--token` / `QTCLOUD_LEARN_TOKEN` 注入 Bearer；不打印、不落盘；不实现角色判定，权限由 provider 决定；401/403 明确退出。
- [x] **机器可读输出**：所有查询与写入支持 `--json`；表格默认人类可读；退出码稳定；无交互式确认或提示，适合 AI/脚本调用；不可逆写命令要求显式确认参数。
- [x] **测试**：`tests/cli.rs` 用 `TcpListener` mock，覆盖成功、401/403、404、连接失败、`--json`、写入请求路径与 body；不依赖真实网络。
- [x] **闸门**：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿；README 与命令文档同步。

### v0.2.0-alpha.1 验收

- provider v0.2.0 整轮闭环（建班 → 授予 → 布置 → 学员本人提交 → 管理员补录 → 名单 → 核对 → 例外 → 作品关联 → 共享资源与班级进度 → 收回后再操作 403 → 匿名 401 → 旧契约 404）由 tests scope 的 pytest 套件（`tests/test_provider_loop.py`）用本端命令驱动本地真实 provider 跑通（2026-12-30）。

### v0.2.0-beta.1 验收

- 闸门：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test`（4 项）全绿。
- 线上只读冒烟（2026-12-31）：`class list --json` 返回真实班级、`class get` 存在与不存在分别 0 与 5、未带 token 读 `shared get` 退出码 3。
- 未做：跨平台构建（本仓无 CLI 发布流水线、本机只装 linux 目标），待建流水线后补；真实管理员 token 的线上写闭环改由 tests 的跨页面端到端验收覆盖（本地真栈上跑一整轮，不往线上写数据）。

### 外部依赖

- provider `v0.2.0-alpha.4` 已发布：授权、补录、学籍、作业、核对、例外、作品、本班共享资源与班级进度契约均已上线并回读；CLI alpha.1 直接对齐这些契约实现，可先本地起 provider 验，再对线上 provider 冒烟。
