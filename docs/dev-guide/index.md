# 开发指南

量潮学习云（`qtcloud-learn`）的开发指引：四端各管什么、仓库怎么放、本地怎么跑。

> 状态说明：文档按 **v0.2.0「班级组织版」** 已实现的能力写；各端已上线版本与线上事实以 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md) 为准。目标业务结果见 [ROADMAP.md](https://github.com/quanttide/qtcloud-learn/blob/main/ROADMAP.md)，落地批次见 [TODO.md](https://github.com/quanttide/qtcloud-learn/blob/main/TODO.md)。

## 端位分工

| 端 | 做什么 | 不做什么 |
| :-- | :-- | :-- |
| provider（Go） | 唯一业务数据源：班级、学籍、作业与提交、核对与例外、学员作品与内容只读读取、本班共享资源 | 不做界面、不存课程内容、不提供账号绑定 |
| studio（Flutter） | 班级工作空间：只读学籍名单、学员资格与历史、练习与考试（含通过者资格状态）、提交与补录、核对与例外、作品关联与解除、设置里的管理员授权 | 不做公开页面与学员提交入口，不做建班、学习者建档、学籍导入与作品建档 |
| lite（React + Vite） | 公开成果橱窗、本班共享资源访问、本人作业提交 | 不做班级管理，不做同班互改 |
| cli（Rust） | 内部管理自动化；AI 与自动化在授权范围内的读写入口；平台管理员建班、学习者建档、学籍导入与作品建档走这里 | 不代持学员身份、不内置或打印密钥 |

课程内容、课时与课堂活动归 qtclass；学习者与账号的对应关系由学习云自己保存（`Learner.user_id` 与身份云 `sub` 一一对应），学习云不提供账号绑定、换绑或解绑入口。班级管理员按班授权，同班可多名；平台管理员取身份云 `role=admin`。各类使用者怎么动手见 [用户指南](../user-guide/index.md)，接口与字段见 [API 参考](../api-references/provider.md)。作业与考试的类型、状态机与写入路径见 [作业与考试](assignment-and-exam.md)。

## 仓库结构

```
src/
├── provider/  # 服务端（Go，HTTP API、持久化、作品内容只读读取）
├── studio/    # 班级工作空间（Flutter）
├── lite/      # 公开橱窗、班级成员访问与本人提交端（React + Vite）
└── cli/       # 内部管理命令行（Rust）
manifests/     # 基础设施
docs/          # 四分区文档
```

## 本地验证

| 子项目 | 常用命令 |
| :-- | :-- |
| provider | `go vet ./...` / `go test ./...` / `go run ./cmd/server` |
| studio | `flutter analyze` / `flutter test` |
| lite | `npm ci` / `npm run lint` / `npm test` / `npm run build` |
| cli | `cargo fmt --check` / `cargo clippy --all-targets -- -D warnings` / `cargo test` |
| tests（跨端验收） | 仓库根 `pytest`（本地起 provider 与身份替身，另含用无头 Chromium 跑的 Lite 与 Studio 页面用例，需 `playwright`） |

领域模型以学习管理标准与 `quanttide-learn-toolkit` 为单一事实源，provider 用类型别名对齐，不在本仓复制分叉模型。跨 scope 的端到端与契约验收在 [tests scope](https://github.com/quanttide/qtcloud-learn/blob/main/tests/README.md)（命令与批次见 [tests/TODO](https://github.com/quanttide/qtcloud-learn/blob/main/tests/TODO.md)）。
