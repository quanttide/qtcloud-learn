# lite ROADMAP

qtcloud-learn 公开只读作品集站（`src/lite/`，React + Vite，部署 `lite.learn.cloud.quanttide.com`）。当前预发布终点 `0.1.0-alpha.15`（无 `lite/v0.1.0` 正式 tag；**alpha 序列已终止，下一预发布为 `beta.1`**）：微信式底部三 Tab——**班级**、**作品**（默认首页，全部作品集清单）、**我的**（本机选择学员身份，学员账号未开通前不做登录）；学员档案与作品详情是压入页。作品内容调用 provider 公开端点并按请求从 Gitea 读取，不做静态作品快照。设计正本见 [作品托管与公开档案](../../docs/dev-guide/portfolio-hosting.md)，边界见 [Lite 与 Studio 职责划分](../../docs/dev-guide/lite-studio-split.md)。

## v0.1.0（建议）：两级公开档案 + 样板作品托管

把「一个学员的公开档案」从 query 参数升级为可分享、可刷新的嵌套 URL，并让第一件作品脱离第三方沙箱稳定可玩；**lite 始终只读，不新增任何提交/编辑按钮**。

### 做

| 项 | 对应位置 | 验收 |
| :-- | :-- | :-- |
| 极简 path 路由 | 新增 `src/lite/src/router.ts`、`main.tsx`/`App.tsx` 接 `popstate` | 解析 `/learners/:l/portfolios/:w`、`/learners/:l`、`/`；未知路径回默认档案而非白屏；浏览器后退可用 |
| 集中 slug 映射 | 新增 `src/lite/src/slugs.ts` | 5 位学员 slug↔API id 单测通过；不暴露 `learner-01-*` 内部 id 到地址栏 |
| 作品档案页 | 新增 `src/lite/src/PortfolioPage.tsx` + `App.css` | 渲染可玩区（iframe/图片/视频按类型）、标题/作者/班级/状态/存档版本/原始链接、反馈占位（未接提案置灰） |
| 学员页作品卡改嵌套链接 | `App.tsx` 的 `WorkCard`/列表 | 卡片 href 为 `/learners/<l>/portfolios/<w>`；保留 `?learner=` 与根路径兼容 |
| 样板作品快照 | `public/works/lijiehan/lianliankan-onet/` | 无 sharecode/无代理/断第三方 CDN 下 `npm run preview` 核心三关可玩；资源全部本地化 |
| 路由与渲染测试 | `src/lite/src/App.test.tsx`、新增 `router.test.ts` | `npm test` 全绿，含深链渲染、slug 映射、只读守卫（页面无 button 提交写操作） |
| 构建/lint/窄屏 | `npm run lint`、`npm run build` | 390px 作品可全屏、无横向溢出；产物资源路径用相对 base，适配子路径 |

### 不做

- 不做登录、报名、编辑、评论提交等任何写操作（反馈第一版仅外链/置灰占位）。
- 不引入重型路由框架或状态库（除非页面/嵌套显著增长并经评估）。
- 不在前端维护 17 件作品的完整数据副本；作品数据仍来自 provider，slug 映射只是过渡层。
- 不一次性批量固化全部作品、不做视频托管（视频走后续 OSS 方案）。
- 不绕过发布授权展示未授权学员/作品；真名与作品公开范围以课程方确认为准。

### 约束

- 只读守卫延续现有测试精神：lite 不出现管理动作；公开字段只用 `id/name/badge/bio` 与作品公开投影，不读 `note/user_id/artifact_refs`。
- 静态资源缓存：`/assets/` 带 hash 长缓存，`index.html` no-cache；`/works/` 快照按版本目录存放，更新用新 `version` 目录或刷新策略。
- 深链生产可用依赖 CDN/OSS SPA fallback（`manifests/terraform/lite.tf`，当前嵌套路径刷新 404）；terraform 变更与 `lite/*` 发版分开，且生产 apply 需用户发令。
- 版本节奏（2026-12-28 拍板，当晚改为 beta 起点）：alpha 序列已发到 **`lite/v0.1.0-alpha.15` 并终止**（两级路由、三 Tab、作品 srcdoc/blob 渲染与重试均已上线，详见 CHANGELOG）；未完成项不再续 alpha，编入 **`lite/v0.1.0-beta.1`（切公开 `/portfolios` 契约，依赖 provider beta.1）→ `beta.2`（封面/空态/统一缺失状态）→ `beta.3`（视频 Range/弱网）→ `rc.1` → `lite/v0.1.0`**，执行细单见 [TODO.md](TODO.md)。beta 批次完成即默认发 beta tag 并回读；**`rc.1`/正式 tag、生产 terraform/CDN 仍由用户发令**，发布轮才改 `package.json` version。托管反馈对接等增强在正式版后的 `lite/v0.1.1`；只有删除 `?learner=<id>` 旧入口/单页兼容层这类 breaking 才进 `lite/v0.2.0`（见文末）。

## v0.1.1（规划，兼容增量）：托管作品页接 provider 托管能力

- 前置：provider 发布 `content_kind`（html/image/video/link）与 `hosted_url` 入口语义（`0.1.1-alpha.6`），且 API 网关登记 `GET /learners/{l}/portfolios/{w}`；未就绪前仅沿用 `public/works/` 静态样板。
- 作品页从 `GET /learners/{l}/portfolios/{w}` 读 `hosted_url/content_kind/link_status/snapshot_at/version`，`content_kind` 决定 iframe/图片/视频渲染，死链自动切存档并显示状态角标；内容由 provider 公开内容端点按请求从 Gitea 读取，lite 不拷贝、不预复制。
- 第二批作品校验（每件独立验收组）；图片/漫画用画廊布局；视频由 provider 内容端点按请求返回（不落 OSS）。
- 反馈带接 `proposal_ref`（Gitea 外链/提案），定稿展示 `publish_ref`（GitHub），仍不在 lite 内实现流程。
- 运营健康视图不在 lite（归 studio），lite 只呈现面向观众的状态。

## 验证

```bash
cd src/lite
npm ci
npm run lint
npm test
npm run build
npm run preview     # 本地手工：深链刷新、样板游戏试玩、390px
```

线上验收（`lite/v0.1.0-rc.1` 与 terraform fallback 部署后）：

- `curl -o /dev/null -w '%{http_code}' https://lite.learn.cloud.quanttide.com/learners/lijiehan/` → 200；
- `…/portfolios/lianliankan-onet/` 浏览器直接刷新不 404，游戏可玩；
- 合集成页 → 学员页 → 作品页全链路可点，手机移动网络可打开。

## v0.2.0 破坏性变更边界（本线不做）

- 删除 `?learner=<id>` 入口、默认取第一位学员的合集逻辑与单页兼容层，两级嵌套路由成为唯一形态；旧书签依赖重定向或失效提示。
- 任何移除公开字段/改变托管 URL 结构且不保留重定向的改版。

> 新增路由、新作品页、快照与健康角标均为兼容增量，在 `v0.1.x` 发布。
