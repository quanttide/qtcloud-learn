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

| 2026-12-28 凌晨→晚 | provider `v0.1.1-alpha.1..10`、lite `v0.1.0-alpha.7..15` | 作品托管全链路上线：slug 与两级档案、archive/health、Gitea 只读对齐与外链巡检、内容端点按请求读 Gitea raw、CORS 与 5xx 重试；lite 两级路由、微信式三 Tab、作品 srcdoc/blob 渲染与开场跳转解析（线上验收“可以了”） |

当前各端版本基线（磁盘/tag）：provider 正式 `v0.1.0` + 本线预发布终点 **`v0.1.1-alpha.10`**；lite **`0.1.0-alpha.15`**（无 `lite/v0.1.0` 正式 tag）；studio `1.0.0+1`（历史 tag `studio/v0.1.1`，Unreleased 有成果仓库页）；cli `0.0.1`（骨架重写，无 tag）。

> **2026-12-28 晚版本决定**：alpha 序列到此终止，未完成功能**从 beta 重新编排**（详见 [TODO.md](TODO.md) 与两端位 TODO）。下面“下一阶段”只列 beta 起的计划；上表 alpha 行是已上线事实，不重打 tag。

### 下一阶段主线：beta 收口到正式（`v0.1.x` 兼容增量，破坏性收口留 `v0.2`）

核心是把已上线的作品/三 Tab 能力补上**干净公开契约、仓内依赖巡检、流式视频与缺失态体验**，并经 beta/rc 走到 provider `v0.1.1`、lite `v0.1.0` 正式；作品仍是按请求从 Gitea 读取的网站数据，不做静态快照桶/CDN。

| 建议版本段 | 主题 | 主要端位 | 独立验收标志 |
| :-- | :-- | :-- | :-- |
| `provider/v0.1.1-beta.1` → `lite/v0.1.0-beta.1` | 公开 `GET /portfolios`、档案补学员身份、全公开读 CORS；lite 切公开契约（旧路径回退） | provider → lite | 线上 `/portfolios` 安全投影、档案含 `learner_name`、OPTIONS 204；lite 三 Tab 与详情回读正常 |
| `provider/v0.1.1-beta.2` → `lite/v0.1.0-beta.2` | 仓内相对依赖完整性巡检 `check-content`；封面/空态/统一“缺失待补”状态 | provider + lite | 缺模块夹具判 `missing_dependency`；空班级/死链/缺文件不白屏，390px 无溢出 |
| `provider/v0.1.1-beta.3` → `lite/v0.1.0-beta.3` | 内容流式/Range/HEAD/ETag；视频 206 拖动、图片按需 blob、弱网体验 | provider + lite | `curl -r` 见范围行为；真机视频可拖动、图片正常 |
| `provider/v0.1.1-rc.1` → `v0.1.1`；`lite/v0.1.0-rc.1` → `lite/v0.1.0` | 冻结回归、网关/SPA fallback 生产变更、观察期后发正式（需用户发令） | 全部 + infra | 干净浏览器/手机走通合集→班级/学员→作品→试玩；CI/部署/回读一致 |
| `lite/v0.1.1`（正式版之后） | 反馈/提案引用、封面与图片/漫画布局增强、批量作品校验 | lite | 作品页稳定可分享，反馈仅引用 Gitea/GitHub 坐标 |

> 版本号说明：provider 托管能力均为可选字段/新端点，属兼容增量，落在 **`v0.1.1`**（范围大可顺延 `v0.1.2`，不跳 minor），其预发布从 **beta.1** 起；lite 首个正式版 **`lite/v0.1.0`** 从 **beta.1** 起（不再续 alpha），托管反馈等增强放正式后的 **`lite/v0.1.1`**；studio 历史 `studio/v0.1.1` tag 已占用，兼容视图建议 **`v0.1.2`**；cli `0.0.1` 未发布，只读核心作为首个 **`v0.1.0`**，巡检命令放 **`v0.1.1`**。只有破坏性收口（见下「v0.2.0 破坏性变更边界」）才进各端 `v0.2.0`。beta 批次完成即默认发布验证；rc/正式 tag 与网关、terraform 生产变更仍由用户发令。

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
