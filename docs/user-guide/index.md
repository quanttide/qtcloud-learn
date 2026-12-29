# 用户指南

量潮学习云有三类使用者，入口和权限不同。本指南按角色说明「能做什么、从哪里进入」，只描述当前已上线能力与明确标注的规划能力。

## 角色与入口

| 角色 | 主要入口 | 是否需要登录 | 核心动作 |
| :-- | :-- | :-- | :-- |
| 外部观众 / 评委 | `lite.learn.cloud.quanttide.com` | 否 | 看学员公开档案、打开并试玩作品、查看作品状态与出处 |
| 学员 | lite 公开档案 + Studio 学员端（建设中） | 看公开页不需要；个人学习活动需要 | 查看自己的作品与班级归属、后续接入反馈与迭代 |
| 教师 / 运营 | Studio 管理端 + provider 管理 API | 需要管理员身份（`role=admin`） | 管理班级/报名/学员/作品，导入存量数据，（规划）触发作品存档与外链巡检 |

## 一、外部观众：看作品、给反馈

### 现在就能用

1. 打开 [lite.learn.cloud.quanttide.com](https://lite.learn.cloud.quanttide.com/)，默认展示一位学员的公开档案；学员切换目前通过 `?learner=<id>` 参数。
2. 在「产出」区看到该学员的作品卡片：标题、说明、班级、状态（已完成 / 进行中 / 配套材料等自由文案）。
3. 点「打开作品 →」在新标签页进入作品。作品可能托管在量潮自有域名，也可能在第三方沙箱或 Pages。

### 规划中的体验（尚未全部上线）

- 每位学员有固定主页 `/learners/<learner-slug>/`，每件作品有独立档案页 `/learners/<learner-slug>/portfolios/<work-slug>/`。
- 作品档案页内直接试玩**量潮存档版本**，不再依赖第三方分享码；原链接作为「原始出处」保留。
- 当第三方原链接失效时，页面自动展示量潮快照并标注「原托管已失效 · 量潮存档版」，而不是 404。
- 作品页提供反馈入口，把意见送入对应迭代通道（Gitea 提案，按作品接入情况开放；未接入时入口置灰）。

> 说明：观众反馈如何变成评审与发布，属于研发治理流程（qtcloud-devops / Gitea 提案箱）。学习云只负责展示反馈入口与关联坐标，不替代评审流程。

## 二、学员：查看自己的学习产出

- **公开档案**：学员无需登录即可查看自己被授权公开的档案与作品；公开页只展示 `id / name / badge / bio` 与作品，不展示内部备注 `note`、身份账号 `user_id`、办公产物引用 `artifact_refs`。
- **作品链接的稳定性**：学员提交作品时，应优先提供**长期可访问、国内无需代理**的地址。第三方 AI 沙箱的临时链接（带 `sharecode`、会被回收）不适合作为唯一作品地址；教师/运营会协助把已定稿作品固化到量潮托管。
- **迭代中的作品**：仍在修改的作品可以保留源工程与迭代通道；定稿后再做存档与公开发布。过程草稿是否公开由学员与课程方按授权确认。
- **个人学习工作台**（Studio 学员端：选课、进度、日程）仍在建设，当前以课堂实际使用的 qtclass / 课程云入口为准。

## 三、教师 / 运营：管理班级、学员与作品

### 已具备的 provider 能力

- 班级：创建/查询/局部更新/删除，状态沿 `recruiting → running → closed` 单向迁移；被报名或作品引用的班级不能删除。
- 报名：学员自助报名（幂等）、管理员按班级查看名单与计数、`POST /admin/enrollments` 导入既有报名。
- 课时完成度：按 `{class_id}:{learner_id}` 记录课时 `lesson_slug` 的完成/撤销，限报名本人。
- 学习者：创建/查询/更新/删除；`user_id` 现有值供登录身份读取与历史兼容，账号绑定/换绑/解绑归 qtclass，学习云不提供绑定入口；公开读按投影裁剪。
- 学生作品：`GET /artifacts`（可按 `learner_id / class_id / class_name` 筛选）、管理员写 `POST/PUT/PATCH/DELETE /artifacts`。

完整字段、错误码与示例见 [API 参考 · 学生作品](../api-references/provider.md#学生作品)。

### 存量数据导入

- 仓库提供 `scripts/import-lite-learners.py`，把 `src/lite/src/learners.seed.json` 的静态学员与作品快照幂等导入学习云（默认 dry-run，加 `--apply` 写入）。
- provider 侧的存量迁移与体检统一走 `src/provider/cmd/migrate`（如 `artifact-refs` 迁移、`user-ids` 重复体检），默认演练、`-apply` 写回。

### 规划中的托管运营能力（尚未实现）

以下能力在 [作品托管与公开档案方案](../dev-guide/portfolio-hosting.md) 中定义，属于下一阶段 provider 增量，**当前版本还不能在界面或 API 中使用**：

- 为作品维护 `slug / hosted_url / source_url / snapshot_at / version / link_status / last_checked_at` 等托管字段；
- `POST /admin/artifacts/{id}/archive` 登记或触发一次快照固化；
- `POST /admin/artifacts/check-links` 批量探测第三方外链并回写 `alive/dead`；
- `POST /admin/artifacts/check-content` 巡检仓内作品文件完整性（缺入口/缺依赖）并回写 `content_check`；
- `GET /admin/artifacts/health` 查看死链、未固化、未接提案的托管台账；
- 作品文件存放：小游戏/图片随 lite 静态站 `public/works/` 部署，视频/大文件走 OSS。

## 常见问题

**Q：为什么有的作品打不开 / 提示「链接已失效」？**
A：部分作品唯一地址在第三方临时沙箱，沙箱回收后链接失效。这正是学习云规划「量潮存档 + 外链巡检」要解决的问题；在存档覆盖前，可联系教师/运营索取新地址或源文件。

**Q：公开档案会不会暴露我的账号和备注？**
A：不会。匿名公开读只返回公开学员卡字段与作品；`note`、`user_id`、`artifact_refs` 仅管理员可见，响应通过 `Vary: Authorization` 区分缓存。

**Q：作品状态（已完成/进行中）能控制是否公开展示吗？**
A：不能。`state` 是自由文案的管理状态，不是公开授权开关。是否公开展示由发布授权（规划中的 `LearnerProfile` / 作品授权）决定，与管理状态正交，详见 [Lite 与 Studio 职责划分](../dev-guide/lite-studio-split.md)。

## 相关文档

- [产品介绍](../intro/index.md)
- [开发指南](../dev-guide/index.md)
- [API 参考](../api-references/provider.md)
