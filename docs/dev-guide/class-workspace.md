# 班级工作空间与领域模型（v0.2.0）

> 状态说明：本文给出 v0.2.0「班级组织版」的目标领域模型与权限边界；当前实现状态见 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md)，迁移批次与出口判据见 [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md)。尚未落地的字段与端点在文中标注为「目标」。

## 1. 工作空间是权威事实源

学习云以一**班级工作空间**作为班级记录的归属单位：

- 班级是集体学习的载体（一群人一起学习的地方），不是课程实体，也不是一张工单或项目。
- 班级记录归班，不随管理员个人走。管理员变化时，只收回旧授权、授予新授权；新管理员直接进入同一个班级工作空间。
- 班级管理员是平台管理员在本班授予的**班级管理权限**（目标模型 `ClassAdminGrant`），不是学习者自带的身份，也不是可继承的角色层级。
- 平台管理员管理建班、学籍、班级管理员授权与跨班/规则外事务；班级管理员在自己被授权的班级内完成日常管理。

## 2. 领域模型

| 模型 | 职责 | 关键约束 |
| :-- | :-- | :-- |
| `Class` | 班级与状态 | `id` 调用方提供；生命周期 `recruiting → running → closed` 单向前进 |
| `Learner` | 学习者档案与公开展示字段 | 公开字段 `id / name / badge / bio / slug`；`note` 为内部备注；不再承载登录账号绑定 |
| `Enrollment` | 本班学籍与成员身份 | `class_id + learner_id` 唯一；名单唯一权威；决定本班共享资源与同学进度的读取资格与核对名单 |
| `ClassAdminGrant`（目标） | 班级管理员授权 | `class_id`、`learner_id`、授予人/时间、收回人/时间、状态（有效/已收回）；写权限仅平台管理员；同班可多名有效管理员；收回后再授予产生新记录 |
| `Assignment` | 班级作业 | `class_id`、标题、说明、截止时间、状态；班级管理员或平台管理员布置 |
| `Submission` | 学员对作业的提交 | 作业内以学习者归属；来源区分本人提交与管理员补录（补录记操作人/时间）；可多次提交，历史保留，核对取最新一次 |
| 例外记录 | 核对后的未交、未绑定、名单外个案及处理 | 结论 `confirmed / waived / noted`；处理留痕（人、时间、结论、备注）；可重复处理、列表取最新 |
| `LearnArtifact` | 学员作品 | 作者、班级、作业关联；公开 slug 与托管坐标；内部引用字段不对匿名公开 |

`Assignment`、`Submission` 与例外记录是 v0.1.4 已落地的内部管理能力；v0.2.0 接入 Lite 学员本人提交，并把管理员补录拆成独立的管理员来源。

## 3. 学籍与成员身份

学籍是名单与成员身份的同一条记录，不在学习云里另建第二套成员表。它以 `class_id + learner_id` 唯一，决定本班共享资源（本班学员作品、学员公开档案与同学进度）与本人提交的资格；退出学籍即失去本班访问。班级管理员读取本班数据的前提是其 `ClassAdminGrant` 当前有效；学籍用于校验成员访问与管理员补录的对象是否在本班。按读方划分的可见性表以 [scope-boundaries.md](scope-boundaries.md) 的四层可见性为正本。

## 4. 提交与核对

- **本人提交**：学员在 Lite 登录后为本人本班作业填写提交表单。提交人由登录会话映射到学习者，再校验本班学籍；请求体里的学习者标识不决定提交人。
- **管理员补录**：平台管理员或本班有效班级管理员为学籍内学员补录离线提交，记录来源=管理员补录、操作人与时间；非本班学员不能补录。
- **核对**：以本班学籍（`Enrollment`）为名单，与作业的全部提交记录计算 `total_roster / submitted / missing / outside_roster / duplicate_names / rows`。同一学员多条取最新一条并标重复；名单外提交单列，不并入未交。
- **例外**：未交、未绑定、名单外进入例外列表；处理结论只影响例外记录，不篡改提交事实；处理记录追加保存。

## 5. 与 qtclass 的边界

课程内容、课时与课堂活动归 qtclass；学习者与账号的对应关系由学习云自己保存（`Learner.user_id`），不提供账号绑定、换绑或解绑入口与 API；学习云只保存本班工作空间里产生的作业、提交、作品与过程记录。完整归属表与跨系统读取约定见 [scope-boundaries.md](scope-boundaries.md)。

## 6. 非目标

- 不建统一的课程/项目模型，不把统一身份体系的权限状态机写进 provider。
- 不在学习云做评审、公示与发布治理；对 Gitea、GitHub 原生对象只保存引用。
- 不在 v0.2.0 引入考勤、评分、支付或审批工作流；它们不经本次班级组织版顺带进入。

## 相关文档

- [四端边界与数据访问](scope-boundaries.md)
- [作品托管与公开档案](portfolio-hosting.md)
- [API 参考](../api-references/provider.md) · [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md) · [provider ROADMAP](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/ROADMAP.md)
