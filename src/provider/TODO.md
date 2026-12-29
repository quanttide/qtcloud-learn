# provider TODO（v0.1.1 历史看板 + 班委服务端 v0.1.2→v0.1.6）

> **分工（2026-12-29）**：本文件承载 provider **技术实现与预发布任务**（模型/端点/鉴权/测试/迁移/alpha-beta）；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局契约与列车见根 [TODO.md](../../TODO.md)。

> **2026-12-29 最终定位（用户拍板）**：班委主执行、**主战场是 Studio**；provider 是 Studio 班委工作台的服务端。全局列车与验收以应用根 [TODO.md](../../TODO.md) 为准，本文件只列 provider 可执行项；下方 v0.1.1 beta→正式是**已交付历史记录**。
>
> 班委写权限＝「所属班级 active membership + 角色 duty」的有限授权，**不发全局 admin token**；任命/改角色/跨班需管理员或教师；敏感名单最小化入库，公开投影继续裁剪内部字段。

## 班委服务端任务（按版本号推进，兼容增量）

### `v0.1.2-alpha.1` 班级角色与鉴权（✅ 已发布并线上回读）

- 发布：commit `f10e0c0`，tag `provider/v0.1.2-alpha.1`，Deploy Provider run `52488034719` success（镜像 `v0.1.1`→`v0.1.2-alpha.1`，函数 `qtcloud-learn-prod`，Apply 3 changed）。
- 线上回读 FC `https://qtcloudarn-prod-eqphqlhpoh.cn-hangzhou.fcapp.run`：health 200；GET/POST memberships、`/me/memberships` 匿名 401；`GET /classes` 200。网关逐条路由未登记（公网 404），Studio 暂走 FC 直连。

- [x] 新增 `ClassMembership` 领域类型（`internal/domain/membership.go`：角色/动作域/任期/状态、`Allows/IsCurrent`）+ `membership` 快照存储（`internal/store/membership.go`，旧快照零值兼容）与 store 测试。
- [x] 端点（`internal/handler/membership.go`）：`GET /classes/{id}/memberships`、`POST /classes/{id}/memberships`、`PATCH /memberships/{id}`、`GET /me/memberships`；`/me` 经身份云 `sub`→`Learners.FindByUserID`。
- [x] 班级级鉴权：`MembershipStore.Authorize` + handler 复用入口 `AuthorizeClassAction`（供作业/纪要端点接入）；匿名写 401、跨班/越权 403、任命类非管理员 403；写记录 `AppointedBy/UpdatedAt`。
- [x] 路由注册到 `cmd/server/router.go`；错误码补 `membership_not_found/exists/role_invalid/status_invalid/class_forbidden`。API 参考文档与网关新路由登记留发布收尾（不阻塞 FC 直连）。
- [x] `gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿；本地 HTTP 冒烟四个端点匿名 401、`/classes` 公开 200。
- 落地：新增 5 个文件（domain/store/handler 实现 + domain/store 测试），改 router/errors/version/CHANGELOG；版本源 `0.1.2-alpha.1`。

### `v0.1.2-beta.1/.2/.3` 作业循环、核对与集成测试（✅ 已发布并线上回读）

- [x] `Assignment`/`Submission` 模型、存储与端点（布置、提交、列表、评审）；班委写接 `AuthorizeClassAction`（动作域 `assignment:manage` / `submission:review`）。
- [x] 名单核对纯函数 + 单测：名字 trim/全半角归一、未交/已交/重复（只算最新）/名单外四类；空名单、重复提交、乱序。
- [x] 学员「仅本人」只读端点（`GET /me/submissions`）；学员本人提交强制本人 learner。
- [x] POST 动作别名（`/memberships/{id}/update`、`/submissions/{id}/review`）绕开 FC PATCH 拦截；CORS 放行写方法。
- [x] 集成测试 `cmd/server/integration_test.go`：完整闭环 + 鉴权矩阵 + CORS 契约；全量 `go test` 绿；已发 `v0.1.2-beta.3`（run `52501167554`）。

### `v0.1.3` 热修与入口纠偏（✅ 正式已发布）

- [x] `/me/memberships`、`/me/submissions` 无数据返回 `[]`（不再返回 null）；回归集成测试。
- [x] 正式补丁 tag `provider/v0.1.3` 已部署并回读。

### `v0.1.4` 评审与公示（下一业务列车）

- [ ] 公示只读投影端点（按 assignment/class 产出可公开或本班可见汇总），复用鉴权；必要时增 `visibility` 与姓名公开授权字段。
- [ ] 改判记录与审计事件（快照内 actor/动作/时间）；`ref`（issue/PR 编号/链接）字段与校验（原 beta.1 条目标注的 ref 尚未落字段）。
- [ ] 集成测试：评审三态流转、公示投影不泄漏内部字段、跨班/匿名访问控制。

### `v0.1.5` 纪要与班务、`v0.1.6` 交接与审计

- [ ] `MeetingNote` 模型/端点：`class_id/week/body/todos/created_by`，列表与 Markdown 导出所需字段（v0.1.4）。
- [ ] 交接：批量 end membership + 任命新一届的服务端操作（管理员/教师授权）与审计记录；作业/纪要引用可追溯（v0.1.5）。
- [ ] 审计查询（班委动作时间线）供 Studio 监督视图；不新建独立审计库前先用快照内事件记录（v0.1.5）。
- [ ] 若新增持久化集合，补 `cmd/migrate` 幂等迁移（dry-run 缺省、`-apply` 前备份快照）。

> 版本源当前 `0.1.2-beta.3`；正式 `v0.1.2` 范围已收敛为「收齐并核对一次作业」，评审/公示拆到 `v0.1.3`。正式 tag 与生产发布需用户发令。

## v0.1.1 历史看板（已发布，勿重开）

## 当前基线（磁盘 + tag 事实）

- 已发正式：`provider/v0.1.0`（2026-12-22，四实体契约冻结）。
- 本线 alpha 终点：**`provider/v0.1.1-alpha.10`**（`internal/version/version.go` = `0.1.1-alpha.10`），已含托管字段、两级档案、slug 迁移、archive/health、Gitea 只读接入与 `proposal_ref` 对齐、外链 `check-links`、可渲染合同与内容端点、内容 CORS/inline、Gitea raw 5xx 重试。
- 持久化：file/OSS 整表快照（生产 OSS `qtcloud-learn-data`，键 `fc/artifact.json`）；路由约 31 条。
- 方案正本：`docs/dev-guide/portfolio-hosting.md`；API 参考 `docs/api-references/provider.md`。

---

## `v0.1.1-beta.1`：公开作品集契约 + 全公开读 CORS（✅ 已发布并经 FC 直连验收）

> 发布：tag `provider/v0.1.1-beta.1`（commit `665eac6`），Deploy Provider run `52297764070` success（含 terraform apply）。
> 线上回读（FC 直连 `https://qtcloudarn-prod-eqphqlhpoh.cn-hangzhou.fcapp.run`）：`GET /portfolios?limit=2` 200 且条目含 `learner_slug/learner_name`、无 `note`；`GET /learners/lijiehan/portfolios/lianliankan-onet` 200，`note_present=False`；`OPTIONS /portfolios` 204 带 ACAO/Methods/Headers；非法 limit 400 `invalid_query`。
> **遗留**：经网关 `https://api.quanttide.com/qtcloud-learn/portfolios` 仍 404（网关未登记该逐条路由）；跨仓 `api-gateway/deploy.sh` 生产变更需用户授权，见根 TODO 待定。

> 触发：下游 qtclass provider `v0.6.1` 聚合学习云时，缺干净公开列表、档案缺学员身份、第三方域 fetch 被 CORS 拦。本批只做**只读兼容增量**，不改 `/artifacts` 管理员/全量契约。**一次只派这一组**，做到测试绿 + 本地 curl 三项即发 beta.1。

- [x] 1. **新增 `GET /portfolios` 公开作品集列表**：handler `ListPortfolios`（位置 `internal/handler/artifact.go` 或新 `portfolio_list.go`），复用 `Store.ListFiltered` + `Learners` join；返回匿名安全投影数组（复用 `artifactPublic` 白名单）；支持 `class_id`、`learner_slug` 过滤与 `limit`（默认/上限给常量，防止一次拉全量大字段）；非法 `limit` 回 `400 invalid_query`；路由注册到 `cmd/server/router.go` 公开区。
  - 验收：匿名 200 且响应不含 `note/user_id/artifact_refs/proposal_ref/check_detail/source_url`；`class_id`/`learner_slug` 过滤与 `limit` 生效；测试覆盖空列表、过滤、limit 裁剪、匿名白名单。
- [x] 2. **两级档案投影补学员身份**：`Portfolio` handler（`internal/handler/artifact_gitea.go`）当前只回 artifact。包一层 portfolioView 或在公开投影补可选 `learner_slug`（=路径 slug）与 `learner_name`（`Learner.Name`）；管理员投影保持全量。
  - 验收：`GET /learners/{ls}/portfolios/{ws}` 200 响应含 `learner_slug/learner_name`；未知 learner/work 仍 404 `learner_not_found`/`portfolio_not_found`；旧客户端忽略新字段不破坏；测试断言字段与匿名裁剪。
- [x] 3. **全公开只读路由 CORS + OPTIONS 预检**：当前仅内容端点写 `Access-Control-Allow-Origin: *`。在 `cmd/server` 加最小 CORS 中间件，覆盖公开 GET（`/portfolios`、两级档案、`/learners`、`/classes`、内容端点）并响应 `OPTIONS` 预检 204，允许 `Origin/Content-Type/Authorization` 与 `GET/OPTIONS`；**不得**借 CORS 放开管理写路由的鉴权。
  - 验收：`OPTIONS /portfolios` 204 且带 `Access-Control-Allow-Origin`/`Allow-Methods`/`Allow-Headers`；带 `Origin` 的公开 GET 回 ACAO；匿名访问 `/admin/*` 仍 401/403（测试锁定）。
- [x] 4. **错误体统一**：新端点沿用 `writeError` 的 `{error:{code,message}}`，与 qtclass `mapAPIError` 解析一致；补 `invalid_query` 错误码（如尚缺）并写入 API 参考。
- [x] 5. 文档：`docs/api-references/provider.md` 把 `GET /portfolios` 与档案新增字段、CORS 行为移入正式章节；README 路由表同步；CHANGELOG 在 `[Unreleased]` 预记 beta.1（发版轮再切版本节）。

**beta.1 出口判据**：

```bash
cd src/provider
gofmt -l ./...        # 无输出
go vet ./...
go test ./... -count=1
```

本地起服务（`DATA_DIR=/tmp/qtlearn-beta1 go run ./cmd/server`）curl：`/portfolios` 200 安全投影、档案含学员字段、`OPTIONS` 204。全绿后发 `provider/v0.1.1-beta.1`（版本源 + CHANGELOG + tag 一条一推），CI 部署后线上经直连/网关回读上述三项。

---

## `v0.1.1-beta.2`（✅ 已发布）：仓内作品依赖完整性巡检

> 触发：kza 作品线上卡“正在支起摊位…”，根因是镜像漏推 `engine.mjs/feedback.mjs/decor.mjs`；`check-links` 只探第三方外链，发现不了仓内相对依赖缺失。

- [x] 1. `internal/gitea` 依赖提取：新增 `deps.go`（`ExtractDependencies` / `ResolveDependency` / `IsScriptOrStylePath`），覆盖 HTML `src`/`href`、JS `import`/`export ... from`/动态 `import()`/`fetch(`，CSS `url()`/`@import`；去重保存顺序、剥 query/hash、跳外链/锚点/协议相对、解析 `./`/`../` 并丢弃越界；支持 JS/HTML/CSS 逐层向下检查。
- [x] 2. 新增 `POST /admin/artifacts/check-content`（管理员，`artifact_check_content.go`）：复用 `authenticate+isAdmin` 与 `selectCheckTargets`；进程内 `checkContentMu` 防重入 409 `check_content_in_progress`；55s 预算、并发 4、单作品 40 文件上限；按 `proposal_ref` 列树、缺入口判 `missing_entry`、递归依赖缺失判 `missing_dependency`（最多 5 条）、树/读失败/超时判 `unreadable`、无 ref 记 `skipped`；回写**新增可选字段 `content_check`**（`domain.LearnArtifact.ContentCheck`，不进匿名投影，不动 `link_status/check_detail`）；错误码新增 `check_content_in_progress`。
- [x] 3. 单测：`internal/gitea/deps_test.go`（HTML/JS/CSS 提取、query/hash 剥离、外链跳过、越界丢弃）；`internal/handler/artifact_check_content_test.go`（`r-full`→ok、`r-missing`→missing_dependency、`r-noentry`→missing_entry、`r-broken`→unreadable、无 ref→skipped；匿名 401/非管理员 403/非法 body 400/未知 id 404/空 id 400；ids 过滤；公开投影不泄漏 `content_check`；防重入 409）；全量 `go test ./...` 绿。
- [ ] 4. （可选，留 rc 后/`v0.1.2`）`cmd/migrate check-content` 离线批量巡检：默认 dry-run，`-apply` 才回写，绕开 FC 60s 限制全量扫 16 仓。

**beta.2 出口/发布**：

- [x] 缺依赖夹具判 `missing_dependency`；全量 `gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿。
- 发布：`internal/version/version.go` = `0.1.1-beta.2`、CHANGELOG `[0.1.1-beta.2]`；打并推 `provider/v0.1.1-beta.2`，盯 deploy。
> 发布：commit `9cad753`，tag `provider/v0.1.1-beta.2`，Deploy Provider run `52332074701` success；线上回读 `/healthz` 200、`/portfolios?limit=1` 200；匿名 `POST /admin/artifacts/check-content` 返回 401 `authorization_required`（路由已注册；管理员 JWT 跑真实 16 仓待回读时确认 60s 内，超时转 migrate 离线）。
- [ ] 线上对真实 16 仓跑 `POST /admin/artifacts/check-content`（需管理员 JWT；本轮未持有，待管理员回读时确认 60s 内；超时则转 `cmd/migrate check-content` 离线方式）。匿名调该路由应为 401（路由已注册）。

## `v0.1.1-beta.3`（✅ 已发布）：内容端点流式 / Range / 条件请求

> 触发：`Content` 现用 `RawFile` 整文件读进内存再一次性写（视频/大图费内存、不支持拖动），固定 `max-age=30` 无 ETag；FC 单实例有超时/OOM 风险。

- [x] 1. `internal/gitea/raw_stream.go`：`OpenRaw` 返回 `io.ReadCloser + Header + StatusCode`，透传 Range/条件头；404 转 `ErrNotFound`，其它非 2xx 关闭 body 报错；保留 `RawFile` 供巡检/迁移。
- [x] 2. `content_stream.go`：`Content` 改流式 `io.Copy`，注册 `HEAD` 同路由（HEAD 只写头）；透传 `Content-Range/Accept-Ranges/Content-Length/Last-Modified/ETag` 与 206/304。
- [x] 3. 条件与缓存：上游 ETag 优先，缺省用 FNV 弱 ETag；`If-None-Match` 命中上游 304 原样返回；分类 `Cache-Control`（HTML 30s / 媒体字体 300s / 其它 60s）；保留 CORS `*`、`Content-Disposition: inline` 并补 `Access-Control-Expose-Headers`。
- [x] 4. 测试：`content_stream_test.go` 模拟支持 Range/ETag 的上游，覆盖 206 分片字节与 `Content-Range`、HEAD 无 body、304；既有 `artifact_content_test.go` 全过；全量 `gofmt/vet/go test ./...` 绿。

**beta.3 出口/发布**：

- [x] 本地门禁绿（`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1`）→ 发 `provider/v0.1.1-beta.3`。
- [x] 线上回读：commit `f1e7228`，tag `provider/v0.1.1-beta.3`，Deploy Provider run `52334327235` success；`HEAD .../content/index.html` → 200、`Content-Length: 49418`、`accept-ranges: bytes`；`curl -r 0-15` 首次遇 Gitea 冷启动 502（已知瞬时），重试连续 3 次 `206`、`Content-Range: bytes 0-15/49418`、分片 16 字节为 `<!DOCTYPE html>`。

---

## `v0.1.1`（✅ 已发布正式版，2026-12-28 用户发令跳过 RC）

- [x] 跳过 `rc.1`：beta.1..3 已覆盖公开契约、巡检、流式 Range 三批能力，全量 `gofmt/vet/test` 绿，线上 FC 回读通过；用户 2026-12-28 直接发令正式版。
- 版本源 `internal/version/version.go` = `0.1.1`，CHANGELOG 出 `[0.1.1]` 汇总正式节；打并推 `provider/v0.1.1`，盯 Deploy Provider 并线上回读。
- 发布证据（commit/run/回读）在发布后回填本文件与私有报告。
- 发布：commit `c33c7e0`，tag `provider/v0.1.1`，Deploy Provider run `52339264423` success；FC `/healthz=ok`、`/portfolios?limit=1` 200；`curl -r 0-7` 冷启动首次 502（Gitea 冷启动），重试连续 `206` + `<!DOCTYP` 分片。

## `v0.1.1-rc.1` → `v0.1.1`（历史标题，已由上面的正式发布取代）

- [ ] **RC 冻结**：只修阻塞缺陷；`go test ./...` + `go vet` + 线上回读全绿；发布 `provider/v0.1.1-rc.1` 需用户发令。
- [ ] 网关路由登记（跨仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`，**另开生产变更任务**）：补 `GET /portfolios`、CORS/OPTIONS 网关透传、archive/check-links/health 等管理路由（管理路由是否经公网网关按安全口径定），以及现有遗漏的 `PATCH` 路由；确认 `check-links`/`check-content` 在网关 60s `ServiceTimeout` 内。
- [ ] 迁移顺序验收：先部署支持新字段版本 → 备份 `artifact.json` → 无旧实例写入时执行迁移 → 回读并验证后续 PUT/PATCH/重启不丢字段（生产 `-apply` 单独授权）。
- [ ] 巡检调度：cli（`v0.1.1`）或外部计划定时触发 `check-links`/`check-content`，否则“连续 3 次巡检稳定”无法验收。
- [ ] 备份/恢复演练：OSS 快照 + RDS（若后续用库）恢复一次。
- [ ] 用户拍板正式版号与时间：CHANGELOG 折叠、`internal/version/version.go` 切 `0.1.1`、打 `provider/v0.1.1`（一条一推）、线上回读。

## v0.2.0 破坏性积压（本线不做）

- 移除 `url`/`source_url` 双写兼容层、收口字段语义。
- slug 从可选映射收紧为作品必需公开主键，改变 `/artifacts/{id}` 按内部 id 寻址。
- 收紧匿名投影、移除仍下发字段；不兼容持久化 schema 升级且无自动迁移。
- 若托管模型需跨端共享，评估升入 `quanttide-learn-toolkit` 三语言契约并同步发版。

## 明确不在自动任务内

- 生产 `terraform apply`、网关脚本真跑、`rc`/正式 tag、修改 RDS/OSS 真实数据（迁移 `-apply` 生产需当轮授权）。
- 跨仓改动 `quanttide-platform` 网关、`quanttide-gitea`；`quanttide-learn-toolkit` 本阶段不改。
