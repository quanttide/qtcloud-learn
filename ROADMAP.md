# qtcloud-learn ROADMAP（应用级）

量潮学习云（`qtcloud-learn`）的产品版本主线。各端位执行级规划见 `src/<scope>/ROADMAP.md` 与 `src/<scope>/TODO.md`；预发布晋级看板见根 [TODO.md](TODO.md)。

> 版本纪律：本文的版本号是**规划建议**，不是发版指令。实际 `package.json` / `Cargo.toml` / `pubspec.yaml` / `version.go` 字段、tag 与生产 `terraform apply` 由人类确认后另起发布轮次；版本号归用户拍板。

## 1. 产品定位（一句话）

把「班级 — 报名 — 学习者 — 学生作品」收拢为学习管理域的可信数据，并给每位学员提供长期、公开、只读的作品档案；当前实验主线是**学员作品的量潮托管与两级公开 URL**（`/learners/<learner-slug>/portfolios/<work-slug>/`），让作品不再依赖会过期的第三方沙箱。

边界：课程内容归课程云（`quanttide-course` / qtclass）；提案、裁决、开源发布的研发治理流程归 `qtcloud-devops` 与 Gitea/GitHub 适配器。学习云只保存到这些系统的**引用坐标**，不实现其状态机。

## 2. 版本主线时间轴

### 已完成（事实，依据 tag 与 CHANGELOG）

| 时间 | 版本 | 实际交付 |
| :-- | :-- | :-- |
| 2026-08 | `provider/v0.1.0-alpha.1..5`、`studio/v0.1.0`、`studio/v0.1.1`、`cli 0.1.0`（旧） | 早期 LMS：班级/学员/课时/考核页面与 CLI（旧模型，后被替换） |
| 2026-12-04 → 12-18 | `lite/v0.1.0-alpha.1..5` | 学员作品合集：真实学员/作品上站、班级与学员筛选、数据源切到学习云 API |
| 2026-12-22 | `provider/v0.1.0-beta.1` → `rc.1` → **`provider/v0.1.0`** | 学习管理四实体契约冻结并正式发布：Class / Enrollment / Learner / LearnArtifact，根路径 REST、Bearer 鉴权、公开投影裁剪、JSON/OSS 持久化、`cmd/migrate` |
| 2026-12-22 | `lite/v0.1.0-alpha.6` | 合集页收敛为「单学习者公开档案 + 四区骨架」，产出接真实作品，其余三区空态 |
| 2026-12-28 | 文档（未发版） | `docs/` 补齐 intro/user-guide/api-references，新增作品托管与公开档案方案 `docs/dev-guide/portfolio-hosting.md` |

当前各端版本基线（磁盘）：provider `0.1.0`（已发正式 tag）、lite `0.1.0-alpha.6`（无 `lite/v0.1.0` tag）、studio `1.0.0+1`（历史 tag `studio/v0.1.1`，Unreleased 有成果仓库页）、cli `0.0.1`（骨架重写，无 tag）。

### 下一阶段主线：作品托管与公开档案（建议 `v0.2.0` 线）

核心是把 17 件已上线作品从「第三方临时链接合集」升级为「量潮拥有的稳定托管 + 两级 URL + 外链健康台账」，并让 lite 从 alpha.6 的单页档案走到正式 `lite/v0.1.0` 公开档案。拆成可独立验收的阶段：

| 建议版本段 | 主题 | 主要端位 | 独立验收标志 |
| :-- | :-- | :-- | :-- |
| `lite/v0.1.0-alpha.7` → `lite/v0.1.0` | 两级路由 + 一件作品本地样板 → 首个正式 lite | lite | `/learners/<slug>/portfolios/<slug>/` 深链刷新 200，样板作品浏览器实测可玩，`npm test/build` 绿 |
| `provider/v0.2.0-alpha.1..N` → `provider/v0.2.0` | 托管字段、两级 slug 公开端点、archive/check-links/health、巡检迁移 | provider | 17 件作品有 slug 与健康状态；死链被标 `dead`；新端点有契约测试与线上验收 |
| `lite/v0.2.0-alpha.1..N` → `lite/v0.2.0` | 作品页接托管端点、快照内嵌、健康角标、反馈/提案引用 | lite | 死链作品展示量潮存档而非 404；作品页稳定 URL 可分享 |
| 紧随其后 | CDN/OSS 深链 fallback（terraform）、作品批量固化、OSS 视频/大文件 | infra + lite + provider | 嵌套 URL 经 `lite.learn.cloud.quanttide.com` 刷新不 404；至少 1 件视频走 OSS |

> 版本号说明：provider 当前正式线是 `0.1.0`，托管能力是**新增字段与端点、不破坏既有契约**，按仓族惯例建议走 `0.2.0`（新能力进中间位），预发布从 `0.2.0-alpha.1` 起；lite 的正式版号 `lite/v0.1.0` 尚未发布，alpha.6 之后可续 `alpha.7..N → beta → rc → lite/v0.1.0`，托管作品页作为该正式版的主体；若托管端点先行且 lite 需要配合契约，也可把 lite 直接排到 `lite/v0.2.0`——此号在根 [TODO.md](TODO.md)「待定拍板」中列出。

### 1.0 远景（方向，不承诺时间）

- 学习轨迹（课时完成事实 + 课程结构跨云组装）、考核记录、能力画像三区从空态转为真实数据；
- Studio 成为运营/教师的成果托管与健康台账工作台（触发存档、看死链、管理授权）；
- 学员侧反馈 → Gitea 提案 → 定稿 GitHub 的引用闭环在 lite/studio 可见，但治理状态仍归 devops；
- 托管层具备定期巡检、快照版本与恢复演练。

## 3. 各端位独立节奏（不挤进同一条版本号）

| 端位 | 当前 | 下一版建议 | ROADMAP |
| :-- | :-- | :-- | :-- |
| provider | `0.1.0` 正式 | `0.2.0` 作品托管与健康台账 | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| lite | `0.1.0-alpha.6` | 先收口 `lite/v0.1.0` 公开档案，再进 `0.2.0` 托管作品页 | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| studio | `1.0.0+1` / 历史 `v0.1.1` | `0.2.0` 成果仓库与托管运营视图（建议号，待对齐 pubspec 与 tag） | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| cli | `0.0.1` 骨架 | `0.1.0` 对齐四实体的 learner/artifact 只读与运维命令 | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |

## 4. 跨版本纪律（本仓固化的规矩）

1. **版本号归用户**：ROADMAP/TODO 只做计划与建议号；不自行改版本字段、不打 tag、不触发生产部署。预发布 tag 会触发真实部署，半成品不上生产。
2. **规划不等于现状**：未合入 `router.go` 的端点、未发布的页面，在 API 参考与用户文档中保持「规划中」标注；每份 ROADMAP 的「当前版本」只认磁盘字段与 git tag。
3. **环境与数据隔离**：不同环境（prod/staging/dev）的 RDS、NAS、OSS、RAM 物理隔离；同环境多服务共享 RDS 实例时用独立 database + 最小权限账号；NAS 一环境一独占文件系统，挂载点用 `/mnt/qtcloud-learn` 这类单前缀，不堆重复目录层。
4. **存储分工**：关系/状态进 RDS，Git/大文件 POSIX 场景进 NAS，静态作品与备份/中继进 OSS+CDN；学员作品公开需授权，真实学员姓名等个人信息不随意进公开仓。
5. **领域边界**：学习云不实现提案/裁决/发布状态机，只存 `proposal_ref` / `publish_ref`；课程内容归课程云。
6. **每个阶段可独立验收**：一段只装一个能跑通、能判验的能力面；存储迁移、契约扩展、发版、`terraform apply` 分开提交与确认。

## 5. 规划正本与本文件的关系

历史上本仓曾把本地 ROADMAP 删除、规划正本迁往 qtcloud-devops 的 provider plan（`/repos/qtcloud-learn/scopes/<scope>/plans`）。本轮按用户明确要求在仓内重建 ROADMAP/TODO，作为**仓内可随代码评审的执行规划**；devops provider plan 仍是跨仓调度视角的正本，两者出现分歧时以用户最新拍板与已发布 tag 为准，并在下一轮对齐。
