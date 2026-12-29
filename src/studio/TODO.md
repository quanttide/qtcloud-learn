# studio TODO（执行任务单 · 班委主战场）

> **分工（2026-12-29）**：本文件只放 **Studio 技术实现与预发布任务**（组件/API 对接/测试/alpha-beta 批次）；Studio 对应的业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)；全局技术契约与列车见根 [TODO.md](../../TODO.md)。

> **2026-12-29 最终定位（用户拍板）**：班委主执行、**Studio 是班委主战场**；Lite 只做公开作品与学员个人只读。本单按全局列车 T1/T2/T2b/T3/T4 组织，端内可独立验收。
>
> 版本策略：班委主线从 `studio/v0.1.2-alpha` 起（`v0.1.1` tag 已占用）；当前 `0.1.2-beta.2`，正式 `v0.1.2` 收敛为核对，评审公示拆 `v0.1.3`。版本号/tag/pubspec 改动与正式发版由用户拍板。

## 当前基线

- `pubspec.yaml` `0.1.2-beta.2+1`；最新 tag `studio/v0.1.2-beta.2`（正式最新 `studio/v0.1.1`），版本口径已统一。
- 已有：成果只读页 + 后台菜单；身份云登录、角色路由、班委工作台；成员任命/改任期；作业核对台（布置/双粘贴/四分类/帮助）；29 个 widget 测试。
- provider 已发 `v0.1.2-beta.3`（班级角色、作业核对、review 端点、POST 别名、集成测试）；评审公示界面、MeetingNote、监督交接待建。
- 首试班级：主 `production-internship-1`（running），副 `ai-programming-1`（Issue/PR 活跃）。

---

## 第 0 组：现状收口（不依赖新端点，可先做）

- [ ] `AdminApi` 路径与 `src/provider/cmd/server/router.go` 对齐：无 `/api`、`/api/v1`、`/proposals` 真实调用。
- [ ] 成果 model 补可空托管字段（`slug/hostedUrl/linkStatus/lastCheckedAt/proposalRef/publishRef/contentCheck`），JSON 容错；健康列与「只看死链/未固化」筛选在字段缺失时优雅降级。
- [ ] 成果详情只读面板（作者/班级/状态/原始 url/hostedUrl/proposalRef 外链）；不做编辑。
- [ ] 统一 401/403/404/空数据/加载/重试组件与窄屏表格滚动；`flutter analyze`、`flutter test` 绿。

## T1（`studio/v0.1.2-alpha.1` ✅ 已发布）：登录、角色与班级工作台骨架

- [x] 身份云登录/令牌注入；`MembershipApi.me()` → `GET /me/memberships`；按 active membership 的角色生成导航与默认班级。
- [x] 班委工作台骨架页：本班卡片、角色/任期、作业核对与成员管理入口；未就绪能力不展示假数据。
- [x] 无角色学员不出现管理导航；教师/管理员进入现有后台。
- [x] 成员角色管理页（管理员/教师）：列名单、任命（角色/任期）、POST 别名回收/改期；403 态与冲突提示。
- [x] 测试：角色→导航映射、班委仅本班、401/403、membership 解析容错。

## `studio/v0.1.2-beta.1/.2`：作业核对台（✅ 已发布）

- [x] Assignment：列表/布置（标题），对接 provider `v0.1.2-beta.3`（`AssignmentApi`）。
- [x] 核对台：粘贴名单与提交记录（`roster_parse`），展示已交/未交/名单外/重复汇总与逐行结果。
- [x] 应用内帮助弹窗 + 班委用户指南 `doc/guide/committee-assignment.md`；成员改任期走 POST 别名。
- [x] 班委写操作经班级级鉴权，前端不持有全局 admin token。
- [x] 端到端 widget 测试 5 例，全量 29 测试、analyze 零问题、Web 构建通过。

## T2b（建议 `studio/v0.1.3`）：评审、改判与公示

- [ ] 提交列表 + 评审三态操作（待评/通过/需修改）+ 评语，对接 `POST /submissions/{id}/review`（POST 别名）。
- [ ] 人工改判：把名单外/未交项标记已交或合并到学员，留操作者与时间。
- [ ] 公示/核对结果只读页与可分享链接；默认脱敏，姓名公开授权未开时用化名/仅计数。
- [ ] 登记 issue/PR 编号/链接并外链；对应 widget/E2E 测试；用户指南补评审/公示章节。

## T3（建议 `studio/v0.1.4`）：班务工具箱 + 周会纪要

- [ ] 配方配置器：收作业核对（复用 T2）、分派与批改进度板、通知/催交三版草稿、反馈归类（原话不改/待确认）、报名问卷差集；选项实时改写提示词并可复制（对输出做 diff 测试）。
- [ ] 端侧小工具优先 localStorage，敏感名单不上传；每个配方显示验收条件与能力边界。
- [ ] MeetingNote：周会模板（进度/问题/待办/责任人/期限）、列表/编辑、待办勾选、Markdown 导出、与作业待办轻关联。
- [ ] 文案来源标注，避免硬编码外部二手摘要；纪要可导出为交接材料。

## T4（建议 `studio/v0.1.5`）：监督、个案、交接 + 托管收口

- [ ] 监督审计视图（班助/教师/管理员）：跨班循环、核对异常、纪要、阻塞、issue/PR、班委任期时间线与操作审计。
- [ ] 规则外个案队列：班委提交例外（准入/晋升/清退/付费/权限），裁决与回写留痕；规则内不进队列。
- [ ] 换届交接：交接清单导出、确认、批量 end 旧 membership + 任命新一届、权限回收核对。
- [ ] 班助总结：跨周/跨班纪要聚合、需求→原型/引用挂接（不实现需求状态机）。
- [ ] 作品托管动作：`check-links`/`check-content`/`archive` 调用与计数/错误态；作品编辑与授权 `PATCH`、slug 409 提示；学员详情-作品区。

## 发版组（版本号与 tag 需用户拍板）

- [ ] 各批次：更新 CHANGELOG、`pubspec.yaml` version/build 与建议 tag 对齐（具体号由用户定）、构建 Web 产物、按现有 Studio 流水线发布；正式部署需发令。
- [x] ~~`1.0.0+1` 与 `studio/v0.1.x` 口径统一~~：已在 beta.1 修正为 `0.1.2-beta.N+1`；若未来需破坏性重置版本号，另开 `studio/v0.2.0`。

## 明确不在自动任务内

- 打 tag、改 pubspec 版本、部署、调用生产写接口、跨仓改 provider/网关/terraform。
- 在 Lite 复制班委管理界面；把班委操作做成需要全局 admin 的功能。
- 课程内容研发与研发治理状态机；付费/权益规则本身的制定。
