# 量潮学习云 (`qtcloud-learn`)

量潮学习云的班级组织工作空间。

## 定位

学习云主要服务内部班级管理：用班级工作空间保存班级的权威记录，班级管理员在 Studio 里管理作业、提交登记、学籍对账、例外与作品；平台管理员授予或收回班级管理员权限、处理跨班与规则外裁决。学员通过 Lite 登录访问本班共享资源（含同学的作品与公开档案）与本人记录，并在 Lite 填写本人作业提交表单；同班同学资源只读；课堂学习活动归 [量潮课堂（qtclass）](../qtclass)。账号—学习者对应关系由 qtclass provider 提供。

- 班级与学籍（Enrollment）
- 班级管理员授权与班级工作空间
- 作业、提交登记与作品关联
- 学籍对账与例外处理
- Lite：公开成果橱窗、本班资源访问与本人作业提交
- CLI：AI 与自动化完成全部内部管理读写的入口

## 仓库结构

```
src/
├── provider/  # 服务端（Go）
├── studio/    # 内部班级工作空间（Flutter）
├── cli/       # AI 的完整内部管理入口（Rust）
└── lite/      # 公开成果橱窗、本班资源与本人作业提交（React + Vite 静态站）
docs/          # 文档 scope（四分区：intro / user-guide / dev-guide / api-references）
tests/         # 跨端验收 scope（跨 scope 的端到端与契约测试）
```

## 版本规划

- 根索引：[ROADMAP.md](ROADMAP.md)（业务定位与正式版索引）· [TODO.md](TODO.md)（预发布版本索引）· [STATUS.md](STATUS.md)（当前状态）
- 端位规划（正式版在 ROADMAP，预发布在 TODO）：[provider](src/provider/ROADMAP.md)（[TODO](src/provider/TODO.md)）· [lite](src/lite/ROADMAP.md)（[TODO](src/lite/TODO.md)）· [studio](src/studio/ROADMAP.md)（[TODO](src/studio/TODO.md)）· [cli](src/cli/ROADMAP.md)（[TODO](src/cli/TODO.md)）
- 支撑 scope：docs（[ROADMAP](docs/ROADMAP.md) / [TODO](docs/TODO.md)）· tests（[ROADMAP](tests/ROADMAP.md) / [TODO](tests/TODO.md)）；文档随应用交付，测试只做跨端验收，均不单独打应用 tag。
- 固定规则与文档分工见 [CONTRIBUTING.md](CONTRIBUTING.md)；AI 维护特殊文件的规则见 [AGENTS.md](AGENTS.md)。
- 规划中的版本号均为建议，实际发版与 tag 由人工确认。

## 文档

- [文档分区与索引](docs/README.md) — 四个分区各写什么；docs scope 入口
- [产品介绍](docs/intro/index.md) — 班级工作空间定位、价值与四端分工
- [用户指南](docs/user-guide/index.md) — 平台管理员、班级管理员、学员与访客的操作线（v0.2.0 班级组织版目标）
- [开发指南](docs/dev-guide/index.md) — 架构、领域模型、端位边界、作品托管与开发约定
- [API 参考](docs/api-references/provider.md) — provider HTTP 接口与规划中端点
- 重点设计：[班级工作空间与领域模型](docs/dev-guide/class-workspace.md) · [四端边界与数据访问](docs/dev-guide/scope-boundaries.md) · [作品托管与公开档案](docs/dev-guide/portfolio-hosting.md)
- [测试 scope](tests/README.md) — 跨端验收与测试分层
- [状态报告](STATUS.md) — 各端当前版本、部署与线上事实
- [AI 维护规则](AGENTS.md) — STATUS / ROADMAP / TODO / CHANGELOG 的维护边界

## 开发

见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。
