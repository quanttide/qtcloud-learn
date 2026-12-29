# 量潮学习云 (`qtcloud-learn`)

AI 原生学员学习中心。

## 定位

承接学员侧学习能力，与 [量潮课程云](../qtcloud-course)（内容生产侧）、[量潮课堂](../qtclass)（客户端）构成闭环：

- 学员注册与认证（身份云）
- 选课 / 报名
- 学习进度追踪
- 考核提交与成绩
- 付费 / VIP 权益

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

- [产品介绍](docs/intro/index.md) — 定位、产品构成、领域模型与边界
- [用户指南](docs/user-guide/index.md) — 外部观众 / 学员 / 教师运营怎么用
- [开发指南](docs/dev-guide/index.md) — 本地开发、契约约定与重点设计
- [API 参考](docs/api-references/provider.md) — provider 现行 HTTP 接口
- 重点方案：[作品托管与公开档案](docs/dev-guide/portfolio-hosting.md)（两级 URL、快照托管、外链巡检，规划中能力已显式标注）

## 开发

见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。
