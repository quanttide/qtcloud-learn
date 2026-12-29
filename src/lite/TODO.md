# lite TODO（beta 历史看板 + 学员只读状态增量）

> **分工（2026-12-29）**：本文件承载 Lite **技术实现与预发布任务**；Lite 的业务定位（轻量公开只读、不加管理功能）与正式版见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)。

> **2026-12-29 最终定位（用户拍板）**：班委主执行、**主战场在 Studio**；Lite 保持轻量只读，**不建班委工作台、不放管理功能**。`lite/v0.1.1`（可选）仅做学员本人报名/提交/评审状态的只读展示，依赖 provider 自助读端点。下方 beta.1→`lite/v0.1.0` 是已交付历史记录。
>
> Lite 始终是公开只读侧：不新增登录写操作与任何班委核对/分派/纪要/审批界面；只读守卫测试继续保留。

> **2026-12-28 版本决定（用户拍板）**：`lite/v0.1.0` 的 alpha 序列在 `lite/v0.1.0-alpha.15` 终止，未完成功能全部编入 beta；beta.1→beta.3→`lite/v0.1.0` 均已发布（见下）。已发 tag 是历史基线，不重打、不覆盖。
>
> **发布授权**：预发布批次本地闸门绿后默认发出并线上回读；`rc.1`/正式、生产 terraform/OSS/CDN 变更仍需用户发令。

## 当前基线（磁盘 + tag 事实）

- `package.json` version `0.1.0-alpha.15`；最新 tag `lite/v0.1.0-alpha.15`（线上三 Tab 形态）。
- 已上线：根 `/` 与 `/works/` 作品集清单（按班级分组）、`/classes/` 与 `/classes/<id>/`、`/me/` 本机身份；`/learners/<slug>/`、`/learners/<slug>/portfolios/<work>/` 为压入页。
- 作品内容：`PortfolioPage` 用 `fetchContentWithRetry`（429/502/503/504 与网络错退避重试）+ HTML `srcdoc`（注入 `<base>`、解析开场页跳转）/ 图片视频 blob；provider 终点 `v0.1.1-alpha.10`。
- 已知待补（转入 beta）：① 列表仍调管理员向 `GET /artifacts` 再 join `/learners`；② 无封面、卡片只有文字；③ 0 作品班级显示空网格；④ 死链/缺依赖无统一状态；⑤ 视频整段 blob 不可拖动。

---

## `lite/v0.1.0-beta.1`：切公开作品集契约（✅ 已发布并线上回读）

> 发布：tag `lite/v0.1.0-beta.1`（commit `39c3816`），Deploy Lite run `52298520932` success。
> 线上 bundle `assets/index-CA3_Q0MJ.js` 已生效。网关 `/portfolios` 仍 404（路由未登记），故线上走 404 回退：实测 `/works/` 渲染 17 张作品卡（无错误态），连连看详情元数据 200、内容请求成功、iframe 内游戏主菜单与棋盘 DOM 渲染正常（无白屏/下载条）。
> 已知非回归项：手机视口 iframe 高度导致开始面板底部裁切、存在嵌套滚动；属既有移动端适配问题，留待后续体验批。

> 目标：列表从“管理员向 `/artifacts` + 前端 join `/learners`”切到 provider beta.1 的公开 `GET /portfolios` 与带学员身份的档案，简化取数、去掉对内部 id 的依赖。
> **顺序约束**：先确认 provider `v0.1.1-beta.1` 已发布且线上 `/portfolios` 200，再发 lite beta.1；代码保留旧路径回退，避免端点未就绪时白屏。

- [x] 1. `src/profile.ts`（或新增 `src/services/portfolios.ts`）增加 `listPublicPortfolios(signal?)`：优先 `GET /portfolios`（支持 `class_id`/`learner_slug`），消费已含 `learner_slug/learner_name/class_name` 的公开投影；非 2xx 或 404 回退现有 `fetchAllWorks()`（`/artifacts` + `/learners` join）。
- [x] 2. `WorksPage`/`ClassesPage`/`MePage` 统一经 `fetchAllWorks()` 取数（其内部已优先 `listPublicPortfolios` 并回退），地址栏与导航只用 slug，移除组件对 `learner-01-*` 内部 id 的直接依赖；`MePage` 本机身份选择保留（真实账号映射属后续，不做）。
- [x] 3. 类型收敛：前端 `Work` 与 provider beta.1 投影对齐（`learnerSlug?/learnerName?/className` 等），内部字段（`note/user_id/artifact_refs/proposal_ref/check_detail`）不进前端模型。
- [x] 4. 单测：`/portfolios` 200 映射、404/500 回退旧路径、过滤参数拼接、匿名投影无内部字段；新增 `portfolios.test.ts`（或并入既有 profile 测试），保持测试总数只增不减。

**beta.1 出口判据**：

```bash
cd src/lite
npm run lint
npm test          # 当前 21 files / 132 tests，新增后全绿
npm run build     # tsc -b + vite build
```

本地 mock `/portfolios` 验证三 Tab 列表、班级详情、作品详情与回退分支。绿后发 `lite/v0.1.0-beta.1`（`package.json` 版本 + CHANGELOG + tag 一条一推），线上回读 `/works/` 与一件详情。

## `lite/v0.1.0-beta.2`（✅ 已发布）：封面 / 空态 / 统一缺失状态

> 依赖 provider `v0.1.1-beta.2` 的仓内依赖巡检结果（缺失态字段）；封面可先用前端占位，不强依赖 provider `cover_url`。

- [x] 1. 封面（`WorkCard.tsx` `WorkCover`）：图片类 `content_kind=image` 且有 `hostedUrl` 用 `<img loading="lazy" decoding="async">` + `aspect-ratio:16/10` 容器；其余 HTML/视频/链接用标题首字（或 `可玩`/`▶`）+ 按 `classId` 哈希稳定色占位（`role="img"`，名称「<标题> 封面占位」）；无 provider `cover_url` 时该路径即默认。
- [x] 2. 筛选与计数（`CatalogPages.tsx` `WorksPage`）：班级/学员两行 chips（`aria-pressed`、button、横滑），结算行在筛选生效时显示「当前显示 N 件」；无结果给「没有符合筛选的作品」+「清除筛选」；空班级压入页显示「该班作品整理中。」。
- [x] 3. 新增 `DeadOrMissingState.tsx` + `missingState.ts`：三类 `dead` / `content_not_found` / `missing_dependency`，文案 + 原始出处 + 重试；`PortfolioPage` 内容 404、无托管地址的 HTML、dead 链统一走该组件（帧内失败也带「重试」）；`missing_dependency` 现为本地判定（provider `content_check` 仅管理员字段，公开对接留兼容增量）。
- [x] 4. 可访问性：封面/占位 `role=img`/`alt`、chips `aria-pressed` 与 `:focus-visible` 焦点环、≤430px 网格单列、chips 行横滑；390px 无横向溢出（样式在 `App.css` 末尾）。
- [x] 5. 测试：`beta2.test.tsx` 6 例（封面两类分支、筛选/计数/清除、空班、三类缺失态 + 重试回调、详情 dead/缺依赖）；全量 **4 files / 18 tests** 通过、`lint`、`build` 绿。

**beta.2 出口/发布**：本地门禁绿（4 files / 18 tests、lint、build）→ 发 `lite/v0.1.0-beta.2` 并线上回读。providers beta.2 的 `content_check` 仅管理员字段，缺失依赖态用本地判定，公开字段对接留兼容增量。

> 发布：commit `fda82df`，tag `lite/v0.1.0-beta.2`，Deploy Lite run `52333033322` success；线上 bundle `assets/index-j6tk0NuH.js` 200 且含「封面占位 / 该班作品整理中 / 没有符合筛选的作品」；`/works/` 200。
> 线上 390×844 真浏览器回读：17 张卡 17 个封面、无横向溢出；班级筛选 `AI编程班` → 11 卡且副标题显示「当前显示 11 件」、chip 激活态正确。

## `lite/v0.1.0-beta.3`（✅ 已发布）：视频 Range 与弱网体验

> 依赖 provider `v0.1.1-beta.3` 的流式/Range（206）。

- [x] 1. 视频直连：`PortfolioPage.tsx` 拆出 `VideoFrame`，`src=hostedUrl` 原生 `<video controls playsInline preload="metadata">`，配合 provider beta.3 的 Range/206 可分段/拖动；删除视频整段 fetch→blob 路径。
- [x] 2. 图片保留 `ImageFrame` 的 fetch→blob（绕 FC attachment 与跨域）；HTML 仍 srcdoc；不强切图片直连。
- [x] 3. 弱网：视频缓冲提示「视频缓冲中，网络较慢时请稍候…」（`aria-live`，waiting 显示、canPlay/playing 消失），`onError` 落到 `DeadOrMissingState`；封面/内容已有加载文案与重试；真机弱网留 RC 观察。
- [x] 4. 测试：新增 `beta3.test.tsx`（视频直连且内容 URL 不经过 fetch 包装、缓冲提示 canPlay 后消失）；图片 blob 路径由既有组件测试覆盖；全量 **5 files / 19 tests**、lint/build 绿。

**beta.3 出口/发布**：provider beta.3 已发布并支持 Range/206 → 发 `lite/v0.1.0-beta.3`，线上回读视频起播/拖动与图片显示。

> 发布：commit `cf8a2b9`，tag `lite/v0.1.0-beta.3`，Deploy Lite run `52334402873` success；线上 bundle `assets/index-CtUujlB0.js` 200 且含「视频缓冲中，网络较慢时请稍候」，`/works/` 200。真实视频作品当前未入库，视频拖动以组件测试 + provider 线上 206 回读为准。

---

## `lite/v0.1.0`（✅ 已发布正式版，2026-12-28 用户发令跳过 RC）

- [x] 跳过 `rc.1`：beta.1..3 覆盖公开契约接入、封面/筛选/缺失态、视频 Range；`lint / 5 files·19 tests / build` 绿，线上手机视口回读通过。
- 版本源 `package.json` + `package-lock.json` = `0.1.0`，CHANGELOG 出 `[0.1.0]`；打并推 `lite/v0.1.0`，盯 Deploy Lite 并线上回读。
- 发布证据在发布后回填。
- 发布：commit `cf0f8d3`，tag `lite/v0.1.0`，Deploy Lite run `52339878459` success；线上 index/bundle `assets/index-CtUujlB0.js` 200、`/works/` 200（正式 tag 相对 beta.3 仅版本/文档变化，bundle 哈希一致）。

## `lite/v0.1.0-rc.1` → `lite/v0.1.0`（历史标题，已由正式发布取代）

- [ ] RC 冻结：只修阻塞缺陷；全量 `lint/test/build` + 真浏览器（390×844）端到端 + 线上回读；发布 `lite/v0.1.0-rc.1` 需用户发令。
- [ ] 生产 terraform `lite.tf` 的 SPA fallback（非 `/assets/`、`/works/` 路径回 `index.html`）与自定义域名/CDN 配置属生产变更，需用户发令并 `terraform apply`；当前尾斜杠路径可访问、无尾斜杠深链可能 404。
- [ ] 观察期：RC 后至少 3 天真实使用，手机移动网络走通“合集 → 班级/学员 → 作品详情 → 试玩”最简闭环。
- [ ] 用户拍板正式：`package.json` 切 `0.1.0`、CHANGELOG 折叠、打 `lite/v0.1.0`（一条一推）、线上回读；更新 parent/根仓 submodule 指针（推送需授权）。

## lite/v0.1.1（正式版后，标题级）

- [ ] 反馈入口接 `proposal_ref`（Gitea 外链/提案）、定稿展示 `publish_ref`（GitHub），lite 只做引用，不实现治理流程。
- [ ] 批量作品校验与图片/漫画布局增强；provider `cover_url` 落地后替换前端占位。

## v0.2.0 破坏性积压（本线不做）

- 删除 `?learner=<id>` 旧入口、默认取第一位学员的合集逻辑与单页兼容层，两级嵌套路由成为唯一形态（提供重定向/失效提示）。
- 任何移除公开字段或改变托管 URL 结构且不保留重定向的改版。

## 明确不在自动任务内

- 打 `rc`/正式 tag、推生产、terraform apply、修改 OSS/CDN、批量下载学员作品到公开仓（授权未确认前）。
- 引入 react-router/状态库等架构变更（除非页面/嵌套显著增长并经用户同意）。
