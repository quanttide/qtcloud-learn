# 开发指南

量潮学习云的开发指引。

## 仓库结构

```
src/
├── provider/  # 服务端（Go）
├── studio/    # 客户端（Flutter）
├── cli/       # 命令行工具（Rust）
└── lite/      # 学习者公开档案站（React + Vite 静态站）
```

## 入门

| 子项目 | 技术栈 | 命令 |
|--------|--------|------|
| provider | Go | `go test ./...` / `go run ./cmd/server` |
| studio | Flutter | `flutter test` / `flutter run -d linux` |
| cli | Rust | `cargo test` / `cargo run -- version` |
| lite | React + Vite | `npm test` / `npm run build`（目录 `src/lite`） |

## 相关文档

- provider plan（`GET /repos/qtcloud-learn/scopes/root/plans`）— 产品路线图（v1.0.0 / v1.1.0 / v1.2.0 / v2.0.0）
- [learning-profile.md](learning-profile.md) — 学习管理档案设计
- [class-management.md](class-management.md) — 学习云承接班级与学习管理规划
- [lite-studio-split.md](lite-studio-split.md) — Lite 与 Studio 职责划分
- provider plan（`GET /repos/qtcloud-learn/scopes/cli/plans`）— 各 scope 详细路线图
