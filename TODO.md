# qtcloud-learn TODO（预发布晋级看板 · beta 起点）

> 本文件是给负责人看的**发布列车总览与晋级看板**：把 [ROADMAP.md](ROADMAP.md) 的正式版规划落成 `beta.N → rc.1 → 正式版` 的可勾选门槛。可直接派发的执行级任务单在 [src/provider/TODO.md](src/provider/TODO.md) 与 [src/lite/TODO.md](src/lite/TODO.md)。
>
> **2026-12-28 版本决定（用户拍板）**：qtcloud-learn **从 beta 重新编排**——两条线的 alpha 序列在 provider `v0.1.1-alpha.10`、lite `v0.1.0-alpha.15` 终止；未完成功能全部编入 beta。已发 alpha tag 是线上历史基线，**不重打、不覆盖、不删除**。
>
> **发布授权**：每个 beta 批次按计划完成、本地闸门绿后，默认发对应 beta tag 并线上回读，不再请示；`rc.1`、正式版、跨仓网关生产变更、terraform apply、生产数据迁移 `-apply`、submodule 指针推送仍需用户明确发令。

## 版本列车总览

| 端位 | 已发布基线 | 目标正式版 | 新预发布序列（beta 起点） | 当前状态 |
|:--|:--|:--|:--|:--|
| provider | **正式 `v0.1.1`（2026-12-28）**；历史 `v0.1.0` / alpha.10 | **`v0.1.1` 已发布** | `beta.1✅→beta.2✅→beta.3✅→v0.1.1✅`（跳过 RC，用户发令） | tag `provider/v0.1.1`，run `52339264423` success；FC `/healthz`、`/portfolios` 200，Range 稳定 206（冷启动首次 502 重试恢复） |
| lite | **正式 `lite/v0.1.0`（2026-12-28）**；历史 alpha.15 | **`lite/v0.1.0` 已发布** | `beta.1✅→beta.2✅→beta.3✅→lite/v0.1.0✅`（跳过 RC，用户发令） | tag `lite/v0.1.0`，run `52339878459` success；线上 bundle `index-CtUujlB0.js` 200，`/works/` 200 |

> 两条线版本号独立、不强行同号；但 **lite beta.1 依赖 provider beta.1** 的 `/portfolios` 与档案新字段，发布顺序 provider beta.1 → lite beta.1。

## 当前位置（磁盘 + tag 事实）

- provider `internal/version/version.go` = `0.1.1-beta.1`，tag 同号（beta.1 已发布，run `52297764070`）；已含托管字段、两级档案、slug 迁移、archive/health、Gitea 只读与 `proposal_ref` 对齐、外链 `check-links`、内容端点（按请求读 Gitea raw，不静态化）、CORS/inline、上游 5xx 重试，以及 beta.1 的公开 `GET /portfolios`、档案学员身份与全公开读 CORS。
- lite `package.json` = `0.1.0-beta.1`，tag 同号（run `52298520932`，bundle `index-CA3_Q0MJ.js`）；线上 `lite.learn.cloud.quanttide.com` 为微信式三 Tab（作品/班级/我的）+ 学员/作品压入页，作品 srcdoc/blob 渲染与重试已验收（用户“可以了”）。
- 下游消费者：qtclass（`~/repos/quanttide/defaults/quanttide-tech/apps/qtclass`）**2026-12-28 最终定为经 qtclass provider 集成**：qtclass provider `v0.6.1` 把学习云 beta.1 契约收敛为自己的稳定 `/portfolios`、两级档案与 content 接口（供 lite/studio/cli/跨服务继承），当前 `alpha.1` 已发（run `52299592074`）、`alpha.2` 做契约对齐+流式+路由；qtclass lite `v0.7.3-alpha.1` 已发（run `52299691169`），默认调 qtclass 同源，直连仅降级。学习云是作品能力唯一事实源，qtclass 是稳定门面。
- 云端：provider 经 `https://api.quanttide.com/qtcloud-learn` 与 FC 直连域名可达；Gitea 组织 `quanttide-class` 16 个作品仓（kza 缺模块已补推 `engine/feedback/decor.mjs`）。

---

## ① Beta — 补缺口 + 真浏览器验收（当前阶段，批次可递增）

| Beta 批次 | provider `v0.1.1` 线 | lite `v0.1.0` 线 | 批次出口判据 |
|:--|:--|:--|:--|
| **beta.1（✅ 两端已发）** | 公开 `GET /portfolios`（过滤/limit/匿名白名单）；档案补 `learner_slug/learner_name`；全公开只读路由 CORS+OPTIONS；统一错误体 | 切 `listPublicPortfolios`（`/portfolios` 优先、旧 `/artifacts`+join 回退），三 Tab 与类型收敛 | provider FC 直连 curl 三项已验、lite 线上 17 卡+详情回读均通过（**网关 `/portfolios` 仍 404，待登记**） |
| beta.2（候选批） | 仓内相对依赖巡检 `check-content`（缺入口/缺依赖/ok）+ 可选 migrate | 封面/占位、筛选计数/空态、统一 `DeadOrMissingState`（对接缺失依赖态） | 缺依赖夹具判 `missing_dependency`；390px 无溢出、空态不白屏 |
| beta.3（候选批） | 内容端点流式 `OpenRaw` + Range/206/HEAD + ETag/304 + 分类缓存 | 视频 Range 直连可拖动、图片按需 blob、弱网骨架/超时 | `curl -r` 见范围行为；真机视频拖动、图片正常 |

- **Beta 出口判据（→ rc）**：三批承诺能力代码闭环并已发 beta 验证；关键路径（合集 → 班级/学员 → 作品详情 → 试玩）在手机与干净浏览器可用；阻塞缺陷清零或书面降级；匿名投影无内部字段泄漏。

> **2026-12-28：用户直接发令正式版，跳过 RC**：`provider/v0.1.1`（commit `c33c7e0`，run `52339264423`）与 `lite/v0.1.0`（commit `cf0f8d3`，run `52339878459`）均已部署并线上回读。

## ② RC — 冻结 + 完整回归（需用户发令）

- [ ] 发布 `provider/v0.1.1-rc.1`、`lite/v0.1.0-rc.1`（可分别发）；RC 只修阻塞缺陷。
- [ ] provider 全量 `go vet`/`go test` + 网关经 `api.quanttide.com/qtcloud-learn` 回读；lite 全量 `lint/test/build` + 390×844 端到端 + 线上回读。
- [ ] 跨仓网关路由与 SPA fallback/自定义域名等生产变更在此阶段由用户发令执行（见“待定”）。
- **RC 出口判据（→ 正式）**：无未处理阻塞缺陷，CI/部署/线上回读一致，观察期达标，用户确认发正式。

## ③ 正式 — `provider v0.1.1` / `lite v0.1.0`（需用户发令）

- [ ] 用户拍板：CHANGELOG 折叠、版本源（`version.go`/`package.json`）切正式、打 tag（一条一推）、盯部署。
- [ ] 线上回读与真机复验；parent/根仓 submodule 指针三层推送（需授权，走 repo-family-push）。
- [ ] 正式后进入观察期（见下）。

---

## 阻塞缺陷口径（任一命中即阻塞对应正式版，修复后重新起算观察期）

1. 学员作品页出现无解释 404/白屏，或样板作品在干净浏览器（无缓存、无代理）无法完成核心交互。
2. 公开响应泄露 `note`/`user_id`/`artifact_refs`/`proposal_ref`/`check_detail` 等内部字段，或 lite 出现任何写操作/提交按钮（破坏只读守卫）。
3. 两级 URL 刷新或外部分享在生产返回 404（SPA fallback / 尾斜杠问题未解决）。
4. provider 迁移命令在真实 OSS/JSON 快照上非幂等、损坏或不可回滚（迁移前必须备份 `artifact.json`）。
5. 未授权把含真实学员姓名的作品批量公开到新公开仓或 GitHub 发布。
6. 巡检/存档端点缺少管理员鉴权，或能被匿名触发写操作/批量外联。

## 观察期

- lite RC 后至少 **3 天**真实使用；手机移动网络走通“合集 → 班级/学员 → 作品页 → 试玩”闭环。
- provider RC 后至少一个巡检周期：`check-links`/`check-content` 连续 3 次结果稳定、误报可解释。

## v0.2 破坏性积压（本线不做，启动前需用户发令）

- provider：移除 `url`/`source_url` 双写兼容层；slug 收紧为必需公开主键、调整 `/artifacts/{id}` 寻址；收紧匿名投影；不兼容 schema 升级；模型是否升入 `quanttide-learn-toolkit`。
- lite：删除 `?learner=<id>` 入口与单页兼容层，两级路由唯一化（保留重定向/失效提示）。
- cli/studio：首个正式版后的不兼容命令/发布线重置，各自独立排期。

## 自主推进项与客观发布闸门（agent 每轮自行判断，不上抛方案选择）

1. **beta.2/beta.3 写码与预发布**：按授权直接实现、发 beta tag 并回读，无需请示；正式 `v0.1.1`/`lite/v0.1.0` 的 tag 与生产 terraform apply 属既有发布闸门，到 rc 后按发布纪律收口。
2. **跨仓 API 网关（agent 自行执行的发布收尾，非决策上抛）**：正本 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`。① **qtclass 对外稳定入口（跨服务继承，优先）**——qtclass 段新增 `GET /qtclass/portfolios`、`GET /qtclass/learners/{l}/portfolios/{w}`、`GET /qtclass/learners/{l}/portfolios/{w}/content/{path...}` 指向 `$QTCLASS_FC`，由 agent 在发布窗口改脚本、DeployApi、回读；② 服务间回源已不依赖公网网关——qtclass provider alpha.4 起用 `QTCLASS_LEARN_API_BASE_URL` 直连 learn FC，故 learn `/portfolios`、content 公网路由仅作运维/降级可选。多级 `{path...}` 网关不支持时，content 公网入口走 FC 域名，不阻塞。
3. **lite SPA fallback 与 FC 自定义域名/attachment 根治**：agent 自行排序，先用 srcdoc/blob 与尾斜杠现状保证可用，自定义域名/网关 content 代理排入 beta.3/平台批次并自行实施 terraform（生产 apply 走既有 CI 发布闸门）。
4. **学员授权与巡检调度**：agent 给默认方案（公开只读投影 + cli/外部定时 check）推进；涉及真实学员姓名的 GitHub 公开发布仍属合规闸门，未确认前只在内部/受限公开面展示。
5. **OSS 桶命名与 studio/cli 节奏**：是否统一环境后缀；studio `v0.1.2`、cli `v0.1.0/0.1.1` 是否在本主线正式版后再排（避免并行铺开）。
