# qtcloud-learn ROADMAP（应用级）

量潮学习云（`qtcloud-learn`）的产品版本主线。各端位执行级规划见 `src/<scope>/ROADMAP.md` 与 `src/<scope>/TODO.md`；预发布晋级看板见根 [TODO.md](TODO.md)。

\1

> **版本策略（2026-12-28 拍板）**：**破坏性更新统一保留在 `v0.2.0`**；当前 `v0.1.x` 线只吸收向后兼容增量——新增可选字段、新增端点/命令/页面、保留旧入口的路由演进、缺陷修复与文档。原排入 `v0.2.0` 的作品托管等兼容增量前移为各端 `v0.1.x`：provider 建议 `v0.1.1`（可含 alpha/beta/rc），lite 在首个正式 `lite/v0.1.0` 之后走 `lite/v0.1.1`，studio 建议 `v0.1.2`（`v0.1.1` tag 已被历史占用），cli 首个正式为 `v0.1.0`、运维增量走 `v0.1.1`。`v0.2.0` 只承载「v0.2.0 破坏性变更边界」节列出的收口项，启动前需用户再次确认。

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

### 下一阶段主线：作品托管与公开档案（`v0.1.x` 兼容增量，破坏性收口留 `v0.2`）

核心是把 17 件已上线作品从「第三方临时链接合集」升级为「量潮拥有的稳定托管 + 两级 URL + 外链健康台账」，并让 lite 从 alpha.6 的单页档案走到正式 `lite/v0.1.0` 公开档案。拆成可独立验收的阶段：

| 建议版本段 | 主题 | 主要端位 | 独立验收标志 |
| :-- | :-- | :-- | :-- |
| `lite/v0.1.0-alpha.7` → `lite/v0.1.0` | 两级路由 + 一件作品本地样板 → 首个正式 lite | lite | `/learners/<slug>/portfolios/<slug>/` 深链刷新 200，样板作品浏览器实测可玩，`npm test/build` 绿 |
| `provider/v0.1.1-alpha.1..N` → `provider/v0.1.1` | 托管字段（全部可选新增）、两级 slug 公开端点、archive/check-links/health、巡检迁移；不删改既有契约 | provider | 17 件作品有 slug 与健康状态；死链被标 `dead`；新端点有契约测试与线上验收，旧 `/artifacts` 行为不变 |
| `provider/v0.1.1-alpha.6` + `lite/v0.1.0-alpha.8` | 作品可渲染合同（`content_kind` + `hosted_url`）与 provider 按请求从 Gitea 读取内容 | provider + lite + infra | provider 新增内容端点（`/learners/{l}/portfolios/{w}/content/{path...}`）按请求读 Gitea raw 返回；lite 用 `hosted_url` 嵌入 html/image/video，空/死链有回退 |
| `lite/v0.1.1`（`lite/v0.1.0` 发布之后） | 作品页接托管端点、快照内嵌、健康角标、反馈/提案引用；保留 `?learner=` 旧入口兼容 | lite | 死链作品展示量潮存档而非 404；作品页稳定 URL 可分享，旧链接不失效 |
| 紧随其后 | 作品内容端点缓存与视频流式优化（作品内容仍按请求从 Gitea 读，不静态化） | provider + lite | 嵌套 URL 经 `lite.learn.cloud.quanttide.com` 刷新不 404；视频经 provider 内容端点可播放 |

> 版本号说明（按 2026-12-28 策略重排）：provider `0.1.0` 已发布，托管能力全部是可选字段与新增端点，属兼容增量，落在 **`v0.1.1`**（范围大时兼容增量可顺延 `v0.1.2`，不跳 minor）；lite 首个正式版 `lite/v0.1.0`（`alpha.7..N → beta → rc`）承载两级路由与样板，对接托管字段、批量固化等兼容增强放 **`lite/v0.1.1`**；studio 历史 `studio/v0.1.1` tag 已占用，兼容的成果托管视图建议 **`v0.1.2`**；cli `0.0.1` 未发布，只读核心作为首个 **`v0.1.0`**，依赖 provider 管理端点的巡检命令放 **`v0.1.1`**。只有真正的破坏性收口（见下「v0.2.0 破坏性变更边界」）才进各端 `v0.2.0`。

### 1.0 远景（方向，不承诺时间）

- 学习轨迹（课时完成事实 + 课程结构跨云组装）、考核记录、能力画像三区从空态转为真实数据；
- Studio 成为运营/教师的成果托管与健康台账工作台（触发存档、看死链、管理授权）；
- 学员侧反馈 → Gitea 提案 → 定稿 GitHub 的引用闭环在 lite/studio 可见，但治理状态仍归 devops；
- 托管层具备定期巡检、快照版本与恢复演练。

## 3. 各端位独立节奏（不挤进同一条版本号）

| 端位 | 当前 | 下一版建议 | ROADMAP |
| :-- | :-- | :-- | :-- |
| provider | `0.1.0` 正式 | `0.1.1` 作品托管与健康台账（兼容）；破坏性收口留 `0.2.0` | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| lite | `0.1.0-alpha.6` | `lite/v0.1.0` 两级路由+样板；`lite/v0.1.1` 托管对接；破坏性留 `lite/v0.2.0` | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| studio | `1.0.0+1` / 历史 `v0.1.1` | `v0.1.2` 成果仓库与托管运营视图（兼容，号待与 pubspec 对齐）；破坏性留 `v0.2.0` | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| cli | `0.0.1` 骨架 | `0.1.0` learner/artifact 只读核心；`0.1.1` 巡检运维命令；破坏性留 `0.2.0` | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |

## 4. 跨版本纪律（本仓固化的规矩）

1. **版本号归用户**：ROADMAP/TODO 只做计划与建议号；不自行改版本字段、不打 tag、不触发生产部署。预发布 tag 会触发真实部署，半成品不上生产。
2. **规划不等于现状**：未合入 `router.go` 的端点、未发布的页面，在 API 参考与用户文档中保持「规划中」标注；每份 ROADMAP 的「当前版本」只认磁盘字段与 git tag。
3. **环境与数据隔离**：不同环境（prod/staging/dev）的 RDS、NAS、OSS、RAM 物理隔离；同环境多服务共享 RDS 实例时用独立 database + 最小权限账号；NAS 一环境一独占文件系统，挂载点用 `/mnt/qtcloud-learn` 这类单前缀，不堆重复目录层。
4. **存储分工**：关系/状态进 RDS，Git/POSIX 场景进 NAS，静态站点资产与备份/中继进 OSS+CDN；作品是网站数据，按请求从 Gitea 读取，不复制进 OSS+CDN；学员作品公开需授权，真实学员姓名等个人信息不随意进公开仓。
5. **领域边界**：学习云不实现提案/裁决/发布状态机，只存 `proposal_ref` / `publish_ref`；课程内容归课程云。
6. **每个阶段可独立验收**：一段只装一个能跑通、能判验的能力面；存储迁移、契约扩展、发版、`terraform apply` 分开提交与确认。

## v0.2.0 破坏性变更边界（候选积压，启动前需用户确认）

下列是当前规划中**识别出的、真正可能破坏既有调用/数据的收口动作**，统一不在 `v0.1.x` 实施；`v0.1.x` 以兼容/双写/保留旧入口过渡，把删除或强制切换留到 `v0.2.0`：

1. **provider 契约收口**：移除过渡期双写字段（旧 `url` 与新 `source_url` 并存结束后删除 `url` 或改变其语义）；把 slug 从可选映射收紧为作品必需公开主键并改变 `/artifacts/{id}` 寻址；收紧匿名投影、移除当前仍下发的字段。
2. **存储 schema 不兼容升级**：整表快照/持久化格式变更且不提供自动迁移，或迁移不可逆。
3. **lite 路由收口**：删除 `?learner=<id>` 旧入口与单页合集兼容层，两级嵌套路由成为唯一形态（旧书签/外部分享需重定向或失效）。
4. **cli 命令面不兼容重构**：命令/参数/退出码的删除或重命名（`0.1.0` 首个正式版发布后，该类重构才计入 breaking）。
5. **studio 版本口径**：`pubspec.yaml` 的 `1.0.0+1` 与 git `studio/v0.1.x` tag 的统一若涉及发布线重置，按破坏性发布单独确认（版本号归用户）。

> 新增可选字段、新增端点/命令/页面、新增只读视图、缺陷修复、文档与纯内部重构均**不属于**破坏性变更，走 `v0.1.x`。

## 5. 规划正本与本文件的关系

历史上本仓曾把本地 ROADMAP 删除、规划正本迁往 qtcloud-devops 的 provider plan（`/repos/qtcloud-learn/scopes/<scope>/plans`）。本轮按用户明确要求在仓内重建 ROADMAP/TODO，作为**仓内可随代码评审的执行规划**；devops provider plan 仍是跨仓调度视角的正本，两者出现分歧时以用户最新拍板与已发布 tag 为准，并在下一轮对齐。
