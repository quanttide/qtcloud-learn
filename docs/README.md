# 学习云文档

本目录是量潮学习云（`qtcloud-learn`）的文档集合，按读者和要回答的问题分四个分区。文档只写各自范围内的内容，规划与现状不混在正文里。

| 分区 | 回答什么 | 主要读者 | 入口 |
| :-- | :-- | :-- | :-- |
| 产品介绍 `intro/` | 为什么要有学习云、它替谁承担哪一段、边界在哪 | 决策者、新参与者 | [intro/index.md](intro/index.md) |
| 用户指南 `user-guide/` | 平台管理员、班级管理员、学员与访客怎么把事情做完 | 使用者 | [user-guide/index.md](user-guide/index.md) |
| 开发指南 `dev-guide/` | 各端分工、仓库结构与本地怎么跑 | 开发者与 agent | [dev-guide/index.md](dev-guide/index.md) |
| API 参考 `api-references/` | provider 的 HTTP 接口契约 | 集成方 | [api-references/provider.md](api-references/provider.md) |

## docs scope

`docs` 是与 `src/<端>` 并列的独立 scope，维护自己的特殊文件与文档维护规则：

- [README.md](README.md)（本页）— 分区索引与读者边界
- [ROADMAP.md](ROADMAP.md) — 正式版规划与读者价值
- [TODO.md](TODO.md) — 文档站版本线与随应用交付的文档任务
- [CHANGELOG.md](CHANGELOG.md) — 文档内容变更
- [CONTRIBUTING.md](CONTRIBUTING.md) — 文档维护规则

文档内容随应用版本一起交付；文档站另走自己的 `docs/*` tag 线——GitHub Release published 触发 `.github/workflows/deploy-docs.yml`（只有正式 release 与 tag 含 `-rc.` 的 rc 预发布才部署，alpha/beta 预发布不部署云上）用 MyST 建站（站点配置见 [myst.yml](myst.yml)），发布到 <https://docs.learn.cloud.quanttide.com>。规划口径见根 [ROADMAP.md](../ROADMAP.md) 与 [TODO.md](../TODO.md)，当前事实见 [STATUS.md](../STATUS.md)。

## 其他口径

- 正式版业务定位与规划见根 [ROADMAP.md](../ROADMAP.md)，预发布计划见 [TODO.md](../TODO.md)。
- 当前版本、部署与线上事实只写在 [STATUS.md](../STATUS.md)。
- 长期固定规则见 [CONTRIBUTING.md](../CONTRIBUTING.md)；AI 维护特殊文件的规则见 [AGENTS.md](../AGENTS.md)。
- 已发布变更见各端 `CHANGELOG.md`。
- 文档若描述尚未上线的目标设计，在开头写明状态；API 参考只写当前可调用的契约，上一代已停用的接口与字段单列在文末「已退出的上一代契约」，不得混进现行章节。
