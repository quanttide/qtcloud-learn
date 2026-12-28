# 量潮学习云（qtcloud-learn）

> 一句话：把「班级 — 学员 — 学习作品」收拢成一处可信数据，并给学员一个长期、公开、只读的作品档案地址。

量潮学习云是量潮学习管理域（`quanttide-learn`）的云应用，代码仓为 [quanttide/qtcloud-learn](https://github.com/quanttide/qtcloud-learn)。它承接学习管理中的三类核心事实：班级与报名、学习者档案、学生作品；课程内容与课时研发仍归课程云（`quanttide-course`），学习云不复制课程实体。

## 它解决什么问题

在真实 AI 编程/创意课堂里，学员作品普遍以临时链接散落在第三方沙箱（如 `*.app.workbuddy.host` 带 `sharecode`）、个人 Pages、公众号和群消息中，带来三个已被现场记录的问题：

1. **作品会失效**：第三方沙箱回收后链接返回「链接已失效」，学员成果和外部评价一起丢失。
2. **打开有门槛**：部分作品需要代理或特定分享码，外部观众（甚至老师）打不开，反馈回路卡在「没人打开」的起点。
3. **反馈没有落点**：评价主要来自老师，同学和外部观众的反馈停在群聊里，无法沉淀到作品本身和后续迭代。

学习云的目标不是再做一个课程平台，而是让每位学员的每件作品都有一个**量潮自己拥有、长期可访问、能承接反馈与迭代引用**的公开档案。

## 产品构成

| 端 | 形态 | 职责 |
| :-- | :-- | :-- |
| `src/provider` | Go 单二进制 + HTTP API | 班级、报名、学习者、作品的事实源与鉴权；持久化走本地 JSON / OSS |
| `src/lite` | React + Vite 只读静态站，部署于 `lite.learn.cloud.quanttide.com` | 学员公开档案与作品展示，无需登录 |
| `src/studio` | Flutter 管理端 | 班级、学员、成果的管理与审核（面向运营/教学） |
| `src/cli` | Rust 命令行 | 学习云操作与接入（按版本规划推进） |

> 端位的实现完整度不同：provider 与 lite 已有线上版本；studio / cli 的能力以各自 CHANGELOG 与路线图为准，本文档不把规划写成现状。

## 核心领域模型

学习管理标准（见域仓 `docs/specification/index.md`）定义四个实体，学习云 provider 是其实现：

```text
Class（班级） ──1:N── Enrollment（报名） ◀──N:1── Learner（学习者）
Learner ──1:N── LearnArtifact（学生作品） ◀──N:1── Class
LearnArtifact ──0:N── Artifact（办公云产物引用，可选 artifact_refs）
```

- **Class**：`recruiting → running → closed` 三态，只进不退、逐级迁移。
- **Enrollment**：某学员属于某班级的事实记录，同一班级同一学员幂等。
- **Learner**：以 `user_id` 关联身份云账号，公开字段为 `id / name / badge / bio`，内部 `note` 不对匿名公开。
- **LearnArtifact**：学员在班级中产出的作品，含标题、说明、状态文案、URL 与可选的办公云产物引用。

## 公开档案的地址规划

lite 面向「一个学员、多件作品」的信息结构，规划两级稳定地址（**路由与托管能力处于设计/分期实现阶段，落地状态以 [dev-guide/index.md](../dev-guide/index.md) 为准**）：

```text
https://lite.learn.cloud.quanttide.com/learners/<learner-slug>/
https://lite.learn.cloud.quanttide.com/learners/<learner-slug>/portfolios/<work-slug>/
```

- 学员主页：公开学员卡 + 作品列表。
- 作品档案页：可玩/可看的稳定托管版本、作品信息、原始出处，以及反馈与迭代通道的引用。

现有线上 lite 仍是单页档案（通过 `?learner=<id>` 或默认第一位学员切换），嵌套路径的前端路由、作品快照托管与 provider 健康巡检正在按 [作品托管与公开档案方案](../dev-guide/portfolio-hosting.md) 分期建设。

## 边界：学习云管什么、不管什么

- **管**：班级与报名事实、学习者公开/内部资料、作品记录与托管坐标、公开只读投影、作品外链健康与存档状态（规划）。
- **不管**：课程内容与课时（课程云）、提案/裁决/发布的研发治理流程（`qtcloud-devops` 领域）、Git 托管平台本身（`qtcloud-gitea` / `qtcloud-github` 适配器）。
- 作品在 Gitea 提案箱中的评审与在 GitHub 的定稿，学习云只保存**引用坐标**（`proposal_ref` / `publish_ref`），不实现研发治理状态机。

## 继续阅读

- [用户指南](../user-guide/index.md)：学员、教师/运营、外部观众分别怎么用
- [开发指南](../dev-guide/index.md)：仓库结构、本地开发、作品托管与路由方案
- [API 参考](../api-references/provider.md)：provider 当前已实现的 HTTP 接口
