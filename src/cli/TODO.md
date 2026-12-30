# cli TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前基线（事实）

- `Cargo.toml`：crate `qtcloud-learn-cli`、bin `qtcloud-learn`、version `0.0.1`、edition 2021；当前仅为骨架（`version` + `learner`），尚无正式 tag 与发布流水线。
- 原 `v0.1.0` 只读核心与 `v0.1.1` 运维命令计划并入 `cli/v0.2.0`，不单独发版。

## 下一正式版 v0.2.0（破坏性更新，待用户发令，属 0.2 列车）

目标：CLI 成为 AI 的内部管理完整操作入口，覆盖 provider v0.2.0 对平台管理员与班级管理员的全部业务读与写；不持有学员身份；调用者权限随 token 由 provider 判定；机器可读输出、非交互可脚本化。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1` | 完整内部管理命令面：平台管理与班级管理的读/写命令（班级、管理员授权、学籍、作业、补录提交、学籍对账、例外处理、作品关联与巡检）；统一 API 客户端、token、`--json` 与退出码 | 命令覆盖率矩阵覆盖 provider 内部管理业务动作且空缺为 0；mock 测试全绿；三闸门绿 |
| `v0.2.0-alpha.2` | 契约与文档收口：权限差异与错误码文案、命令文档与 AI 调用示例；移除上一代只读命令/旧字段/旧参数/旧别名 | 旧契约按新契约失败；文档与命令一致 |
| `v0.2.0-beta.1` | 线上冒烟与三平台构建：正式 token 下平台管理员与班级管理员权限矩阵、授权与补录提交闭环 | 真实 provider 冒烟通过；越权 403、匿名 401 明确退出；三平台构建通过；发布并回读 |
| `v0.2.0-rc.1` | 只修阻塞、冻结命令契约、release 流水线与 CHANGELOG | 用户发令后发布 |
| `v0.2.0` | 正式版 | 用户发令后切版本/tag/发布 |

### v0.2.0-alpha.1 任务清单

- [ ] **命令覆盖率矩阵**：列清 provider v0.2.0 的内部管理全部业务读/写动作（平台管理员与班级管理员），逐条对应 CLI 命令；验收时矩阵空缺为 0；不代学员身份。
- [ ] **完整管理命令**：覆盖班级与管理员授权（平台管理员）、学籍名单、作业、补录提交、学籍对账、例外处理、作品关联与巡检；读命令含班级、学员、作业、提交、对账与作品。
- [ ] **API 客户端**：`--base-url` > `QTCLOUD_LEARN_API_BASE` > 默认 `https://api.quanttide.com/qtcloud-learn`；统一解析 JSON 与 `{error:{code,message}}`，按状态与传输错误映射退出码。
- [ ] **token 与权限**：`--token` / `QTCLOUD_LEARN_TOKEN` 注入 Bearer；不打印、不落盘；不实现角色判定，权限由 provider 决定；401/403 明确退出。
- [ ] **机器可读输出**：所有查询与写入支持 `--json`；表格默认人类可读；退出码稳定；无交互式确认或提示，适合 AI/脚本调用；不可逆写命令要求显式确认参数。
- [ ] **测试**：`tests/cli.rs` 用 `TcpListener` mock，覆盖成功、401/403、404、连接失败、`--json`、写入请求路径与 body；不依赖真实网络。
- [ ] **闸门**：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿；README 与命令文档同步。

### 外部依赖

- provider `v0.2.0-alpha.1` 起的契约（管理员授权、补录提交）与 `v0.2.0-alpha.3` 的班级成员访问接口；命令面按 provider 契约冻结后对齐。CLI 可与 provider 同批开发 mock，真实冒烟在 beta 阶段完成。
