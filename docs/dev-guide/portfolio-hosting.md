# 作品托管与公开档案（Portfolio Hosting）

状态：**方案设计 + provider `0.1.1-alpha.1`～`alpha.9`、lite `0.1.0-alpha.10` 已实现并上线（2026-12-28）**。provider 侧已实现托管字段、两级 slug 作品档案端点、slug 迁移、slug 唯一性/格式校验与 `source_url` 双写、archive/check-links/health 管理端点、Gitea 只读接入与作品 `proposal_ref` 对齐，以及按请求从 Gitea 读取的公开内容端点（model 落点为 provider 本地扩展，不改 toolkit）；lite 两级路由、学员页与作品档案页已上线，作品内容按请求从 provider 取（HTML 用 fetch+iframe `srcdoc`，图片/视频用 blob URL）。文中「现状」一节描述线上已存在的事实，「目标设计」不得在实现前当作既有接口使用。

## 1. 背景与问题

`lite.learn.cloud.quanttide.com` 已上线「学员作品合集」，数据源是学习云 provider 的 `GET /learners` 与 `GET /artifacts`（导入快照为 `src/lite/src/learners.seed.json`，5 位学员、17 件作品）。对这 17 件作品的只读普查（2026-12-28）得到：

- 13 个 HTTP 外链中 **12 存活、1 已失效**：李婕菡「滁州夜市 · 串串摊（复刻版）」的 `*.app.workbuddy.host` 链接返回 404「链接已失效」。
- 外链分布：腾讯 workbuddy 沙箱（带 `sharecode`）、Cloudflare Pages、`*.quanttide.com` 自有域名、微信公众号；另有 4 件为 lite 同域图片（`/works/*.jpg`）。
- 抽查 workbuddy 作品多为**单文件内联应用**（HTML/JS/CSS 内联、无运行时 fetch），具备整页快照固化条件；但 `sharecode` 校验、第三方分析脚本与境外 CDN 依赖需要在固化时处理。

现场教学报告（域仓 `data/report/vibe-coding/hello-world.md`）的结论与该普查一致：反馈冷启动的第一瓶颈是「作品打不开、打开有门槛」，其次才是反馈质量。托管的首要目标是**长期、国内无门槛地打开每一件作品**，而不是迁移或重写源码。

## 2. 现状（已实现，勿重复设计）

### 2.1 lite 前端

- React + Vite 单页应用，入口 `src/lite/src/main.tsx` → `App`，无 react-router。
- `App` 通过 `learnerId` prop 或 `?learner=<id>` 决定学员；`profile.ts` 的 `fetchProfile` 并发请求 `GET /learners/{id}` 与 `GET /artifacts?learner_id={id}`。
- 作品卡 `WorkCard` 直接用 `work.url` 作为「打开作品」外链（`target=_blank`）。
- 线上所有未知路径回退到同一个 594 字节 SPA 外壳，但 `/learners/<x>/portfolios/<y>` 实测返回 **404**：OSS/CDN 当前只对根路径做 rewrite，嵌套深链没有 SPA fallback。

### 2.2 provider

- Go 服务，`LearnArtifact` 字段为 `id / learner_id / class_id / class_name / title / note / state / url / action / artifact_refs`；无 slug、托管坐标、健康状态字段。
- 路由（`src/provider/cmd/server/router.go`）只有 `/artifacts` 与 `/artifacts/{id}`，按内部 id 寻址；没有按「学员 slug + 作品 slug」的公开档案端点，也没有 archive/check-links/health 管理端点。
- 持久化：`OSS_BUCKET` 非空走 OSS 整表快照，否则 `DATA_DIR` 本地 JSON，再否则内存；按单实例设计。
- 存量迁移统一走 `src/provider/cmd/migrate`（已有 `artifact-refs`、`user-ids` 子命令的幂等/体检模式）。

### 2.3 部署

- lite 由 `.github/workflows/deploy-lite.yml` 在 `lite/*` tag 时 `npm ci + build`，`ossutil cp dist/` 到桶 `qtcloud-learn-lite` 并刷新 CDN 域名 `lite.learn.cloud.quanttide.com`；IaC 在 `manifests/terraform/lite.tf`（含 `lite_root_rewrite`、私有回源、HTTPS 强制等）。

### 2.4 Gitea 只读接入与作品对齐（已随 provider/v0.1.1-alpha.4 发布，2026-12-28）

- 只读机器账号 `qtcloud-learn-bot` 属于 `quanttide-class` 组织只读团队 `readers`（permission=read，含全部仓库）；PAT 只授予 `read:repository`、`read:organization`、`read:user`，不授予写权限；token 与密码只存部署环境/本机 600 文件，不进仓库。
- provider 识别三个环境变量：`GITEA_API_BASE`（课堂社区 Gitea 地址）、`GITEA_TOKEN`、`GITEA_ORG`（缺省 `quanttide-class`）；前两者同时非空才启用。适配层 `qtcloud-gitea` 网关落地前，provider 只做 `GET /api/v1/user` 与 `GET /api/v1/orgs/{org}/repos` 两个只读调用，属于显式临时缺口。
- 管理员端点：`GET /admin/artifacts/gitea/health` 核对只读接入身份与组织仓库数；`POST /admin/artifacts/align-gitea` 按作品 id → 仓库名对照表（`src/provider/internal/gitea/legacy.go`，16 个学生仓；官方版 `learner-04-mengjinman-02` 不映射）把空 `proposal_ref` 写为 `quanttide-class/<repo>`，已有非空值保留、幂等。
- 存量回填走 `cmd/migrate gitea-refs`（读取 Gitea 组织仓库、默认演练，`-apply` 写回）。16 个仓与作品的对照表固化在代码中；学员身份 ↔ Gitea 账号映射按要求暂缓（学员暂无注册账号）。

### 2.5 可渲染作品合同（已发布 provider/v0.1.1-alpha.6，2026-12-28）

- **作品是网站数据，不当静态资源预复制**：provider 负责按请求从 Gitea 读取源码并返回内容，不建作品静态 OSS/CDN，也不把文件落函数盘或对象存储。
- provider 按 `proposal_ref`（`quanttide-class/<repo>`）用只读机器人账号读仓库 tree 与 raw 文件；每请求现取（可短缓存），`README.md`、`SOURCE.txt` 等元文件不通过内容端点暴露。
- 新增公开内容端点 `GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}`：解析作品 → 定位 Gitea 仓 → 读 `path` 对应 raw 文件并返回正确 Content-Type；默认入口 `index.html`（html）；限制在仓内并防路径穿越；Gitea token 只留服务端。**FC 默认域名所有响应强制 `Content-Disposition: attachment`**，故内容响应返回 `Access-Control-Allow-Origin: *` 且 HTML 严格 `text/html`，lite 用 fetch 取内容后以 `srcdoc`/blob 渲染；彻底解除需给 FC 配自定义域名（另行处理）。
- 作品档案投影增加 `hosted_url`（指向 provider 内容端点，如 `.../portfolios/{workSlug}/content/index.html`）、`content_kind`（`html`/`image`/`video`/`link`，空值按 `link` 兜底）与可选 `entry_path`；`content_kind` 决定 lite 的渲染方式（iframe/图片/视频/外链）。
- 启用前：备份后 `migrate portfolio-slugs -apply`（当前生产快照尚无 slug/link_status）；登记 API 网关作品档案与内容路由（多级路径若不支持，`hosted_url` 走 provider 直连域名）；`link_status` 由 alpha.5 巡检回写。无托管内容（如 #01/#08）或 `dead` 时 lite 走外链/占位，不伪造可玩。

## 3. 目标信息架构：两级稳定 URL

```text
/learners/<learner-slug>/                            学员主页
/learners/<learner-slug>/portfolios/<work-slug>/     单件作品档案
```

### 3.1 slug 规则与映射

- learner-slug 用稳定、公开、不含内部前缀的短 id：现有 5 人对应 `lijiehan / liuyueyun / kza / mengjinman / qinyuexin`。注意 provider 学员 id 可能是 `learner-01-lijiehan` 或 `lea-3`，**URL slug 与内部 id 必须显式映射，不能把内部 id 直接当网址**。
- work-slug 由作品确定的英文短名构成，要求 `kebab-case`（小写字母/数字/连字符，格式非法 400 `invalid_slug`）、在同一学员下唯一（冲突 409 `artifact_slug_conflict`），例如 `chuzhou-chuanchuan-v1`、`coffee-random-events`、`worker-game`、`lianliankan-onet`、`show-not-tell`。
- slug 一经公开发布不复用、不改写语义；改名保留旧 slug → 新 slug 的重定向（前端路由表或 CDN 规则）。
- slug 属于公开投影字段（2026-12-28 拍板：走 provider 本地扩展模型，不改 toolkit 三语言契约）：`Learner.slug` 可选，存量 `learner-<序号>-<slug>` 派生兼容；作品 slug 由 provider 维护 17 件显式对照表，并在公开投影返回 `slug`。

### 3.2 学员主页

- 公开学员卡（`name / badge / bio`）+ 作品列表；列表项链接到嵌套 portfolio 页而非直接跳第三方。
- 作品卡展示标题、说明、班级、状态文案，以及托管状态角标（稳定托管 / 第三方 / 原链失效·存档版）。

### 3.3 作品档案页

自上而下：

1. 标题、作者（链回学员页）、班级、状态、存档版本与日期、原始出处。
2. **可玩/可看主体**：优先 provider 内容端点（`/learners/<slug>/portfolios/<slug>/content/...`，请求时从 Gitea 读取，不是静态快照），用响应式 `iframe`（游戏）或图片/视频元素；无内容时回退外链并明确提示「托管于第三方，可能失效」。
3. 作品说明 `note`。
4. 反馈与迭代带：公开页先放置反馈占位（「即将接入」）；`proposal_ref`（Gitea）与 `publish_ref`（GitHub）在 `0.1.1` 仅管理员可见，公开链接是否下发留后续版本另行设计。
5. 不把反馈/提案状态机做进学习云：学习云只存引用坐标。

## 4. 作品内容交付（按请求从 Gitea 读取，不静态化）

| 类型 | 交付方式 | 位置 | 说明 |
| :-- | :-- | :-- | :-- |
| HTML 小游戏、图片、视频 | provider 公开内容端点按请求从 Gitea raw 读文件并返回正确 Content-Type | `/learners/<slug>/portfolios/<slug>/content/<path...>` | 不复制到 `lite/public/works`，也不落 OSS/CDN；Gitea token 只留服务端 |
| 无内容/已失效/仅外链 | 保留外链 + 健康巡检 + 状态提示 | `url` / `source_url` | 不伪造可玩快照 |

验收与安全要求：

- 以**可玩**为验收标准：真实浏览器打开、核心交互点一遍，不能只凭 `curl 200` 判定成功。
- 内容端点只按 `proposal_ref` 定位仓、限制在仓内并防路径穿越；`README.md`、`SOURCE.txt` 等元文件不通过内容端点暴露；可短 TTL 缓存，不落持久存储。
- 保留 `source_url`、抓取时间 `snapshot_at`、版本 `version` 与作者署名；作品索引与公开展示需授权记录（第 8 节）。
- 已失效的「串串摊复刻版」等无内容作品，作品页展示「原托管已失效，存档待补」，不伪造可玩快照。

## 5. Provider 目标增量（规划，未实现）

在 `LearnArtifact` 的管理/全量模型上增加**托管字段**（匿名公开投影保留既有公开作品字段并增加安全子集：`slug`、`hosted_url`、`snapshot_at`、`version`、`link_status`、`last_checked_at`；`source_url`、`check_detail`、`proposal_ref`、`publish_ref` 仅管理员/内部可见）：

| 字段 | 类型 | 含义 |
| :-- | :-- | :-- |
| `slug` | string | 作品公开短名，同一 learner 下唯一 |
| `hosted_url` | string | 可嵌入入口 URL（`html` 为入口页；`image`/`video` 为文件 URL；`version` 做缓存破坏） |
| `content_kind` | enum 字符串 | 已实现（alpha.6）：`html` / `image` / `video` / `link`，空值按 `link` 兜底 |
| `source_url` | string | 原始第三方地址（即现有 `url` 的出处语义，迁移期保留 `url`） |
| `snapshot_at` | RFC3339 | 最近一次快照固化时间 |
| `version` | string | 存档版本标签，如 `v1` |
| `link_status` | enum 字符串 | `alive` / `dead` / `archived` / `unknown`（机器枚举，区别于自由文案 `state`） |
| `last_checked_at` | RFC3339 | 最近一次健康探测时间 |
| `check_detail` | string | 探测结果摘要/HTTP 码，管理面可见 |
| `proposal_ref` | string | Gitea 提案坐标（`org/repo` 或 PR URL），可空 |
| `publish_ref` | string | 定稿公开坐标（GitHub Release/仓库 URL），可空 |

建议端点（最终以实现与 API 评审为准，写入 `api-references/provider.md` 时必须与代码一致）：

```text
GET  /learners/{learnerSlug}/portfolios/{workSlug}   公开：两级 slug 作品档案投影
POST /admin/artifacts/{id}/archive                    管理员：登记/触发一次快照固化
POST /admin/artifacts/check-links                     管理员：批量巡检 source_url 并回写状态
GET  /admin/artifacts/health                          管理员：托管台账（死链/未固化/未接提案）
```

设计约束：

- `link_status` 是**系统探测的技术状态**，与 `state`（教学管理自由文案）、发布授权（规划中的 `LearnerProfile`）三者正交，不能互相推导。
- 巡检器：对 `source_url` 发 HTTP 请求（跟随跳转、超时与并发上限、尊重目标站点），记录状态码与时间；对需要 JS 渲染的作品，HTTP 200 只代表外壳存活，不代表可玩，`check_detail` 应区分「外壳可达」与「已浏览器验收」。
- 持久化沿用整表快照，新增字段要兼容旧 JSON/OSS 数据（缺省零值，迁移走 `cmd/migrate` 幂等补字段，不破坏既有 `url` 必填契约）。

## 6. 前端路由与部署改造

### 6.1 路由（不强制引入 react-router）

lite 体量小，可在 `main.tsx`/`App` 用一个 `parseRoute(location.pathname)` 解析：

- `/learners/:l/portfolios/:w` → 作品页；
- `/learners/:l` → 学员页；
- `/` 或其它 → 现有合集/默认档案（保持兼容）。

监听 `popstate`；站内跳转用 `<a href>` + 拦截 `click` 调 `history.pushState`，保证可分享、可后退。若后续页面与嵌套显著增多，再引入 react-router，不提前增加依赖。

### 6.2 数据获取

- 学员页：先用 learner-slug 解析出内部 `learner_id`（需要 `GET /learners` 列表中的 slug 映射，或新增按 slug 的公开查询），再并发取学员卡与 artifacts。
- 作品页：优先调用 `GET /learners/{l}/portfolios/{w}`（目标端点）；端点未上线前，前端用「learner slug → 内部 id → artifacts 列表 → work slug」的静态映射过渡，映射集中在一个 `slugs.ts`，不散落组件。

### 6.3 CDN/OSS 深链 fallback（发版前置）

在 `manifests/terraform/lite.tf` 增加非静态资源路径回 `/index.html` 的重写（保留 `/assets/`、`/works/`、图片等真实文件直达与长缓存）。验收：`curl https://lite.learn.cloud.quanttide.com/learners/lijiehan/portfolios/lianliankan-onet/` 返回 200 的 SPA 外壳且浏览器刷新不 404。该改动属 terraform 变更，需单独 plan/apply，不与 lite 静态发版混为一笔。

## 7. 实施顺序（先样板，后产品化）

1. **本地一件打样（不改线上）**：选 `lianliankan-onet`，在 `src/lite/public/works/lijiehan/lianliankan-onet/` 固化快照；实现 `parseRoute` + slug 映射 + 学员页/作品页最小渲染；`npm run build && npm test`，浏览器实测深链刷新与游戏可玩。
2. **slug 契约与迁移（已拍板）**：使用 provider 本地扩展模型（不动 toolkit）；`Learner.slug` + 存量派生，`portfolio-slugs` 子命令按 17 件显式 slug 对照表补作品 slug 与初始 `link_status=unknown`，默认 dry-run。
3. **provider 托管增量**：托管字段、两级 slug 公开端点、archive/check-links/health 管理端点与巡检；补 Go 测试与 `api-references/provider.md`。
4. **批量接入**：按作品逐个浏览器验收，作品内容一律由 provider 内容端点按请求从 Gitea 读取（不复制到 `public/works/`/OSS）；死链作品标注状态与恢复情况。
5. **部署**：先 terraform 加 SPA fallback，再打 `lite/*` 发布前端；provider 打 `provider/*` 走 CI 发版（参考 qtcloud-gitea 的 tag → CI → apply 模式与本仓 `deploy-provider.yml`）。
6. **运营闭环**：外链巡检定期运行（provider 定时任务或外部计划调用 check-links），死链/未固化进入教师运营视图。

## 8. 授权与合规

- 固化与公开学员作品前保留作者署名、班级与原始链接；快照属于存档与教学展示，不改变著作权归属。
- 公开发布到 GitHub（开闭战略中的「开源结果」）需要学员/课程方授权；未授权作品只在 lite 公开档案与闭源提案箱内使用，`publish_ref` 留空。
- `learners.seed.json` 含真实学员姓名，属于教学数据；仓库公开性与该文件的去留需与课程方确认，必要时改用化名 slug + 服务端投影，不在公开仓提交个人信息。

## 9. 验收标准

- 至少一件样板作品在本地与（发版后）线上拥有两级 URL，刷新、分享、手机端均可打开且核心交互可用。
- 已失效第三方作品在系统中被标为 `dead`，公开页不出现无解释的 404。
- 17 件作品在托管台账中各有一行：slug、源 URL、状态、托管位置、授权状态。
- 所有新增 provider 端点有契约测试，`go test ./...`、lite `npm test && npm run build` 通过。
- 文档中每个「已提供」端点都能在路由与代码中指认；规划项保留「未实现」标注直到代码上线。

## 相关文档

- [Lite 与 Studio 职责划分](lite-studio-split.md) — 公开投影、发布授权与迁移阶段
- [学习管理档案设计](learning-profile.md) — 四区信息架构
- [学习云承接班级与学习管理规划](class-management.md) — 领域模型与 provider 边界
- [API 参考 · 学生作品](../api-references/provider.md#学生作品)
- [产品介绍](../intro/index.md) · [用户指南](../user-guide/index.md)
