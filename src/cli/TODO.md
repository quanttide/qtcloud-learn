# cli TODO（执行任务单）

> **分工（2026-12-29）**：本文件承载 CLI **命令实现、测试与预发布任务**；CLI 业务定位与正式版见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)。

> **2026-12-29 定位补充**：班委写操作主界面在 Studio；CLI 只做只读/运维与可选班委只读摘要，不做核对/纪要/交接写命令。全局列车见应用根 [TODO.md](../../TODO.md)。
>
> 版本策略（2026-12-28）：只读核心随首个正式 `v0.1.0` 发布；巡检/archive 等新增命令走兼容的 `v0.1.1`；班委只读摘要随 provider T1–T3 端点以新增子命令加入 `v0.1.x`；命令面 breaking 重构留 `v0.2.0`。

> Rust CLI 可派发任务。当前只细化 `0.1.0-alpha.1`（learner + artifact 只读）；运维巡检命令依赖 provider `0.1.1`，列标题级。版本号未拍板前不改 `Cargo.toml` 的 `version`、不打 `cli/*` tag。

## 当前基线

- `Cargo.toml`：crate `qtcloud-learn-cli`、bin `qtcloud-learn`、version `0.0.1`、edition 2021；依赖 clap/ureq/serde。
- 源码：`src/main.rs`（`version` + `Learner` 子命令分发）、`src/lib.rs`、`src/api.rs`、`src/commands/learner.rs`、`src/commands/mod.rs`；`tests/` 存在。
- 旧多实体命令已移除；无 tag、无 release 流水线。

---

## `0.1.0-alpha.1`：learner/artifact 只读命令（一个可独立验收组）

- [ ] `api.rs` 收敛 base-url 解析：`--base-url` > `QTCLOUD_LEARN_API_BASE` > 默认 `https://api.quanttide.com/qtcloud-learn`；统一 GET JSON 与错误解析（非 2xx 读 `{error:{code,message}}`，返回带退出码分类的错误）。
- [ ] 全局 token：`--token`/`QTCLOUD_LEARN_TOKEN` 注入 `Authorization: Bearer`（公开读可缺省）。
- [ ] 完善 `learner list`（表格：id/name/badge）与 `learner get <id>`（默认键值/表格，`--json` 透传）。— 位置：`src/commands/learner.rs`。
- [ ] 新增 `src/commands/artifact.rs` 并在 `Commands` 注册 `Artifact`：`artifact list [--learner ID] [--class ID] [--json]`（query 参数 URL-encode）、`artifact get <id> [--json]`；表格列 id/learner/title/state/url（长 url 截断，`--json` 给全量）。
- [ ] `main.rs`/`lib.rs` 接线；`version` 保持读 `CARGO_PKG_VERSION`。
- [ ] 测试：`tests/cli.rs` 用 `TcpListener` mock，覆盖 `learner list` 200、`artifact list?learner_id=` 查询串、`get` 404 退出码、连接失败退出码、`--json` 原样输出；不依赖真实网络。
- [ ] 闸门：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿；本机 crates 代理问题用 `cargo --config 'http.proxy=""' ...`（不写进仓库配置）。

**迭代上限**：不做 class/enrollment/progress 写命令、不做 check-links（provider 端点未上线）、不发版；若时间不足，先交 learner/artifact 的 `list/get --json` 最小集，表格美化置后。

## `0.1.0-alpha.2`（标题级）

- [ ] 输出格式统一：`--json`/`--jq`（或外部 jq 约定）、分页/limit（若 provider 支持）、字段缺失容错。
- [ ] README 命令示例与 `docs/api-references/provider.md` 对齐；补 shell completion 评估。

## `0.1.0-rc.1` / `0.1.0`（标题级，需用户拍板）

- [ ] 三平台矩阵构建、`release-cli.yml`（tag `cli/v*`）、CHANGELOG 版本节与 `Cargo.toml`/`Cargo.lock` 同批改号。
- [ ] 线上对 `api.quanttide.com/qtcloud-learn` 冒烟（5 学员/17 作品）。

## `0.1.1-beta.1` / `0.1.1`（标题级，兼容增量，依赖 provider `0.1.1-beta`）

- [ ] `artifact check-links [--id ID]` → `POST /admin/artifacts/check-links`（需管理员 token），输出 alive/dead/unknown 表与 `last_checked_at`；404 时提示需 provider ≥0.1.1。
- [ ] `artifact archive <id>` → `POST /admin/artifacts/{id}/archive`。
- [ ] 401/403 引导设置 `QTCLOUD_LEARN_TOKEN`；不回显 token。
- [ ] 命令/参数/退出码的不兼容重构统一另开 `cli/v0.2.0`，不进入 `0.1.x`。

## 明确不在自动任务内

- 改版本号、打 tag、推 crate、配 GitHub release secrets、跨仓改 provider 网关、在命令里实现 Git 网络操作。
