# 开发指南

量潮学习云（`qtcloud-learn`）的开发指引。面向在 provider / studio / lite / cli 做开发、联调与验收的工程师和 agent。

> 状态说明：本页与 `class-workspace.md`、`scope-boundaries.md` 描述 **v0.2.0「班级组织版」的目标架构与契约**；当前已上线实现可能仍是前一版本，以 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md) 为准。目标业务结果见 [ROADMAP.md](https://github.com/quanttide/qtcloud-learn/blob/main/ROADMAP.md)，落地批次见 [TODO.md](https://github.com/quanttide/qtcloud-learn/blob/main/TODO.md)；实现与本文不一致时，先把差异记进 TODO，再改实现或文档，不能把目标设计当现状去排查。

## 文档分区

本书按产品介绍、用户指南、开发指南与 API 参考四个分区组织；四个分区各自写什么、不写什么，各区入口在哪里，见 [文档目录说明](../README.md)。

## 仓库结构

```
src/
├── provider/  # 服务端（Go，HTTP API、持久化、Gitea 只读作品内容）
├── studio/    # 内部班级工作空间（Flutter）
├── lite/      # 公开成果橱窗、班级成员访问与本人提交端（React + Vite）
└── cli/       # 内部管理命令行（Rust）
scripts/
└── import-lite-learners.py  # 历史静态快照导入（默认 dry-run）
manifests/terraform/         # 学习云基础设施
docs/                        # 四分区文档
```

## 开发入口

| 子项目 | 技术栈 | 常用命令（目录以各子项目为准） |
| :-- | :-- | :-- |
| provider | Go | `go test ./...` / `go vet ./...` / `go run ./cmd/server`；迁移 `go run ./cmd/migrate ...` |
| studio | Flutter | `flutter analyze` / `flutter test` / `flutter build web --release --target=lib/main_admin.dart` |
| lite | React + Vite | `npm ci` / `npm run lint` / `npm test` / `npm run build`（脚本以 `package.json` 为准） |
| cli | Rust | `cargo fmt --check` / `cargo clippy --all-targets -- -D warnings` / `cargo test` / `cargo run -- --help` |

provider 本地运行可用 `DATA_DIR` 指向本地 JSON 持久化目录；`OSS_BUCKET` 非空时切换 OSS 整表快照后端。运行配置与接口契约见 [API 参考](../api-references/provider.md)。

测试分层：provider/studio/lite/cli 的单元与组件测试留在各自目录；跨 scope 的端到端与契约验收在 [tests scope](https://github.com/quanttide/qtcloud-learn/blob/main/tests/README.md)，批次与命令见 [tests/TODO](https://github.com/quanttide/qtcloud-learn/blob/main/tests/TODO.md)。

## 事实源与契约约定

- 领域模型以学习管理标准（域仓 `quanttide-learn/docs/specification/`）与 `quanttide-learn-toolkit` 为单一事实源；provider 用类型别名对齐，不在本仓复制一套分叉模型。
- 班级工作空间拥有的实体、可见性分层与提交核对规则见 [class-workspace.md](class-workspace.md) 与 [scope-boundaries.md](scope-boundaries.md)；功能落在哪一端见后者的「端位功能分工」；课程内容、课时与课堂活动归 qtclass，账号—学习者对应关系按 qtclass provider 的只读契约读取。
- 上一代班级成员模型在 v0.2.0-alpha.1 删除，不在新代码里继续引用。
- 新增端点未合入路由前，只写在文档的「规划中」并标注尚未实现；不能写进现行契约或直接调用。

## 重点设计文档

- [班级工作空间与领域模型](class-workspace.md) — 领域实体、学籍即成员身份、班级管理员授权、提交来源与核对。
- [四端边界与数据访问](scope-boundaries.md) — 端位功能分工、公开/本班/本人/管理员四层可见性、qtclass 边界与硬边界。
- [作品托管与公开档案](portfolio-hosting.md) — 两级公开地址、按请求从 Gitea 读取作品内容、托管字段与巡检。
- [API 参考](../api-references/provider.md) — HTTP 接口契约与 v0.2.0 规划中端点。

## 现行设计的变更记录

- **班级工作空间为权威记录源**：班级记录归所在班级，管理员变化只做授权收回与授予；记录不按个人搬家，也不另制快照。理由与边界见 [产品介绍](../intro/class.md)。
- **学籍即成员身份**：`Enrollment` 同时定义名单与班级共享访问资格；退出学籍即失去本班访问，不另建第二套成员表。
- **端位范围以边界文档为准**：Lite 只做公开橱窗、本班共享资源访问、本人作业提交与进度分享；不设个人学习工作台，不承担班级管理。详见 [scope-boundaries.md](scope-boundaries.md)。
- **提交主路径回到学员本人**：学员通过 Lite 提交表单产生提交，班级管理员只做补录并留下来源与操作人；不能只有管理员录入而没有学员入口。
- **管理员授权取代上一代成员模型**：v0.2.0 只保留按班的班级管理员授权，不再在授权模型里表达层级或历史成员状态；旧接口在预发布中退出。
- **作品内容不由学习云复制**：provider 按请求从 Gitea 只读读取作品文件，不建作品静态 OSS/CDN；公开页用 `<iframe srcdoc>` / blob 渲染。原因是作品是网站数据，静态复制会与源工程分叉。

## 相关规划与状态

- [ROADMAP.md](https://github.com/quanttide/qtcloud-learn/blob/main/ROADMAP.md) · [TODO.md](https://github.com/quanttide/qtcloud-learn/blob/main/TODO.md) · [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md) · [CONTRIBUTING.md](https://github.com/quanttide/qtcloud-learn/blob/main/CONTRIBUTING.md)
- 发布历史见各端 `CHANGELOG.md`。
