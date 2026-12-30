# qtcloud-learn CLI

量潮学习云命令行工具（`qtcloud-learn`），Rust 编写，对接 `qtcloud-learn/provider`。它是 **AI / 自动化的内部管理完整操作入口**：覆盖平台管理员与班级管理员的业务读与写，不代持学员身份。

业务规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，当前版本、部署与线上事实见 [STATUS.md](../../STATUS.md)；固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。

## 业务范围

- 面向 AI / agent、平台管理员与运营的终端入口；班级管理员可在被授权班级内执行管理动作。
- 以 `qtcloud-auth` token 的权限为边界；非交互、机器可读输出（`--json`）、稳定退出码；不可逆写命令要求显式确认参数。
- 学员本人访问与本人作业提交在 Lite，不在 CLI；CLI 只做内部管理与管理员补录。
- 不内置密钥，不连接数据库直写；所有操作经 provider API。

## 开发

```bash
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test
cargo run -- --help
```

命令实现与 mock 测试约定见 [TODO.md](TODO.md)；当前可用的命令以 `--help` 为准。

## 目录

```
src/main.rs        # 入口与命令注册
src/api.rs         # provider API 客户端
src/commands/      # 只读与内部管理命令
tests/             # 本地和 mock HTTP 测试
```

## 命令面

`class`、`admin`、`enrollment`、`assignment`、`submission`、`reconcile`、`exception`、`artifact`、`shared`、`learner` 覆盖平台管理员与班级管理员的内部管理读写；`--json` 输出 provider 原始结果，默认输出制表符表格；退出码 0 成功、1 一般错误、3 未登录、4 无权限、5 不存在、6 冲突；删除与收回要求 `--confirm`。命令清单以 `qtcloud-learn --help` 为准。

## 环境

- API 基址：`--base-url` 优先于 `QTCLOUD_LEARN_API_BASE`，缺省 `https://api.quanttide.com/qtcloud-learn`。
- 身份：`--token` 或 `QTCLOUD_LEARN_TOKEN` 传入 Bearer token；不打印、不落盘。
