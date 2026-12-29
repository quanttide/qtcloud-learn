# 量潮学习云 (`qtcloud-learn`)

量潮学习云的内部班级管理后台。

## 定位

学习云主要服务内部班级管理：班级管理员在 Studio 里独立管理班级、作业、提交/作品、学籍对账与例外；平台管理员/教师负责任命、跨班与规则外裁决。普通学员的日常学习入口归 [量潮课堂（qtclass）](../qtclass)；账号绑定、学员—班级等业务主数据关系由 qtclass provider 管理，学习云不提供绑定入口。

- 班级与学籍（Enrollment）
- 班级管理员角色与班级工作空间
- 作业、提交与作品关联
- 学籍对账与例外处理
- 公开作品档案（Lite 公开橱窗）

## 仓库结构

```
src/
├── provider/  # 服务端（Go）
├── studio/    # 客户端（Flutter）
├── cli/       # 命令行工具（Rust）
└── lite/      # 学习者公开档案站（React + Vite 静态站）
```

## 版本规划

- 根索引：[ROADMAP.md](ROADMAP.md)（业务定位与正式版索引）· [TODO.md](TODO.md)（预发布版本索引）
- 端位规划（正式版在 ROADMAP，预发布在 TODO）：[provider](src/provider/ROADMAP.md)（[TODO](src/provider/TODO.md)）· [lite](src/lite/ROADMAP.md)（[TODO](src/lite/TODO.md)）· [studio](src/studio/ROADMAP.md)（[TODO](src/studio/TODO.md)）· [cli](src/cli/ROADMAP.md)（[TODO](src/cli/TODO.md)）
- 固定规则与文档分工见 [CONTRIBUTING.md](CONTRIBUTING.md)。
- 规划中的版本号均为建议，实际发版与 tag 由人工确认。

## 文档

- [产品介绍](docs/intro/index.md) — 历史产品介绍（定位与现状以根 [ROADMAP.md](ROADMAP.md) 为准）
- [用户指南](docs/user-guide/index.md) — 外部观众 / 学员 / 教师运营怎么用
- [开发指南](docs/dev-guide/index.md) — 本地开发、契约约定与重点设计
- [API 参考](docs/api-references/provider.md) — provider 现行 HTTP 接口
- 重点方案：[作品托管与公开档案](docs/dev-guide/portfolio-hosting.md)（两级 URL、快照托管、外链巡检，规划中能力已显式标注）

## 开发

见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。
