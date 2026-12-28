# qtcloud-learn TODO（预发布晋级看板）

> 本文件是给负责人看的**晋级看板**：把 [ROADMAP.md](ROADMAP.md) 的正式版本规划拆成 `alpha.N → beta.1 → rc.1 → 正式版` 的可勾选门槛。可直接派发的执行级任务单在各端位 `src/<scope>/TODO.md`。
>
> 纪律：版本号未拍板前，**不改** `package.json` / `Cargo.toml` / `pubspec.yaml` / `version.go` 的版本字段，**不打 tag**；生产 `terraform apply` 与发版 tag 不在自动任务内，需用户明确发令。

## 当前位置（2026-12-28 晚更新）

- provider：**`v0.1.0` 已正式**；托管/作品集能力走兼容线 **`v0.1.1`，已发到 `v0.1.1-alpha.10`**：alpha.1 托管字段+两级档案+slug 迁移；alpha.2 slug 唯一/格式校验+source_url 双写；alpha.3 archive/health 台账；alpha.4 Gitea 只读接入+`proposal_ref` 对齐；alpha.5 外链 `check-links` 巡检；alpha.6 可渲染合同+公开内容端点；alpha.7 内容 `Content-Disposition:inline` 尝试；alpha.8 HTML 严格 `text/html` 绕 FC attachment；alpha.9 内容端点 CORS；alpha.10 Gitea raw 与 lite 内容 fetch 的瞬时 502 重试。
- lite：最新 **`lite/v0.1.0-alpha.15`**（package 同号）：微信式三 Tab（`/works` 作品集清单默认首页、`/classes`+`/classes/<id>`、`/me` 本机身份）、学员/作品压入页、`srcdoc`/blob 渲染、开场页跳转解析、502 重试、班级展示名修正。
- 下游消费者：qtclass（`~/repos/quanttide/defaults/quanttide-tech/apps/qtclass`）正按其 `provider v0.6.1` / `lite v0.7.3` 规划接入学习云作品集（其 TODO 已按 alpha 预发布规范分解，alpha.1 客户端/服务已本地完成）。
- 云端：`lite.learn.cloud.quanttide.com` 线上为 alpha.15 形态；provider 经 `api.quanttide.com/qtcloud-learn` 可达；Gitea 组织 `quanttide-class` 16 个作品仓（kza 缺模块已补推 `engine/feedback/decor.mjs`）。

## 2026-12-28 缺口补录：下一批预发布（来自 qtclass 接入与线上 502/缺依赖复盘）

> 详细勾选在 [src/provider/TODO.md](src/provider/TODO.md) 与 [src/lite/TODO.md](src/lite/TODO.md)；按“预发布完成即发布验证”的授权，每批本地闸门绿后发对应 `-alpha.N` 并线上回读；**正式 `v0.1.1`/`lite/v0.1.0` 与跨仓网关生产变更仍需用户发令**。

| 批次 | 缺口（为什么补） | 主要交付 |
|:--|:--|:--|
| provider `alpha.11` | 缺干净公开 `GET /portfolios`；档案不带 `learner_slug/name` 逼下游二次 join；CORS 只覆盖内容端点，第三方域/本地 fetch 其它公开路由会被拦 | 公开作品集列表（过滤/limit/匿名白名单）、档案补学员身份、全公开只读路由 CORS+OPTIONS、统一错误体 |
| provider `alpha.12` | kza 卡加载根因＝镜像漏推相对模块，`check-links` 只查第三方外链发现不了仓内缺依赖 | 依赖静态提取 + `POST /admin/artifacts/check-content`（缺入口/缺依赖/ok）+ 可选 migrate 离线巡检 |
| provider `alpha.13` | `Content` 整文件 `RawFile` 入内存，视频/大图不支持 Range、无 ETag/304 | `OpenRaw` 流式 + Range/206/HEAD + ETag 条件请求 + 分类型缓存 |
| lite `alpha.16` | 列表仍调管理员向 `/artifacts` 再 join `/learners`，依赖全量字段与二次请求 | 切 `listPublicPortfolios`（`/portfolios` 优先、旧路径回退），三 Tab 统一，类型收敛 |
| lite `alpha.17` | 无封面、空班级空网格、死链/缺依赖无统一状态 | 封面/占位、筛选 chips/计数/空态、`DeadOrMissingState`（对接 alpha.12） |
| lite `alpha.18` | 视频整段 blob 下载、不可拖动（等 provider alpha.13 的 Range） | 视频直连 Range（206 拖动）、图片按需 blob、弱网骨架/超时 |

---

## 主线 A：lite 公开档案 `0.1.0-alpha.6 → lite/v0.1.0`

> 目标：单学习者公开档案从 alpha 走到正式，**先不依赖未实现的 provider 托管端点**，用前端 slug 映射 + 静态固化打样跑通两级 URL。

### alpha.7 — 两级路由与样板作品（本地可验收）

- [ ] 在 `src/lite` 实现 `parseRoute(pathname)`：匹配 `/learners/:l/portfolios/:w`、`/learners/:l`、`/`，监听 `popstate`，站内链接走 `pushState`（不引重型 router）。— 位置：`src/lite/src/main.tsx` / 新增 `src/lite/src/router.ts`；验收：三种路径渲染正确，浏览器后退可用。
- [ ] 新增集中式 slug 映射 `src/lite/src/slugs.ts`：5 位学员 slug（`lijiehan/liuyueyun/kza/mengjinman/qinyuexin`）↔ API learner id；首批作品 slug（至少 `lianliankan-onet`）。— 验收：不把 `learner-01-lijiehan` 这类内部 id 暴露为 URL slug。
- [ ] 固化样板作品「连连看 ONET」到 `src/lite/public/works/lijiehan/lianliankan-onet/`（完整 HTML/JS/CSS 与本地依赖）。— 验收：断网/无 sharecode 下 `npm run preview` 仍可完整游玩核心三关。
- [ ] 新增作品档案页组件：可玩区 `iframe`、标题/作者/班级/状态/存档版本、原始链接、反馈占位（未接提案时置灰「即将接入」）。— 验收：作品页无任何「编辑/提交」按钮（lite 只读守卫不被破坏）。
- [ ] 学员页作品卡链接改为嵌套 portfolio URL；保留 `?learner=` 兼容。— 验收：`App.test.tsx` 与新增路由测试通过，`npm test` 绿。
- [ ] `npm run build && npm run lint` 通过；390px 窄屏作品可全屏玩、无横向溢出。

**升 alpha.8 / 进入 beta 的判据**：样板两级 URL 在本地与 preview 深链刷新均 200，作品真实浏览器点测可玩，测试覆盖路由解析与 slug 映射。

### alpha.8 — 接 provider 作品档案与可嵌入渲染（依赖 provider `0.1.1-alpha.6` + 网关登记）

- [ ] 数据层：作品页/学员页改调 `GET /learners/{learnerSlug}/portfolios/{workSlug}`（失败时回退 `GET /artifacts`），消费 `hosted_url/content_kind/version/link_status`；`slugs.ts` 保留 learner 映射作兼容。
- [ ] 新增 `WorkFrame` 渲染：`html` → iframe（sandbox 降权、无 top navigation）、`image` → 图片/漫画布局、`video` → `<video controls>`；`link` 或 `hosted_url` 空 → 外链卡片；`link_status=dead` → 「原链失效 · 存档待补」，不伪造可玩。
- [ ] 不手工拷贝、不预复制作品：作品内容由 provider 公开内容端点按请求从 Gitea 读取；lite 只消费 provider 的 `hosted_url`/`content_kind`/`entry_path`；旧 `public/works/*.jpg` 保留静态兼容。
- [ ] 真实浏览器验收：至少样板 `lianliankan-onet` 经 provider 档案数据渲染可玩；断第三方域后核心交互可用；移动端 390px 无溢出。
- [ ] 页面无编辑/提交按钮，只读守卫测试通过；匿名只读投影不泄露内部字段。

### alpha.9..N — 其余作品固化与健康角标（分批，每批一个可独立验收组）

- [ ] 第二批固化 3–5 件单文件作品（优先 `chuzhou-night-skewers`、`worker-game`、`coffee-random-events`），每件一个独立勾选组。
- [ ] 对无法完整镜像的作品保留外链并显示「托管于第三方，可能失效」角标。
- [ ] 已死的「串串摊复刻版」：尝试从学员源工程/浏览器缓存恢复；不可恢复则作品页显示「原托管已失效 · 存档待补」，不出现无解释 404。
- [ ] 图片/漫画作品（`/works/*.jpg`）纳入统一 slug 与 portfolio 页（用图片/漫画查看布局而非 iframe）。
- [ ] 每组验收：真实浏览器打开 + 核心交互/图片可见 + `npm test/build`。

### beta.1 — 契约对齐与公开投影复核

- [ ] lite 数据层切到 provider 正式公开投影（`id/name/badge/bio` + 作品公开字段），移除任何对 `note/user_id/artifact_refs` 的读取。— 验收：匿名响应 grep 不含内部字段（契约测试）。
- [ ] 作品 slug 若由 provider 提供，删除前端临时映射中的作品部分，仅保留 learner slug 兼容映射。
- [ ] 视觉与可访问性复核：键盘可达、对比度、移动端；真实学员/课程方过一遍内容与署名。

### rc.1 — 发布候选与深链基础设施

- [ ] terraform `lite.tf` 增加嵌套路径 SPA fallback（非 `/assets/`、`/works/` 的路径回 `/index.html`，静态资源长缓存）。— 位置：`manifests/terraform/lite.tf`；验收：`curl .../learners/x/portfolios/y/` 返回 200 SPA 外壳（当前是 404）。**terraform plan/apply 属生产变更，需用户发令。**
- [ ] 打 `lite/v0.1.0-rc.1` 部署到生产，按 `docs/dev-guide/portfolio-hosting.md` 第 9 节做线上验收（深链、刷新、手机、样板作品）。

### 正式版 `lite/v0.1.0`

- [ ] rc 观察期无 P0/P1，CHANGELOG 折出 `[0.1.0]`，打 `lite/v0.1.0`；根 README 文档地图与线上一致。
- [ ] 发布后回读线上 tag/产物与 `https://lite.learn.cloud.quanttide.com/learners/lijiehan/portfolios/lianliankan-onet/` 为 200。

---

## 主线 B：provider 托管能力 `0.1.0 → 0.1.1`（兼容增量；破坏性收口留 `0.2.0`）

> 详细任务见 [src/provider/TODO.md](src/provider/TODO.md)。这里只放晋级门槛。托管字段全部可选新增、旧 `/artifacts` 契约不变，因此走 `v0.1.1` 而非 minor；删除双写/收紧投影等 breaking 项统一积压到文末「v0.2 破坏性积压」。

### `0.1.1-alpha.1..2`（契约 + 迁移 + 只读端点）

- [x] 托管字段方案落定（已拍板：provider 本地扩展模型，不动 toolkit）：`slug/hosted_url/source_url/snapshot_at/version/link_status/last_checked_at/check_detail/proposal_ref/publish_ref`。
- [x] `cmd/migrate` 新增幂等子命令：为 17 件作品补 slug、初始 `link_status` 与 `source_url=url`（默认 dry-run，`-apply` 写回），兼容旧 JSON/OSS 快照零值。
- [x] `GET /learners/{l}/portfolios/{w}` 公开端点 + 测试；公开投影只下发安全字段；slug 唯一性/格式校验与 `source_url` 双写/回退。

### `0.1.1-alpha.3`（管理动作 + 台账）

- [x] `POST /admin/artifacts/{id}/archive`、`GET /admin/artifacts/health`（管理员鉴权沿用现有 Bearer + `role=admin`）。

### `0.1.1-alpha.4`（Gitea 只读接入与作品对齐）

- [x] `GET /admin/artifacts/gitea/health`、`POST /admin/artifacts/align-gitea`；只读机器账号 `qtcloud-learn-bot`；`cmd/migrate gitea-refs` 回填 16 条 `proposal_ref`。

### `0.1.1-alpha.5`（外链巡检）

- [x] `POST /admin/artifacts/check-links`；巡检器：超时/并发上限/跟随跳转/区分「外壳可达」与「浏览器验收」；探测结果回写；SSRF 防护。
- [x] Go 测试：死链回写、匿名投影裁剪、迁移幂等；`go test ./...` 与 `go vet` 绿。

### `0.1.1-alpha.6`（作品可渲染合同）

- [x] `content_kind`（`html/image/video/link`）与 `entry_path` 进模型与公开投影；`hosted_url` 指向 provider 内容端点、`version` 缓存破坏；旧快照空值兼容、非法值 400。
- [x] provider 新增公开内容端点 `GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}`：按请求从 Gitea 读 raw 文件并返回 Content-Type，不落 OSS/CDN。
- [x] 数据补齐（另发令）：`migrate portfolio-slugs -apply`；`content-refs -apply` 回填 16 条 `content_kind/entry_path/hosted_url`；`link_status` 初始 unknown。
- [x] 前置（跨仓）：网关登记作品档案与内容路由（内容用 provider 直连域名；portfolio 走网关 `qtcloud-learn-portfolio-get`）；`artifacts` 补 `learner_id` 查询参数透传。
- [x] 验收：lite 用 `GET /learners/{l}/portfolios/{w}` 可读到 `content_kind` + `hosted_url`，16 件作品均有明确渲染方式；14 件内容端点直连 200。

### `0.1.1-rc.1` → `0.1.1`

- [ ] 经网关 `https://api.quanttide.com/qtcloud-learn/...` 验收（新增管理端点若需网关路由，按范畴仓 `api-gateway/deploy.sh` 流程，**跨仓生产网关变更另开任务并由用户发令**）。
- [ ] CHANGELOG 折版本、打 `provider/v0.1.1-rc.1` → 验证 → `provider/v0.1.1`（版本号由用户拍板；若本兼容单范围过大可顺延 `v0.1.2`，不跳 minor）。

---

## 主线 C：studio / cli（独立节奏，不阻塞 lite 正式版）

- studio `v0.1.2`（兼容）：成果仓库只读页发版 + 托管健康台账视图（死链/未固化/授权，字段缺失可降级）；破坏性口径统一留 `v0.2.0`。任务见 [src/studio/TODO.md](src/studio/TODO.md)。
- cli `v0.1.0`：`learner` + `artifact` 只读核心与 release 流水线；`v0.1.1` 增加巡检运维命令。任务见 [src/cli/TODO.md](src/cli/TODO.md)。

---

## 阻塞缺陷口径（任一命中即阻塞对应正式版，修复后重新起算观察期）

1. 学员作品页出现无解释 404/白屏，或样板作品在干净浏览器（无缓存、无代理）无法完成核心交互。
2. lite 公开响应泄露 `note` / `user_id` / `artifact_refs`，或 lite 出现任何写操作/提交按钮（破坏只读守卫）。
3. 两级 URL 刷新或外部分享在生产返回 404（SPA fallback 未生效）。
4. provider 迁移命令在真实 OSS/JSON 快照上非幂等、损坏或不可回滚（迁移前必须有 state/快照备份）。
5. 未授权把含真实学员姓名的 seed/作品公开到新的公开仓或 GitHub 发布。
6. 巡检/存档端点缺少管理员鉴权，或能被匿名触发写操作/批量外联。

## 观察期

- lite `rc.1` 后至少 **3 天**真实使用，自举链路：从合集 → 学员页 → 作品页 → 试玩 →（反馈入口）完整走一遍，并在手机移动网络验证打开率。
- provider `rc.1` 后至少一个巡检周期（建议每日一次 check-links，连续 3 次结果稳定、误报可解释）。

## v0.2 破坏性积压（本期不做，启动前需用户发令）

以下动作明确**不进 `v0.1.x`**，在 `v0.1.x` 期间用兼容/双写/保留旧入口过渡；汇总自各端 ROADMAP 的「v0.2.0 破坏性边界」：

- provider：移除 `url`/`source_url` 双写兼容层并收口字段语义；slug 从可选映射收紧为必需公开主键、调整 `/artifacts/{id}` 寻址；收紧匿名投影移除仍下发字段；不可逆的存储 schema 升级。
- lite：删除 `?learner=<id>` 旧入口与单页合集兼容层，两级嵌套路由成为唯一形态（提供重定向/失效提示）。
- cli：首个正式 `v0.1.0` 发布后的命令/参数/退出码不兼容重命名或删除。
- studio：`pubspec 1.0.0+1` 与 `studio/v0.1.x` tag 的发布线/版本口径重置（若需要）。

判据：任一删除/强制切换/不兼容 schema 即归入 `v0.2.0`；新增可选字段、新端点/命令/页面、修复与文档一律留 `v0.1.x`。

## 待定（需用户拍板，写成可选项）

1. **lite 版本号**：已按策略定为 `lite/v0.1.0`（alpha.7→正式，承载两级路由+样板）→ `lite/v0.1.1`（托管对接等兼容增量）；仅删除 `?learner=` 兼容层这类 breaking 才进 `lite/v0.2.0`。确认无异议即可。
2. **作品 slug 契约落点（已拍板 2026-12-28）**：采用 provider 本地扩展模型（`internal/domain` 保留 toolkit 核心字段并锁定字段集），本版不改 `quanttide-learn-toolkit` 三语言契约；学员 slug 用 `Learner.slug` + 存量 `learner-<序号>-<slug>` 派生，作品 slug 用 provider 维护的 17 件显式对照表并进入公开投影。
3. **OSS 桶命名**：prod 是否从现桶 `qtcloud-learn-lite` / `qtcloud-gitea-data` 风格统一为带环境后缀（`qtcloud-learn-works-prod`），还是沿用现桶不重命名？
4. **学员授权**：17 件真实作品（含姓名）批量镜像与未来 GitHub 开源发布，由谁、以什么形式取得学员/课程方授权；未授权作品的公开范围。
5. **反馈入口一期形态**：只放 Gitea 外链（对应作品仓未建时置灰），还是本期就由教师在云端 Gitea 批量建 `learn-lab/<learner>-<work>` 仓？
6. **cli/studio 发版顺序**：是否在 lite/provider 主线验收后再排，避免并行铺开（用户曾要求一次只做透一个最小单元）。
