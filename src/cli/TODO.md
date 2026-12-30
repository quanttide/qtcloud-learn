# cli TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。

## 当前基线（事实）

- `Cargo.toml`：crate `qtcloud-learn-cli`、bin `qtcloud-learn`、version `0.0.1`、edition 2021；当前仅为骨架（`version` + `learner`），尚无正式 tag 与发布流水线。

## v0.1.0 预发布序列

目标正式版 `v0.1.0` 见 [ROADMAP.md](ROADMAP.md)。当前只细化 `cli/v0.1.0-alpha.1`。

### cli/v0.1.0-alpha.1（当前批）learner/artifact 只读命令

- [ ] `api.rs` 收敛 base-url 解析：`--base-url` > `QTCLOUD_LEARN_API_BASE` > 默认 `https://api.quanttide.com/qtcloud-learn`；统一 GET JSON 与错误解析（非 2xx 读 `{error:{code,message}}`，带退出码分类）。
- [ ] 全局 token：`--token` / `QTCLOUD_LEARN_TOKEN` 注入 `Authorization: Bearer`；不回显 token。
- [ ] 完善 `learner list`（表格：id/name/badge）与 `learner get <id>`（默认键值/表格，`--json` 透传）。位置：`src/commands/learner.rs`。
- [ ] 新增 `src/commands/artifact.rs` 并注册 `Artifact`：`artifact list [--learner ID] [--class ID] [--json]`（query URL-encode）、`artifact get <id> [--json]`；表格列 id/learner/title/state/url（长 url 截断，`--json` 全量）。
- [ ] `main.rs` / `lib.rs` 接线；`version` 保持读 `CARGO_PKG_VERSION`。
- [ ] 测试：`tests/cli.rs` 用 `TcpListener` mock，覆盖 `learner list` 200、`artifact list?learner_id=` 查询串、`get` 404 退出码、连接失败退出码、`--json` 输出；不依赖真实网络。
- [ ] 闸门：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿（代理问题用 `cargo --config 'http.proxy=""' ...`，不写进仓库配置）。

**出口判据**：上述 mock 测试与三闸门绿；`cli/v0.1.0-alpha.1` 可构建（不依赖真实网络）。

### cli/v0.1.0-alpha.2（候选，标题级）

**范围**：输出格式统一（`--json`/约定）、分页/limit（若 provider 支持）、字段缺失容错；README 命令示例与 provider 文档对齐；shell completion 评估。

### cli/v0.1.0-rc.1（待发令）

**范围**：只修阻塞、冻结命令契约；三平台矩阵构建、`release-cli.yml`（tag `cli/v*`）、CHANGELOG 版本节；线上对 `api.quanttide.com/qtcloud-learn` 冒烟（学员/作品）。正式 `v0.1.0` 与发 tags/发布需用户发令。

### cli/v0.1.1-beta.1（候选，兼容增量，依赖 provider 0.1.1-beta）

**范围**：`artifact check-links [--id ID]`（`POST /admin/artifacts/check-links`，管理员 token，输出 alive/dead/unknown 与 `last_checked_at`；404 提示需 provider ≥0.1.1）；`artifact archive <id>`（`POST /admin/artifacts/{id}/archive`）；401/403 引导设置 `QTCLOUD_LEARN_TOKEN`。不兼容重构留 `v0.2.0`。

### cli/v0.2.0（破坏性，规划，待发令）

**范围**：跟随 provider v0.2 单一新契约（班级管理员授权、登记提交与新只读查询），删除旧字段/旧命令/旧参数/别名与旧退出码；不保留兼容层或双读。**出口**：旧契约明确失败，CHANGELOG 提供迁移说明。
