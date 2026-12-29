# studio TODO（执行任务单 · 班委主战场）

> **分工（2026-12-29）**：本文件只放 **Studio 技术实现与预发布任务**（组件/API 对接/测试/alpha-beta 批次）；Studio 对应的业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)；全局技术契约与列车见根 [TODO.md](../../TODO.md)。

> **2026-12-29 最终定位（用户拍板）**：班委主执行、**Studio 是班委主战场**；Lite 只做公开作品与学员个人只读。本单按全局列车 T1–T4 组织，端内可独立验收。
>
> 版本策略：班委主线建议从 `studio/v0.1.2-alpha` 起（`v0.1.1` tag 已占用）；版本号/tag/pubspec 改动与发版由用户拍板，本单只做规划。

## 当前基线

- `pubspec.yaml` `1.0.0+1`；tag `studio/v0.1.0`、`studio/v0.1.1`（2026-08），口径待统一。
- Unreleased：成果仓库只读页 + `AdminApi.fetchArtifacts`（`GET /artifacts`）；菜单 概览/学员/成果；旧 Schedule/Task/立项页移除。
- provider 已发布 `v0.1.1`；`ClassMembership`、Assignment/Submission、MeetingNote 与班级级鉴权端点待建（见 provider TODO T1–T3）。
- 首试班级：主 `production-internship-1`（running），副 `ai-programming-1`（Issue/PR 活跃）。

---

## 第 0 组：现状收口（不依赖新端点，可先做）

- [ ] `AdminApi` 路径与 `src/provider/cmd/server/router.go` 对齐：无 `/api`、`/api/v1`、`/proposals` 真实调用。
- [ ] 成果 model 补可空托管字段（`slug/hostedUrl/linkStatus/lastCheckedAt/proposalRef/publishRef/contentCheck`），JSON 容错；健康列与「只看死链/未固化」筛选在字段缺失时优雅降级。
- [ ] 成果详情只读面板（作者/班级/状态/原始 url/hostedUrl/proposalRef 外链）；不做编辑。
- [ ] 统一 401/403/404/空数据/加载/重试组件与窄屏表格滚动；`flutter analyze`、`flutter test` 绿。

## T1（建议 `studio/v0.1.2-alpha.1`）：登录、角色与班级工作台骨架

- [ ] 身份云登录/令牌注入；新增 `MembershipApi.me()` → `GET /me/memberships`；按 active membership 的角色生成导航与默认班级。
- [ ] 班委工作台骨架页：本班头（班级名/期次/我的角色/任期）、待办区、作业/周会/工具/交接入口；端点未就绪卡片显示「待接入」而非假数据。
- [ ] 无角色学员不出现管理导航；教师/管理员进入现有后台 + 班级管理。
- [ ] 成员角色管理页（管理员/教师）：列 `GET /classes/{id}/memberships`、任命（角色/任期/duty）、`PATCH /memberships/{id}` 回收/改期；403 态与冲突提示。
- [ ] 测试：角色→导航映射、班委仅本班、401/403、membership 解析容错。

## `studio/v0.1.2-beta.1`：作业核对台（✅ 代码完成，待发 tag 部署）

- [x] Assignment：列表/布置（标题），对接 provider `v0.1.2-beta.2`（`AssignmentApi`）。
- [x] 核对台：粘贴名单与提交记录（`roster_parse`），展示已交/未交/名单外/重复汇总与逐行结果。
- [ ] 人工改判并留痕、评审状态（待评/通过/需修改）与公示视图、登记 issue/PR 引用（编号/链接/状态）——移到下一 beta。
- [x] 班委写操作经班级级鉴权；前端不持有全局 admin token；成员改任期走 POST 别名。
- [x] 逻辑测试：roster 解析 5 例 + 既有 19 例全过、analyze 零问题、Web 构建通过；真实脱敏数据端到端联调待班委账号。

## T3（建议 `studio/v0.1.3`）：班务工具箱 + 周会纪要

- [ ] 配方配置器：收作业核对（复用 T2）、分派与批改进度板、通知/催交三版草稿、反馈归类（原话不改/待确认）、报名问卷差集；选项实时改写提示词并可复制（对输出做 diff 测试）。
- [ ] 端侧小工具优先 localStorage，敏感名单不上传；每个配方显示验收条件与能力边界。
- [ ] MeetingNote：周会模板（进度/问题/待办/责任人/期限）、列表/编辑、待办勾选、Markdown 导出、与作业待办轻关联。
- [ ] 文案来源标注，避免硬编码外部二手摘要；纪要可导出为交接材料。

## T4（建议 `studio/v0.1.4`）：监督、个案、交接 + 托管收口

- [ ] 监督审计视图（班助/教师/管理员）：跨班循环、核对异常、纪要、阻塞、issue/PR、班委任期时间线与操作审计。
- [ ] 规则外个案队列：班委提交例外（准入/晋升/清退/付费/权限），裁决与回写留痕；规则内不进队列。
- [ ] 换届交接：交接清单导出、确认、批量 end 旧 membership + 任命新一届、权限回收核对。
- [ ] 班助总结：跨周/跨班纪要聚合、需求→原型/引用挂接（不实现需求状态机）。
- [ ] 作品托管动作：`check-links`/`check-content`/`archive` 调用与计数/错误态；作品编辑与授权 `PATCH`、slug 409 提示；学员详情-作品区。

## 发版组（版本号与 tag 需用户拍板）

- [ ] 各批次：更新 CHANGELOG、`pubspec.yaml` version/build 与建议 tag 对齐（具体号由用户定）、构建 Web 产物、按现有 Studio 流水线发布；生产部署需发令。
- [ ] `1.0.0+1` 与 `studio/v0.1.x` 发布线彻底统一若需重置，另开 `studio/v0.2.0`。

## 明确不在自动任务内

- 打 tag、改 pubspec 版本、部署、调用生产写接口、跨仓改 provider/网关/terraform。
- 在 Lite 复制班委管理界面；把班委操作做成需要全局 admin 的功能。
- 课程内容研发与研发治理状态机；付费/权益规则本身的制定。
