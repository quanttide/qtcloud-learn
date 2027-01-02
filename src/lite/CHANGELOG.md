# CHANGELOG

## [0.2.0-beta.3] - 2027-01-02（预发布）

### Fixed

- 预发布构建指到 staging 接口：`deploy-lite.yml` 构建时按环境注入 `VITE_QTCLOUD_LEARN_API_BASE_URL` / `VITE_QTCLOUD_AUTH_API_BASE_URL`；pre-release 注入 `https://api.quanttidetech.com/qtcloud-learn` 与 `https://api.quanttidetech.com/qtcloud-auth`，正式 release 不注入、保持默认正式基址。

## [0.2.0-beta.2] - 2027-01-02（预发布）

### Changed

- 预发布环境适配：部署 workflow 改为 GitHub Release published 触发；pre-release 走 staging（域名 `lite.learn.cloud.quanttidetech.com`、独立桶 `qtcloud-learn-staging-lite`、独立状态 `qtcloud-learn/staging.tfstate`、Environment `staging`），正式 release 走 prod（Environment `prod`，需审批）。

## [0.2.0-beta.1] - 2026-12-31（预发布）

### Removed

- 旧 `?learner=<id>` 档案入口退役：删除旧档案页组件与其无身份参数的回退读取，带该参数的链接按现行路由落到作业入口。
- 删除公开档案页指向旧 `/works/` 的返回链接，改为返回班级页。

### Changed

- 旧 `/works` 链接在页面加载时把地址改写到 `/classes/`，作品清单只在班级页出现。
- 公开档案读取去掉「不指定就取第一位学员」的回退，只按公开 slug 解析后取档案。

### 发布记录（2026-12-31）

- tag `lite/v0.2.0-beta.1`；`npm run lint` 干净、`npm test` 26 项通过、`npm run build` 通过。

## [0.2.0-alpha.1] - 2026-12-30（预发布）

### Changed

- 主导航改为 班级 / 作业 / 我的：作业放中间且为默认入口（根路径、未知路径与旧 `/works` 都落到对应 Tab）；公开作品清单并入班级页，作品不再单独占一个 Tab。
- 「我的」页改用学习云账号登录后的本人数据（本人所在班级、本人提交记录、本人作品），删除本机身份选择与「我的作品」按本机选择展示。
- 班级压入页在登录且本班有学籍时展示本班共享资源：本班学员公开档案、班级进度（每件作业谁交了与计数）、本班作品；同班内容只读，没有编辑入口。

### Added

- 学习云账号登录：`LoginForm` 与 `auth.ts`（身份云 password grant 换 token，本机保存登录态，退出清除；未登录只能浏览公开班级与作品）。
- `AssignmentPage`：本人作业清单，标出已交 / 未交与最近一次提交，显示班级进度（已交人数 / 名单人数 / 已交学员），并提供提交表单（提交链接 + 可选备注，可再次提交）；无本班学籍时给提示不给填报入口；登录失效自动回登录表单。
- `memberApi.ts`：我的学籍、本班共享资源、本班作业、我的提交记录、提交本人作业；请求不传 `learner_id`，身份由 token 决定。

### 验证

- `npm run lint` 无错误、`npm test` 5 个文件 23 项通过、`npm run build` 通过。

### 发布记录（2026-12-30）

- tag `lite/v0.2.0-alpha.1`。


## [0.1.0] - 2026-12-28

### Added（首个正式版，相对 alpha 终点 `0.1.0-alpha.15`）

- 微信式三 Tab：作品 / 班级 / 我的；学员与作品为压入页，压入页隐藏底部导航、顶栏返回。
- 作品列表优先消费公开 `GET /portfolios`（旧 `/artifacts` + `/learners` join 自动回退），两级 slug 路由 `/learners/:learner/portfolios/:work`。
- 作品渲染：HTML fetch→解析开场跳转（≤3 跳）→注入 `<base>`→沙箱 iframe `srcdoc`；图片 fetch→blob；视频直连内容端点（Range 可拖动）；重试覆盖 429/502/503/504 与网络错误。
- beta.2：作品封面（图片懒加载真实封面 / 标题首字 + 班级色占位）、班级与学员筛选 chips + 结果计数、空班「整理中」、`DeadOrMissingState` 统一 dead/content_not_found/missing_dependency。
- beta.3：视频 Range 直连与弱网缓冲提示；图片保留 blob、HTML 保留 srcdoc。

### 验证

- 全量 `lint`、`5 files / 19 tests`、`build` 绿；线上 390×844 真浏览器：17 卡 17 封面、筛选计数正确、无横向溢出；详情连连看可玩；`/works/` 与深链 200。

### 已知非阻塞

- 真实视频作品暂未入库；学员账号映射（我的作品）属后续 `v0.1.1+`；自定义域名/网关根治 FC attachment 留平台批次。

## [0.1.0-beta.3] - 2026-12-28

### Changed

- 视频作品改为直连 provider 内容端点（配合 provider `v0.1.1-beta.3` 的 Range/206 流式支持）：`<video src>` 原生分段加载、可拖动；不再把整段视频 fetch 成 blob；新增缓冲/弱网提示（`onWaiting/onCanPlay/onPlaying`），播放错误落到统一缺失态
- 图片作品仍保留 fetch→blob 方案（绕开 FC 默认域名 attachment）；HTML 仍走 srcdoc

### Added

- 新增 `beta3.test.tsx`：视频使用内容 URL 且不触发整文件 fetch，缓冲提示在 `canPlay` 后消失；全量 **5 files / 19 tests** 通过，`lint`、`build` 绿


## [0.1.0-beta.2] - 2026-12-28

### Added

- 作品集封面：图片类作品用内容地址 `<img loading="lazy" decoding="async">` 真实封面；HTML/视频/链接用标题首字（或类型符）+ 按班级 id 哈希的稳定色占位（`role="img"`，可访问名称含作品标题），避免直接拉超大原图与 CLS
- 作品集筛选与计数：班级/学员两行 chips（`aria-pressed`、键盘可聚焦、横滑），结算行显示结果计数；无筛选结果给「没有符合筛选的作品」+「清除筛选」
- 空班级：班级压入页无作品时显示「该班作品整理中。」，不再给空网格
- 统一缺失状态 `DeadOrMissingState`（`dead` / `content_not_found` / `missing_dependency`）：说明原因 + 原始出处 + 重试；详情页内容 404 与无托管地址的作品统一走该组件，不白屏、不伪造可玩
- 小屏适配：≤430px 作品网格单列；筛选 chips 行 `overflow-x: auto` 不撑破视口
- 新增 6 个用例（封面/筛选与计数/空班/三类缺失状态/详情 dead 与缺依赖）；全量 **4 files / 18 tests** 通过，`lint`、`build` 绿

### Notes

- `missing_dependency` 目前由本端判定（无托管地址的 HTML 作品），provider `v0.1.1-beta.2` 的 `content_check` 仅管理员可见、不进匿名投影；公开字段对接留作兼容增量。

## [0.1.0-beta.1] - 2026-12-28

### Changed

- 作品清单数据层优先使用 provider beta.1 的公开 `GET /portfolios`（响应自带 `learner_slug`/`learner_name`、裁剪内部字段），不再强制 `/artifacts` + `/learners` 二次 join
- `fetchAllWorks` 在 `/portfolios` 返回 404（网关未登记或 provider 尚旧）时自动回退旧 `/artifacts` + `/learners` 链路；500 等其他错误不静默回退，避免掩盖真实故障

### Added

- 新增 `listPublicPortfolios({classId, learnerSlug, signal})` 与 `profile.test.ts`（6 个用例：映射、过滤参数、200 直连、404 回退、500 抛错）

## [0.1.0-alpha.15] - 2026-12-28

### Fixed

- 作品内容请求对瞬时 429/502/503/504 与网络错误自动退避重试最多 3 次，避免一次冷启动抖动直接显示“作品内容加载失败（HTTP 502）”；404 等确定性错误不重试

## [0.1.0-alpha.14] - 2026-12-28

### Fixed

- 班级名不再直接显示 `/classes` 的期次字段“首期”：优先采用作品数据中的 `class_name`，无作品的班级按课程代码映射为 AI 创意/办公/编程/写作/生产实习班

## [0.1.0-alpha.13] - 2026-12-28

### Fixed

- 底部 Tab 与返回链接统一使用尾斜杠地址（`/works/`、`/classes/`、`/me/`），修复私有 OSS 回源下无尾斜杠 Tab 地址 404

## [0.1.0-alpha.12] - 2026-12-28

### Changed

- 主入口从单个学员档案改为**作品集清单**：根路径 `/` 与 `/works` 展示全部作品并按班级分组
- 新增微信式底部三 Tab：**班级**（`/classes`、班级详情 `/classes/<id>/`）、**作品**（`/works`）、**我的**（`/me`）
- 「我的」在学员账号开通前使用本机选择的学员身份（localStorage 记忆），展示该学员作品与完整档案入口；不做登录/授权
- 学员档案与作品详情作为压入页，不显示底部 Tab；保留 `/learners/<slug>/...` 与旧 `?learner=` 兼容入口
- 拆出 `CatalogPages` / `ProfileViews` / `BottomNav` / `WorkCard` 模块；测试改为覆盖三 Tab、班级压入页、身份选择与旧档案兼容

## [0.1.0-alpha.11] - 2026-12-28

### Fixed

- HTML 作品在 lite 侧识别开场页的 `location.href="game.html"` / meta refresh 跳转并自动改取目标 HTML（最多 3 跳），多页面作品无需改源码即可在档案内打开；补全 kza 作品镜像遗漏的 `engine.mjs` / `feedback.mjs` / `decor.mjs`

## [0.1.0-alpha.10] - 2026-12-28

### Fixed

- 作品内容统一改为 fetch 后用 iframe `srcdoc`（HTML，注入 `<base href>` 指向 provider 内容目录）或 blob URL（图片/视频）渲染，绕开 FC 默认域名强制 `Content-Disposition: attachment` 导致的空白/下载

## [0.1.0-alpha.9] - 2026-12-28

### Fixed

- 根路径缺省学员从 list 第一位（可能是无公开 slug 的 lea-1）改为第一位有公开 slug 的学员，线上默认打开可见真实学员

## [0.1.0-alpha.8] - 2026-12-28

### Added

- 两级公开路由：`/learners/<slug>/` 学员页与 `/learners/<slug>/portfolios/<work-slug>/` 作品档案页（含 `router.ts`）
- 作品档案页接 provider `GET /learners/{l}/portfolios/{w}`，按 `content_kind` 用 iframe/图片/视频渲染 `hosted_url`（请求时从 Gitea 读取，不落静态存储）
- 学员页作品卡优先链到作品档案页（有 `slug` 时），无内容或死链显示来源/存档占位
- 保留 `?learner=` 与默认第一位学员的旧入口兼容

### Changed

- 作品数据源扩展 `content_kind` / `hosted_url` / `entry_path` / `link_status`；学员卡接入公开 `slug`
- 版本号 0.1.0-alpha.6 → 0.1.0-alpha.8（含 alpha.7 两级路由工作）

## [0.1.0-alpha.6] - 2026-12-22

### Changed

- 从学员作品合集改为学习者公开档案：单页只对应一位学习者，移除班级与学员的二维标签和全站汇总
- 公开学员卡只展示 `id` / `name` / `badge` / `bio`，不再展示内部备注 `note`
- 页面改为学习档案四区骨架：产出接入真实作品，考核记录 / 学习轨迹 / 能力画像为未接入空态，不填假数据
- 数据源改为 `GET /learners/{id}` + `GET /artifacts?learner_id={id}`，地址参数 `?learner=<id>` 指定学习者，缺省取列表第一位
- `src/learners.ts` 重命名为 `src/profile.ts`

## [0.1.0-alpha.5] - 2026-12-18

### Changed

- 学员与作品数据源从静态 `learners.ts` 切换为学习云 `GET /qtcloud-learn/learners` + `GET /qtcloud-learn/artifacts`，页面契约与展示不变
- 新增加载中、加载失败与重新加载状态

### Added

- 李婕菡《连连看 ONET · 量潮 2.0》上站，她的徽标改「6 个游戏 + 1 个视频 + 1 份学习记录」；作品共 16 → 17 件

## [0.1.0-alpha.4] - 2026-12-07

### Added

- 刘玥鋆四格《展示，而非告知》（雨夜长椅版）上站，她的徽标改「1 个游戏 + 1 部漫画」
- 秦悦鑫《展示，而非告知（改版）》上站（竖版四段），她有三件作品；作品共 14 → 16 件

## [0.1.0-alpha.3] - 2026-12-07

### Changed

- **学员改用真名**（李婕菡、刘玥鋆、kza Yang、孟金曼、秦悦鑫），代号退场；每件作品标上所属班级
- **新增标签栏**：班级（全部 / AI编程班 / AI创意班）与学员（全部 / 各学员）两行互斥标签，两个维度叠加生效，原来的作者锚点导航被标签栏替掉
- 页脚改为「当前显示 N 位作者、M 件作品；全站共 …」

### Added

- 秦悦鑫四格漫画《展示，而非告知》上站（站内作品图），作品共 13 → 14 件

## [0.1.0-alpha.2] - 2026-12-07

### Changed

- 页眉说明改为「2026-12-04 作品研讨会，外加 12-07 前的创意课作品」

### Added

- 学员作品补创意课三件：学员 A 加「创意剪辑 · 从一句话到一款能玩的游戏」（进行中，改版已发、正在收读者反馈），学员 D 加「一款游戏是怎么做出来的（引导视频）」（已完成），新增学员 E 卡「漫画草稿 · 雨夜、聚餐与出差」（已完成）；页眉说明补上创意课作品。作品总数 10 → 13

## [0.1.0-alpha.1] - 2026-12-04

### Added

- 学员作品合集站首版（`src/lite`）：单页四张学员卡 + 作者药丸导航 + 作品网格，React + Vite + TypeScript + vitest + eslint；学员用代号，真名不入仓（署名口径未定）
- 部署清单：`.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 + CDN 刷新）与 `manifests/terraform/lite.tf`（站点桶、CDN 私有回源、根路径改写、强制 HTTPS、CNAME）
