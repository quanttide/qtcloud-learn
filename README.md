# 量潮学习云 (`qtcloud-learn`)

量潮学习云是以学生为中心的教学平台。

## 定位

学习云是以学生为中心的教学平台：班级是集体学习的载体，围绕学员在班级里的一次一次作业，记下他做了什么、因此产生了什么能力。用班级工作空间保存班级的记录，班级管理员在 Studio 里管理作业、查看本人提交与补录、学籍核对、例外与作品；平台管理员授予或收回班级管理员权限、处理跨班与规则外裁决。学员通过 Lite 登录访问本班共享资源（含同学的作品、学员公开档案与同学进度）与本人记录，并在 Lite 填写本人作业提交表单；本班内容互相可见、不替别人改内容；课堂学习活动归 [量潮课堂（qtclass）](../qtclass)。登录身份由身份云提供，学习者与账号的对应关系由学习云自己保存。

- 班级与学籍（Enrollment）
- 班级管理员授权与班级工作空间
- 作业、本人提交与补录、作品关联
- 学籍核对与例外处理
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
pyproject.toml # 主 scope 的 Python 项目定义（项目名=仓库名、tests 版本、pytest 配置）
```

## 版本规划

- 根索引：[ROADMAP.md](ROADMAP.md)（业务定位与正式版索引）· [TODO.md](TODO.md)（预发布版本索引）· [STATUS.md](STATUS.md)（当前状态）
- 端位规划（正式版在 ROADMAP，预发布在 TODO）：[provider](src/provider/ROADMAP.md)（[TODO](src/provider/TODO.md)）· [lite](src/lite/ROADMAP.md)（[TODO](src/lite/TODO.md)）· [studio](src/studio/ROADMAP.md)（[TODO](src/studio/TODO.md)）· [cli](src/cli/ROADMAP.md)（[TODO](src/cli/TODO.md)）
- 支撑 scope：docs（[ROADMAP](docs/ROADMAP.md) / [TODO](docs/TODO.md)）· tests（[ROADMAP](tests/ROADMAP.md) / [TODO](tests/TODO.md)）；文档随应用交付走 `docs/*` tag，测试只做跨端验收走 `tests/*` tag（版本在根 `pyproject.toml`）。
- 固定规则与文档分工见 [CONTRIBUTING.md](CONTRIBUTING.md)；AI 维护特殊文件的规则见 [AGENTS.md](AGENTS.md)。
- 规划中的版本号均为建议，实际发版与 tag 由人工确认。

## 文档

- [文档站](https://docs.learn.cloud.quanttide.com) — 介绍、用户指南、开发指南与 API 参考（`docs/*` tag 发布）
- [文档分区与索引](docs/README.md) — 四个分区各写什么；docs scope 入口
- [产品介绍](docs/intro/index.md) — 以学生为中心的学习云：学员、班级与作业
- [用户指南](docs/user-guide/index.md) — 平台管理员、班级管理员、学员与访客的操作线
- [开发指南](docs/dev-guide/index.md) — 架构、领域模型、端位边界、作品托管与开发约定
- [API 参考](docs/api-references/provider.md) — provider HTTP 接口与规划中端点
- 重点设计：[班级工作空间与领域模型](docs/dev-guide/class-workspace.md) · [四端边界与数据访问](docs/dev-guide/scope-boundaries.md) · [作品托管与公开档案](docs/dev-guide/portfolio-hosting.md)
- [测试 scope](tests/README.md) — 跨端验收与测试分层
- [状态报告](STATUS.md) — 各端当前版本、部署与线上事实
- [AI 维护规则](AGENTS.md) — STATUS / ROADMAP / TODO / CHANGELOG 的维护边界

## 开发

见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。

跨端验收在仓库根跑 `pytest`（规则见 [tests/CONTRIBUTING.md](tests/CONTRIBUTING.md)）。
