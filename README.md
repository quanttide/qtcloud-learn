# 量潮学习云 (`qtcloud-learn`)

量潮学习云的内部班级管理后台。

## 定位

学习云主要服务内部班级管理：用班级工作空间保存班级的权威记录，班级管理员在 Studio 里管理作业、提交登记、学籍对账、例外与作品；平台管理员授予或收回班级管理员权限、处理跨班与规则外裁决。学员通过 Lite 登录访问本班共享资源（含同学的作品与公开档案）与本人记录，编辑权限按资源与角色受限；课堂学习活动归 [量潮课堂（qtclass）](../qtclass)。账号—学习者对应关系由 qtclass provider 提供。

- 班级与学籍（Enrollment）
- 班级管理员授权与班级工作空间
- 作业、提交登记与作品关联
- 学籍对账与例外处理
- Lite：公开成果橱窗与本班资源访问
- CLI：AI 与自动化操作学习云的完整读写入口

## 仓库结构

```
src/
├── provider/  # 服务端（Go）
├── studio/    # 客户端（Flutter）
├── cli/       # 命令行工具（Rust）
└── lite/      # 公开作品橱窗与学员本人访问（React + Vite 静态站）
```

## 版本规划

- 根索引：[ROADMAP.md](ROADMAP.md)（业务定位与正式版索引）· [TODO.md](TODO.md)（预发布版本索引）
- 端位规划（正式版在 ROADMAP，预发布在 TODO）：[provider](src/provider/ROADMAP.md)（[TODO](src/provider/TODO.md)）· [lite](src/lite/ROADMAP.md)（[TODO](src/lite/TODO.md)）· [studio](src/studio/ROADMAP.md)（[TODO](src/studio/TODO.md)）· [cli](src/cli/ROADMAP.md)（[TODO](src/cli/TODO.md)）
- 固定规则与文档分工见 [CONTRIBUTING.md](CONTRIBUTING.md)。
- 规划中的版本号均为建议，实际发版与 tag 由人工确认。

## 文档

- [产品介绍](docs/intro/index.md) — 历史产品介绍（定位与现状以根 [ROADMAP.md](ROADMAP.md) 为准）
- [用户指南](docs/user-guide/index.md) — 暂为旧版，随 v0.2.0 按班级工作空间模型重写
- [开发指南](docs/dev-guide/index.md) — 本地开发、契约约定与重点设计
- [API 参考](docs/api-references/provider.md) — provider 现行 HTTP 接口
- 重点方案：[作品托管与公开档案](docs/dev-guide/portfolio-hosting.md)（两级 URL、快照托管、外链巡检，规划中能力已显式标注）

## 开发

见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。
