# lite TODO（执行任务单）

> 版本策略（2026-12-28）：两级路由+样板属于首个正式 `lite/v0.1.0`；托管对接等兼容增强走 `v0.1.1`；删除旧入口的破坏性收口留 `v0.2.0`。

> 前端可直接派发的任务。**当前只细化 `0.1.0-alpha.7` 一个可独立验收组（本地样板）**；后续 alpha 批与 rc 待样板确认后展开。版本号未拍板前不改 `package.json` 的 `version`、不打 `lite/*` tag、不跑生产 terraform/部署。

## 当前基线

- `package.json` version `0.1.0-alpha.6`；最新 tag `lite/v0.1.0-alpha.5`（alpha.6 已提交 CHANGELOG 但未见对应 tag，发版节奏由用户定）。
- 单页 `src/App.tsx`（121 行）+ `src/profile.ts`（API 与类型）+ `App.test.tsx`；无 router 依赖；构建产物 `dist/`。
- 线上 `lite.learn.cloud.quanttide.com` 为 alpha.6 形态；嵌套深链当前 404（OSS/CDN 只 rewrite 根）。

---

## `0.1.0-alpha.7`：两级路由 + 连连看样板（本地，不发版）

- [ ] 新增 `src/router.ts`：`parseRoute(pathname)` 返回 `{name:'portfolio', learner, work} | {name:'learner', learner} | {name:'home'}`；单测覆盖尾斜杠、未知段、URL 解码、`?learner=` 兼容。— 验收：`router.test.ts` 全绿。
- [ ] 新增 `src/slugs.ts`：`LEARNER_SLUGS`（`lijiehan/liuyueyun/kza/mengjinman/qinyuexin` ↔ 真实 API id，以 `learners.seed.json`/线上 `/learners` 为准）、`WORK_SLUGS`（至少 `lijiehan/lianliankan-onet` → artifact id），提供 `learnerIdFromSlug`、`workSlugForArtifact`。— 验收：映射表测试，未知 slug 返回 `undefined` 而非抛错。
- [ ] 新增 `src/PortfolioPage.tsx`：props 为 learner/work 解析结果；按作品类型渲染（本期 iframe 指向 `/works/.../index.html`），展示标题、`note`、班级、状态、存档版本 `v1 · 2026-12-28`、原始 `url` 外链、反馈占位按钮（`aria-disabled` + 「即将接入」，**不发请求、不产生写操作**）。
- [ ] `App.tsx` 接路由：根据 `parseRoute(window.location.pathname)` 渲染 Home/学员/作品；`popstate` 监听后重渲染；作品卡与学员链接改用 `<a href="/learners/...">` 并拦截 `click` 做 `pushState`（中键/新标签保留默认）。— 验收：浏览器后退/前进可用，新标签打开是正确深链。
- [ ] 固化连连看：从 `https://a4940dc7482eea5e4.app.workbuddy.host/?sharecode=ASRJJRPXIN` 抓取入口与全部同域资源到 `public/works/lijiehan/lianliankan-onet/`，把 `sharecode` 校验/分析脚本移除或旁路、境外 CDN 依赖本地化；附 `SOURCE.txt`（原始 URL、抓取日期、作者、版本）。— 验收：断开第三方域名（或离线）后 `vite preview` 中游戏三关可玩、无 404 关键资源（浏览器 Network 核对）。
- [ ] 更新/新增 `App.test.tsx`：mock `fetch` 对 `/learners/<id>`、`/artifacts?learner_id=` 返回种子数据，断言深链渲染作品标题与 iframe src、学员页作品卡 href 含 `/portfolios/`、页面不存在写操作按钮。
- [ ] 本地闸门：`npm run lint`、`npm test`、`npm run build` 全过；`npm run preview` 手工验收深链刷新与 390px。

**迭代上限**：本組不接 provider 新端点（端点未实现）、不批量固化、不改 terraform、不发版；若镜像连连看遇到强后端/鉴权无法离线，降级选 `chuzhou-night-skewers` 单页作品并在 PR 说明偏差。

## `0.1.0-alpha.8`：接 provider 作品档案与可嵌入渲染（依赖 provider `0.1.1-alpha.6` + 网关）

- [ ] 数据层：作品页/学员页改调 `GET /learners/{learnerSlug}/portfolios/{workSlug}`（失败时回退 `GET /artifacts`），消费 `hosted_url` / `content_kind` / `version` / `link_status`；`slugs.ts` 保留 learner 映射作兼容。
- [ ] 新增 `WorkFrame` 渲染：`content_kind=html` → iframe（sandbox 降权、无 top navigation）、`image` → 图片/漫画布局、`video` → `<video controls>`；`link` 或 `hosted_url` 空 → 外链卡片；`link_status=dead` → 「原链失效 · 存档待补」。
- [ ] 不手工拷贝、不预复制作品：作品内容由 provider 公开内容端点按请求从 Gitea 读取；lite 只消费 provider 的 `hosted_url` / `content_kind` / `entry_path`；旧 `public/works/*.jpg` 保留静态兼容。
- [ ] 真实浏览器验收：至少样板 `lianliankan-onet` 经 provider 档案数据渲染可玩；断第三方域后核心交互可用；移动端 390px 无溢出；匿名只读投影无内部字段。
- [ ] 前置：API 网关登记 portfolio 路由；provider 生产快照补齐 slug / hosted_url / content_kind（见 provider `0.1.1-alpha.6`）。

## `0.1.0-alpha.9..N`（`lite/v0.1.0` 线，标题级，每批一个勾选组）

- [ ] 第二批作品固化（每件独立一组 + 浏览器验收）。
- [ ] 图片/漫画 portfolio 布局（`/works/*.jpg`，支持竖版多图）。
- [ ] 第三方外链健康角标（先用构建期静态探测结果，运行时健康接 provider `0.1.1`）。
- [ ] 死链作品状态页（不伪造快照）。

## `beta.1`（`lite/v0.1.0` 线，标题级）

- [ ] 切公开投影契约；清理 slug 临时映射；可访问性/移动端/署名与授权复核。

## `rc.1` + `lite/v0.1.0`（标题级，生产动作需发令）

- [ ] terraform `lite.tf` SPA fallback（另起 infra 变更与 apply）。
- [ ] `lite/v0.1.0-rc.1` tag → 线上深链验收 → `lite/v0.1.0`（版本号用户拍板，同步 `package.json`/CHANGELOG 同一发布轮）。

## `lite/v0.1.1`（标题级，v0.1.0 发布后）

- [ ] 作品页接 provider `GET /learners/{l}/portfolios/{w}` 的 `hosted_url/link_status/snapshot_at/version`，死链自动切存档并显示角标（保留 `?learner=` 与旧链接兼容）。
- [ ] 第二批作品校验与图片/漫画布局；视频由 provider 内容端点按请求返回（不落 OSS）。
- [ ] 反馈带接 `proposal_ref`、定稿展示 `publish_ref`（只做引用，不实现流程）。
- [ ] breaking 项（删除 `?learner=` 兼容层、路由唯一化）另开 `lite/v0.2.0`，不在 `v0.1.x` 执行。

## 明确不在自动任务内

- `npm publish`/打 tag/推生产、terraform apply、修改 OSS/CDN、批量下载学员作品到公开仓（授权未确认前）。
- 引入 react-router/状态库等架构变更（除非样板证明必要并经用户同意）。
