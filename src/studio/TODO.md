# studio TODO（执行任务单）

> 版本策略（2026-12-28）：兼容的成果托管视图走 `studio/v0.1.2`（`v0.1.1` tag 已占用）；发布线/版本口径重置等破坏性动作留 `v0.2.0`。

> Flutter 管理端可派发任务。当前只细化「成果仓库收口 + 健康视图降级」第一组；版本号/tag 未拍板前不改 `pubspec.yaml`、不打 `studio/v*` tag、不发 Web 部署。

## 当前基线

- `pubspec.yaml` version `1.0.0+1`；git 有历史 tag `studio/v0.1.0`、`studio/v0.1.1`（2026-08），与 pubspec 口径不一致（待定拍板）。
- Unreleased：成果仓库只读页 + `AdminApi.fetchArtifacts`（`GET /artifacts`，按班级/学员筛选）；后台菜单为 概览/学员/成果；旧 Schedule/Task/立项页已移除。
- 31 个 dart 文件，含 `lib/admin/pages/`、`lib/services/`、`lib/models/`。

---

## 第一组（建议 `studio/v0.1.2-alpha.1` 范围）：成果页对齐 + 健康字段降级

- [ ] 核对 `AdminApi` 全部路径与 `src/provider/cmd/server/router.go` 一致（无 `/api`、`/api/v1`、`/proposals`）；不一致项列入修改。— 验收：`grep -rn "/api/v1\|/proposals" lib/` 无真实调用（注释除外）。
- [ ] 成果 model 增加可选托管字段（`slug/hostedUrl/linkStatus/lastCheckedAt/proposalRef/publishRef`，全部可空），JSON 容错未知字段。— 验收：用当前线上 provider（无这些字段）响应解析不抛异常，`flutter test` 通过。
- [ ] 成果表增加「健康」列：有 `linkStatus` 显示中文标签与颜色（dead 红、alive 绿、unknown 灰）；字段缺失显示「—」而非「未接入」报错。— 验收：widget 测试覆盖有/无字段两种响应。
- [ ] 筛选增加「只看死链/未固化」（仅在字段存在时生效；provider 未上线前控件显示但结果为空态说明）。
- [ ] 成果详情只读面板：展示作者、班级、状态文案、原始 `url`（可打开）、`hostedUrl`、`proposalRef`（外链跳转）；本期不做编辑。
- [ ] `flutter analyze` 与 `flutter test` 全绿；Web 手工走查：登录态/401、空数据、长标题、窄屏表格横向滚动。

**迭代上限**：本組不接 check-links 写动作、不做编辑表单、不依赖 provider `0.1.1` 部署；所有新字段消费必须可空降级。

## 第二组（provider `0.1.1-beta` 就绪后，标题级）

- [ ] 管理员动作：触发 `check-links`（进度/计数结果）、`archive(id)`（登记快照坐标）。
- [ ] 作品编辑：slug/hosted_url/proposal_ref/publish_ref 的表单与 `PATCH /artifacts/{id}` 回读、冲突（slug 409）提示。
- [ ] 学员详情-作品区与计数对齐。

## 发版组 `studio/v0.1.2`（标题级，需用户拍板版本）

- [ ] 兼容发版：`pubspec.yaml` 版本与 `studio/v0.1.2` tag 对齐（具体 build 号由用户拍板，不擅自改）；`1.0.0+1` 与 `0.1.x` 发布线的彻底统一若需重置，另开 `studio/v0.2.0`。
- [ ] 补 `src/studio/CHANGELOG.md` 版本节、构建 Web 产物、按现有 studio 部署流水线发布（生产动作需发令）。

## 明确不在自动任务内

- 打 tag、改 pubspec 版本、部署 Web/桌面产物、调用生产写接口、跨仓改 provider 或网关。
- 学员侧学习工作台与付费/权益功能（不在本期成果托管主线）。
