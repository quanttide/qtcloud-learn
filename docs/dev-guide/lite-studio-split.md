# Lite 与 Studio 职责划分

本文界定学习管理端 Studio、学习成果展示端 Lite、Studio 学员端与学习云 Provider 之间的产品边界，并给出公开学习档案的发布授权模型与迁移顺序。

这次调整的本质不是把作品集从 Lite 搬到 Studio，而是建立“学习管理”与“学习成果展示”两套不同的产品视角。Lite 不只是作品集，也不承担完整的学习管理，它是学习者的公开档案展示端。

## 定位与边界

| 产品 | 核心职责 | 主体 | 操作 |
| :--- | :--- | :--- | :--- |
| Studio | 学习管理 | 多学习者 | 管理、审核、归档 |
| Lite | 学习者公开档案 | 单学习者 | 公开展示、只读 |
| Studio 学员端 | 个人学习工作台 | 单学习者 | 登录后的学习活动 |
| Provider | 学习数据服务 | 领域资源 | 数据读写与授权 |

Studio 是管理端，面向组织和班级，承担班级管理、学员管理、成果仓库与学习记录，拥有写权限与审核职责。它的服务对象是运营与教学人员，而不是公开访客。

Lite 是展示端，一个地址只对应一个人，无需登录，只读。它承载学习档案的四区信息架构，产出物只是其中一区，因此不能被称为作品集。

Studio 学员端是登录后的个人学习工作台，服务学习活动本身，例如选课、进度与日程。它与 Lite 的区别在于有没有登录和是否对外：一个用于做，一个用于展示。

Provider 是唯一数据源与领域规则的落点。三个前端都不持有数据副本，各自只消费 Provider 暴露的模型或投影。

为避免定位漂移，约定三条不做：Lite 不做管理动作，也不做登录后的学习工作台；Studio 不承担对外公开页面；三个前端不各自维护数据快照。

## 公开学习档案的发布授权

公开档案的“内容”规格已经存在。学习管理标准明确匿名公开读与内部模型分离，公开学员卡投影为 `id`、`name`、`badge`、`bio`，而 `user_id`、`note`、`artifact_refs` 只对管理员可见。也就是说，公开时能展示哪些字段已有定论，缺的是“这份档案何时、以哪些作品对外”的授权开关。

发布授权不应由作品的管理状态推导，也不应直接挂在作品实体上。建议引入独立的发布控制，并以投影方式对外：

```text
LearnerProfile（发布控制，新增实体）
  learner_id
  status            draft | published
  published_at
  public_artifact_ids   已授权公开展示的作品 id

公开投影 = 学员卡（id / name / badge / bio） + 已授权作品集
```

这样做的理由是三条。第一，发布属于投影层的授权，不是领域事实，写进 `LearnArtifact` 会污染三语言共享契约。第二，撤回发布只需移除授权或改回 `draft`，不必改动作品实体。第三，它与规格已有的“匿名公开读与内部模型分离”一致，公开端永远读投影，内部模型不直接外露。

发布有两级门。档案级由 `status` 控制整页是否可见，`draft` 时公开端返回未发布状态，`published` 时才可读；作品级由 `public_artifact_ids` 控制单件作品是否露出，避免整页发布却带出不该公开的作品。作品的管理状态与这两级门都无关。

`LearnerProfile` 目前不在学习管理标准实体集中，标准只有 Class、Enrollment、Learner 与 LearnArtifact。本文用 `LearnerProfile` 指承载发布状态的发布控制实体，与 `[learning-profile.md](learning-profile.md)` 中描述的四区信息架构不是同一概念。引入它需要先补规格、再同步 toolkit 与 Provider，属于后文阶段三的工作，不能在前端先行落地。

## 管理状态与公开状态

学习管理标准把 `state` 定义为状态文案，取值为已完成、进行中、已同步、已收录、已封版、配套材料。它是自由文案，不是枚举，也没有迁移规则，因此不能被实现成状态机，更不能用来判断公开。

| 维度 | 管理状态 | 公开状态 |
| :--- | :--- | :--- |
| 承载 | `LearnArtifact.state` | `LearnerProfile.status` 与 `public_artifact_ids` |
| 语义 | 成果的管理口径 | 公开展示授权 |
| 修改者 | Studio 管理员 | Studio 管理员，经发布动作 |
| 消费者 | Studio 后台 | Lite 公开端 |

两者正交：一件作品可以处于任意管理状态，同时被授权或不授权公开。Studio 里的归档与状态标记只影响管理视图；Lite 是否展示，只取决于发布授权。

## 档案四区先立框架后接数据

学习档案的四区是合理的信息架构，但不代表四类数据现在都已具备。Lite 先建立页面框架与空态，再逐区接入真实数据，不得用静态假数据填满。

| 区域 | 当前数据 | 依赖 | 阶段 |
| :--- | :--- | :--- | :--- |
| 产出 | LearnArtifact 已有 | 无需新增 | 第一批 |
| 学习轨迹 | 课时完成度为完成事实 | 课程结构归课程云，需跨云组装 | 后续 |
| 考核 | 无服务端来源 | 需先定义考核记录实体 | 后续 |
| 能力画像 | 无模型 | 需先定义画像模型 | 后续 |

产出可以立即落地，因为 Provider 已实现作品的读写。学习轨迹只有课时完成事实，课程结构不在本仓，需要与课程云联合组装。考核目前既无 Provider 资源，也没有共享模型，Studio 里的考核与提交只是本地假数据，不能当作来源。能力画像在 `[learning-profile.md](learning-profile.md)` 中已被标注为需新增，尚无模型。

## 当前能力与前置缺口

在动任何一端之前，有五处现状需要先对齐，否则迁移会把契约偏差放大。

第一，`artifact_refs` 已在新规格中定为可选列表，单值 `artifact_ref` 迁移后废弃，但 toolkit 的 Go 模型仍是单值 `ArtifactRef`，fixture 仍是 `artifact_ref`，契约测试也仍在验证单值。规格先行、实现滞后，属于阶段零必须先收口的口子。

第二，规格已为 Learner 新增公开展示字段 `bio`，并把 `note` 收为内部备注，但 toolkit 的 Learner 仍只有 `name`、`badge`、`note`，没有 `bio`。

第三，Provider 的公开读尚未按公开投影裁剪。当前 `GET /learners` 与 `GET /artifacts` 匿名返回完整模型，`note` 也会下发，与规格的字段分离不一致。

第四，Lite 现在把 `learner.note` 当公开展示导语使用。按规格 `note` 只对管理员可见，公开应改用 `bio`。这是现存的一处越界，重构 Lite 时必须一并纠正。

第五，Studio 后台与 Provider 的契约已经跑偏。`src/studio/lib/admin/admin_api.dart` 调用 `/api/learners` 与 `/api/proposals`，`lib/services/learn_data_service.dart` 仍按 `/api/v1` 注释；而 Provider 明确无版本前缀，也没有 `/proposals` 资源。阶段零必须先核对 Studio 的实际依赖清单，再对齐到真实路由。

此外，`src/lite/src/learners.seed.json` 与 `scripts/import-lite-learners.py` 是导入与测试口径，不能作为 Studio 的正式数据源。

## 迁移阶段

顺序的原则是先让管理端有可信视图，再让展示端读公开投影。任一阶段回滚都不影响已有能力。

| 阶段 | 内容 | 数据依赖 | 验收条件 |
| :--- | :--- | :--- | :--- |
| 零 | 契约与前置对齐 | 无 | toolkit 三语言模型、fixture 与契约测试统一为 `artifact_refs`；Learner 补 `bio`；公开投影字段口径写入文档；Studio 实际依赖清单核对完成 |
| 一 | Studio 成果只读 | LearnArtifact 读接口 | 成果页从 Provider 读取真实作品，支持按班级与学员筛选，不读 seed |
| 二 | Studio 成果管理 | LearnArtifact 写接口 | 改状态文案与归档在 Studio 生效并可回读；不引入状态机；学员详情可见该生产出物 |
| 三 | 公开档案发布模型 | 新增 LearnerProfile 与投影接口 | 草稿档案公开端不可读；发布后只返回 `id`、`name`、`badge`、`bio` 与授权作品；撤回即消失；`note`、`user_id`、`artifact_refs` 不出现在公开响应 |
| 四 | Lite 档案框架 | 公开投影接口 | 单主体页四区骨架渲染，仅产出有真实数据，其余为空态；无静态假数据；页面契约测试改写通过 |
| 五 | Lite 逐区接数据 | 逐区来源就绪 | 轨迹、考核、画像各自独立开关，未就绪时保持空态 |
| 六 | 下线 Lite 聚合视图 | 无 | 多人筛选与汇总视图下线；README、CHANGELOG 与路线图口径一致 |

阶段零与阶段一可以先推进，但阶段一与阶段二只做作品只读与管理，不涉及发布与 Lite 改动，因此可独立验收与回退。阶段三引入新实体前必须先补规格与 toolkit，不能绕过共享契约直接建表。

## 实施进展

截至 2026-12-22，各阶段进展如下。

- 阶段零部分完成：Studio 后台已对齐 Provider 路由（`/learners`、`/artifacts`），`Learner` 已对齐 `id` / `user_id` / `name` / `badge` / `note`，并移除无后端的立项页与 `Application`。
- 阶段零未完成：toolkit 的 `artifact_refs` 与 `Learner.bio` 尚未同步，Provider 公开投影尚未裁剪。
- 阶段一完成：Studio 新增成果仓库只读页，数据来自 `GET /artifacts`，支持按班级与学员筛选。
- 阶段四部分完成：Lite 改为单学习者公开档案，四区骨架落地，产出接真实作品，其余三区为空态，不展示 `note`。
- 阶段三未开始：公开档案发布模型尚未补规格与实现；Lite 当前临时直读 Provider 公开接口，待投影接口就绪后切换。
- 阶段二、五、六未开始。

## 风险

若用 `state` 决定公开，会造成管理语义与展示语义错位，且规格已明确 `state` 只是文案。

若 Lite 直接读内部模型，会泄露 `note`、`user_id` 与 `artifact_refs`，并违反既有规格的字段分离。

若 Studio 学员端与 Lite 都被做成个人档案页，两端会重新重叠。应坚持学员端服务学习活动、Lite 只做公开展示。

若新增发布实体绕过学习管理标准，三语言契约会再次分叉，后续两端各读一套模型。

若把 Lite 的 seed 数据当作正式来源，Stage 验收会被假数据掩盖。

## 相关文档

- [学习云承接班级与学习管理规划](class-management.md)
- [学习管理档案设计](learning-profile.md)
- provider plan（`GET /repos/qtcloud-learn/scopes/root/plans`）
- 学习管理标准（domains 仓 `docs/specification/index.md`）
