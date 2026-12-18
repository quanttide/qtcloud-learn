# 开发指南

量潮学习云的开发指引。

## 仓库结构

```
src/
├── provider/  # 服务端（Go）
├── studio/    # 客户端（Flutter）
├── cli/       # 命令行工具（Rust）
└── lite/      # 学员作品合集站（React + Vite 静态站）
```

## 入门

| 子项目 | 技术栈 | 命令 |
|--------|--------|------|
| provider | Go | `go test ./...` / `go run ./cmd/server` |
| studio | Flutter | `flutter test` / `flutter run -d linux` |
| cli | Rust | `cargo test` / `cargo run -- version` |
| lite | React + Vite | `npm test` / `npm run build`（目录 `src/lite`） |

## 相关文档

- [ROADMAP.md](roadmap.md) — 产品路线图
- [learning-profile.md](learning-profile.md) — 学习管理档案设计
- [class-management.md](class-management.md) — 学习云承接班级与学习管理规划
- `src/*/ROADMAP.md` — 各 scope 详细路线图
