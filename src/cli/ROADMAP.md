# cli ROADMAP

qtcloud-learn 命令行（`src/cli/`，Rust，crate `qtcloud-learn-cli`，bin `qtcloud-learn`；当前 `0.0.1`，无 release tag/流水线）。现状是重写后的骨架：clap 仅 `version` 与 `learner` 命令组，API 客户端 `src/api.rs`（ureq），旧的 student/class/enrollment/progress/assessment 子命令与 `/api/v1` 前缀已移除。下一版 `v0.1.0`：提供**与 provider 现行契约一致的 learner / artifact 只读与运维命令**，让教师/agent 能在终端查学员、查作品、跑外链巡检，调用链为 `qtcloud-learn learner/artifact ... → https://api.quanttide.com/qtcloud-learn`。

## v0.1.0（建议）：对齐四实体的只读 CLI + 托管运维命令

### 做

| 项 | 对应位置 | 验收 |
| :-- | :-- | :-- |
| 全局配置 | `src/main.rs`/`src/api.rs` | `--base-url`（env `QTCLOUD_LEARN_API_BASE`，缺省 `https://api.quanttide.com/qtcloud-learn`）、`--token`（env `QTCLOUD_LEARN_TOKEN`）；退出码：0 成功、2 参数/HTTP 4xx、1 连接/5xx（与仓族 CLI 惯例一致，最终以实现为准） |
| `version` | `main.rs` | 打印 `qtcloud-learn <CARGO_PKG_VERSION>`，无额外字面量版本 |
| `learner list/get` | `src/commands/learner.rs` | `list` 调 `GET /learners`，`get <id>` 调 `GET /learners/{id}`；默认表格，`--json` 原样输出公开投影；404 给可读错误与非零退出 |
| `artifact list/get` | 新增 `src/commands/artifact.rs` | `list [--learner <id>] [--class <id>]` 调 `GET /artifacts`；`get <id>` 调 `/artifacts/{id}`；表格列含 id/作者/标题/状态/url；`--json` 透传 |
| `artifact check-links`（运维） | 新增命令 + `api.rs` | provider `0.2.0` 上线后调 `POST /admin/artifacts/check-links` 并打印 alive/dead/unknown 计数；端点 404 时明确提示「需 provider ≥0.2.0」，不崩溃；需 `--token` 管理员 |
| 本地测试 | `tests/`、`src/commands/*_test` | 用 `TcpListener` mock HTTP 覆盖成功/401/404/连接失败；`cargo fmt --check`、`cargo clippy -D warnings`、`cargo test` 绿 |

### 不做

- 不在 `0.1.0` 做 class/enrollment/progress 的完整写命令（旧实现已删，写操作先由 Studio/provider 承担；按真实使用再排 `0.2.0`）。
- 不在 CLI 实现作品快照抓取/镜像文件（托管固化由 lite `public/works`、OSS 与 provider archive 承担）。
- 不实现 Gitea 提案流程命令；未来只考虑 `proposal_ref` 的读取/跳转。
- 不内置密钥、不把 token 写配置文件明文（首期仅 env/参数，shell 历史风险在帮助中提示）。

### 约束

- 路径无 `/api/v1` 前缀，与 `src/provider/cmd/server/router.go` 逐字一致；错误体解析 `{error:{code,message}}`。
- 网络 git 操作若后续引入，按仓族 AGENTS 用系统 `git` 而非 git2 走网络；本 CLI 首期只做 HTTP，不涉及。
- cargo 命令在本机可能需 `--config 'http.proxy=""'` 绕过本地代理访问 crates.io（环境坑，写入开发者文档而非代码）。
- 版本节奏：`0.0.1` 骨架 → 建议 `0.1.0-alpha.N`（命令面）→ `rc` → `0.1.0`；**版本号、tag 与 release-cli 流水线由用户拍板**，本期不发版。

## 验证

```bash
cd src/cli
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test
cargo run -- version
cargo run -- --base-url http://localhost:8080 learner list
cargo run -- artifact list --learner learner-01-lijiehan
```

线上验收（`cli/v0.1.0` 或对应 tag 发布后）：

- 对 `https://api.quanttide.com/qtcloud-learn` 能列出 5 位学员与 17 件作品；
- 无效 base-url / 404 / 401 均为可读错误 + 非零退出；
- `artifact check-links` 在 provider 0.2.0 就绪后返回真实巡检计数。
