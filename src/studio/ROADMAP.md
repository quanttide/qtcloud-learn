# studio ROADMAP

qtcloud-learn 管理端（`src/studio/`，Flutter；历史 tag `studio/v0.1.0`、`v0.1.1`，`pubspec.yaml` 标 `1.0.0+1`）。当前未发版的 Unreleased 已把后台对齐 provider 真实路由（`GET /learners`、`GET /artifacts`），新增**成果仓库只读页**（按班级/学员筛选），移除了无后端的立项页与旧 Schedule/Task 模型。下一版建议 `v0.1.2`（兼容增量；`v0.1.1` tag 已被历史占用）：把成果仓库从只读列表推进为**作品托管与健康运营工作台**；破坏性的发布线/版本口径重置留 `v0.2.0`（触发存档、看死链、维护 slug/授权），调用链为 `运营 → Studio AdminApi → /admin/artifacts/* 与 /artifacts`。

> 版本号说明：`pubspec` 的 `1.0.0+1` 与 git tag `0.1.x` 不一致，发版前需用户拍板统一口径（兼容版建议对齐 `studio/v0.1.2` 与合适 build 号，或确认沿用 `1.x`；发布线重置留 `v0.2.0`）；本文件只做规划，不改 `pubspec.yaml`。

## v0.1.2（建议）：成果托管运营视图（兼容增量）

### 做

| 项 | 对应位置 | 验收 |
| :-- | :-- | :-- |
| 成果仓库只读页发版收口 | `lib/admin/pages/`（成果页）、`lib/services/admin_api.dart` | 列表来自 `GET /artifacts`，班级/学员筛选与计数正确；无 `/api/v1`、`/proposals` 等不存在的调用 |
| 作品健康列与筛选 | 成果页 model/table | 展示 `link_status`（alive/dead/archived/unknown）与 `last_checked_at`；可筛「死链/未固化」；字段缺失（provider `v0.1.1` 未上线）时优雅降级为「健康能力未接入」，不白屏 |
| 作品详情/编辑面板 | `lib/admin/pages/`、`AdminApi` | 管理员可维护 `slug`、`hosted_url`、`proposal_ref`、`publish_ref` 与发布授权（待 `LearnerProfile`）；`PUT/PATCH /artifacts/{id}` 成功并回读；非管理员入口不可见 |
| 触发巡检/存档动作 | `AdminApi` 新增 `checkLinks()`、`archive(id)` | 对接 `POST /admin/artifacts/check-links`、`/archive`；调用中有 loading/结果计数（alive/dead）与错误提示；端点 404 时显示「需 provider v0.1.1」而非崩溃 |
| 学员详情-作品区 | 学员管理页 | 从学员行进入可见其全部作品与托管状态，计数与列表一致 |

### 不做

- 不在 Studio 实现 Gitea 提案/评审/发布流程，只维护 `proposal_ref/publish_ref` 引用并提供外链跳转。
- 不做学员侧登录学习工作台（选课/进度/日程）——那是另一条产品线，本期聚焦运营/教师后台。
- 不在客户端存数据快照或绕过 provider 直连 OSS 改作品（除经显式授权的上传能力，另行规划）。
- 不把 `state` 自由文案做成枚举状态机；健康状态 `link_status` 与管理状态分列展示。

### 约束

- 所有写操作要求管理员 token（沿用现有身份注入），UI 在 401/403 时给重新登录/无权限态。
- provider 能力分期上线：Studio 必须对「端点尚不存在」做能力探测/降级，不能要求前后端同版本强绑定。
- Flutter 质量门：`flutter analyze` 无新增 warning、`flutter test` 绿；Web 为主要交付目标（管理后台），桌面/移动端适配以现有工程为准。
- 版本与 tag（`studio/v*`）由用户拍板；历史 `studio/v0.1.1` tag 已占用，本兼容版建议 `studio/v0.1.2`；`pubspec 1.0.0+1` 与 git `0.1.x` 的口径统一若涉及发布线重置，按破坏性动作留到 `studio/v0.2.0` 单独确认。

## 验证

```bash
cd src/studio
flutter pub get
flutter analyze
flutter test
flutter run -d chrome   # 手工：成果页筛选、健康列降级、详情编辑（对本地/线上 provider）
```

线上验收（`studio/v0.1.2` 或用户确认后的 tag 发布后）：

- 管理后台成果页能加载真实 17 件作品；provider `v0.1.1` 上线后死链作品出现 `dead` 标记；
- 一次 `check-links` 操作返回计数并刷新列表；无管理员身份看不到写入口。

## v0.2.0 破坏性变更边界（本版不做）

- 统一 `pubspec.yaml` 的 `1.0.0+1` 与 git `studio/v0.1.x` 版本线时若需要重置/废弃旧 tag 或改变产物版本号语义，按破坏性发布处理。
- 移除当前对缺失 provider 托管字段的降级兼容（强制要求 provider ≥ 某版本）等不兼容前端约束。

> 新增健康列、详情面板、运营动作与字段降级均为兼容增量，在 `v0.1.2` 发布。
