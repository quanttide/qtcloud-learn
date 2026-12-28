# lite TODO（执行任务单）

> 版本策略（2026-12-28）：两级路由+样板属于首个正式 `lite/v0.1.0`；托管对接等兼容增强走 `v0.1.1`；删除旧入口的破坏性收口留 `v0.2.0`。

> 前端可直接派发的任务。**当前只细化 `0.1.0-alpha.7` 一个可独立验收组（本地样板）**；后续 alpha 批与 rc 待样板确认后展开。版本号未拍板前不改 `package.json` 的 `version`、不打 `lite/*` tag、不跑生产 terraform/部署。

## 当前基线（2026-12-28 更新）

- `package.json` version `0.1.0-alpha.15`；最新 tag `lite/v0.1.0-alpha.15`（线上作品集三 Tab 形态）。
- 已上线：根 `/` 与 `/works/` 作品集清单（按班级分组）、`/classes/` 与 `/classes/<id>/`、`/me/` 本机学员身份；`/learners/<slug>/` 与 `/learners/<slug>/portfolios/<work>/` 为压入页。
- 作品内容：`PortfolioPage` 用 `fetchContentWithRetry`（502/503/504 退避重试）+ HTML `srcdoc`（注入 `<base>`、解析开场页跳转）/ 图片视频 blob；provider 已到 `v0.1.1-alpha.10`（内容 CORS、502 重试、inline）。
- 已知待补：① 列表仍调管理员向 `GET /artifacts` 再 join `/learners`，依赖全量字段与二次请求；② 无作品封面，Gallery 卡片只有文字；③ 班级页对“0 作品班级”直接空网格；④ 死链/缺依赖缺统一的“存档待补”状态组件。

---

## `0.1.0-alpha.16`（计划：对齐 provider `alpha.11` 公开作品集契约）

> 触发：qtclass lite 作为第二消费者接入，要求学习云提供干净的公开 `/portfolios` 与带学员名的档案；本批让本仓 lite 切换到该契约并简化取数。**依赖 provider `v0.1.1-alpha.11` 先发布；未就绪时保留 `/artifacts`+`/learners` 回退。**

- [ ] 1. `src/profile.ts` 新增 `listPublicPortfolios(signal)`：优先 `GET /portfolios`（provider alpha.11，支持 `class_id`/`learner_slug`），返回已含 `learner_slug/learner_name` 的公开投影；失败/404 回退现有 `fetchAllWorks()`（`/artifacts` + `/learners` join）。
- [ ] 2. `WorksPage`/`ClassesPage`/`MePage` 统一改用 `listPublicPortfolios`，删除前端对 `learner-01-*` 内部 id 的直接依赖；`MePage` 的本机身份选择仍保留（账号映射是 R3，不在本批）。
- [ ] 3. 类型收敛：`Work` 与 provider alpha.11 投影对齐（`learnerSlug?/learnerName?/className` 必有，内部字段不进前端模型）；补 `portfolios` 服务单测（新端点 200、404 回退、过滤参数）。
- [ ] 4. 全量 `npm test`（当前约 132+，只增不减）、`npm run lint`、`npm run build`；本地 mock `/portfolios` 验证三 Tab 列表与详情。
- **批次验收/发布**：本地闸门绿后按默认规则发 `lite/v0.1.0-alpha.16`（CHANGELOG + package 版本 + tag 一条一推），线上回读作品集与一件详情；若 provider alpha.11 未发，则本批只本地提交不发 tag，避免线上切到不存在的端点（保留回退虽安全，但按“完成即发布验证”需整条闭环）。

## `0.1.0-alpha.17`（候选：作品封面与 Gallery 体验）

- [ ] 1. 封面来源：优先 provider 后续提供的 `cover_url`（从仓内提取首帧/封面文件）；未提供前，HTML 作品用轻量占位（标题首字/班级色），图片作品用带尺寸约束的缩略加载（避免 Gallery 直接拉 1.5MB 原图，可用 `<img loading=lazy decoding=async>` + 固定宽高比容器）。
- [ ] 2. `PortfolioGallery`（当前在 qtclass 侧规划，本仓已有 `WorksPage` 分组）补：班级/学员筛选 chips、结果计数、空班级友好态（“该班作品整理中”而非空网格）。
- [ ] 3. 统一 `DeadOrMissingState` 组件：`link_status=dead`、`content_not_found`、`missing_dependency`（provider alpha.12）三类显示“存档待补/原链失效/作品文件不完整”，给原始出处与重试，不白屏。
- [ ] 验收：390px 无横向溢出、图片卡片不抖动（CLS）、封面/占位可访问（alt/对比度）；`npm test/build` 绿后发 `alpha.17`。

## `0.1.0-alpha.18`（候选：视频/大文件体验，依赖 provider alpha.13）

- [ ] 视频作品改用支持 Range 的内容 URL（`content_kind=video` 直接 `<video src={hostedUrl}>`，provider alpha.13 支持 206），移除整文件 blob 下载（当前 `MediaFrame` 对所有 image/video 都 `fetch→blob`，视频会整段下载且不可拖动）。
- [ ] 图片保留 blob（绕 FC attachment 与跨域）或在自定义域名/同源网关就绪后改直连；按真实流量决定。
- [ ] 弱网：封面/内容加载骨架与超时提示；真机移动网络验证首屏。
- [ ] 验收：视频可拖动/分段加载（Network 见 206），图片正常；发 `alpha.18`。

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
