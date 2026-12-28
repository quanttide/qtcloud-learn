# provider TODO（执行任务单）

> 版本策略（2026-12-28）：兼容增量（可选字段/新端点/巡检/迁移）走 `0.1.1-alpha.1` 起；破坏性收口统一留 `0.2.0`。
>
> 决策口径（2026-12-28 已拍板）：托管字段与 learner slug 落 **provider 本地扩展模型**，不动 toolkit 三语言契约；学员 slug 采用 `Learner.slug` + 存量 `learner-<序号>-<slug>` 派生；作品 slug 由 provider 维护 17 件作品的显式对照表，进入公开投影；匿名公开作品投影含 `slug/hosted_url/snapshot_at/version/link_status/last_checked_at`，`source_url/artifact_refs/check_detail/proposal_ref/publish_ref` 仅管理员/内部；`url` 在 0.1.1 保持必填，`source_url` 双写留 alpha.2；巡检按 60 秒预算设计且不内置调度器。
>
> 直接可派的任务，按预发布段分组。**当前只把 `0.1.1-alpha.1` 写成可勾选条目**；后续段留标题级，前一段验收后再细化。版本号未拍板前不改 `internal/version/version.go`、不打 tag；生产 `terraform apply` 与 CI 发版不在自动任务内。

## 当前基线

- 已发布 `provider/v0.1.0`（2026-12-22）、`provider/v0.1.1-alpha.1`（2026-12-28，托管字段、两级作品档案端点与 `portfolio-slugs` 迁移）、`provider/v0.1.1-alpha.2`（2026-12-28，slug 唯一性/格式校验与 `source_url` 双写回退）、`provider/v0.1.1-alpha.3`（2026-12-28，archive/health 管理端点）与 `provider/v0.1.1-alpha.4`（2026-12-28，Gitea 只读接入与作品 `proposal_ref` 对齐）。
- 当前路由 29 条，测试文件 19 个；持久化 file/OSS 整表快照。
- 托管方案正本：`docs/dev-guide/portfolio-hosting.md`（第 5、7 节）。

---

## `0.1.1-alpha.1`：托管字段 + slug 只读端点 + 迁移（第一组）

> 一次只派这一组；做到 `go test ./...` 绿、本地冒烟通过即停，不与巡检/管理端点混在同一单。

- [x] **契约落点决策落地**：已定 **provider 本地扩展类型**（`internal/domain/models.go`），`Learner` / `LearnArtifact` 保留 toolkit 核心字段并增加 `slug` / 托管字段，`models_test.go` 以反射对照锁定 toolkit 字段集；不改 `quanttide-learn-toolkit`、`go.mod` 与 CI checkout ref。— 验收：`go build ./...` 通过，字段集对照测试通过。
- [x] 在作品模型/投影增加托管字段（ROADMAP 表中 10 个），JSON tag 与 `omitempty` 齐全；匿名投影白名单保留现有公开作品字段并增加 `slug/hosted_url/snapshot_at/version/link_status/last_checked_at`。— 位置：`internal/domain/models.go`、`internal/handler/artifact.go` 的 `artifactPublic` / `artifactView`。— 验收：新增测试断言匿名输出不含 `source_url/artifact_refs/check_detail/proposal_ref/publish_ref`，管理员返回全量。
- [x] learner slug：`internal/domain/slug.go` 的 `EffectiveSlug` / `LegacyLearnerSlug`，`internal/store/learner.go` 的 `FindBySlug` 与唯一性校验，`internal/handler/learner.go` 公开投影返回 `slug`。— 验收：`lijiehan→learner-01-lijiehan` 等派生映射测试、显式 `slug` 冲突 409 `learner_slug_conflict` 测试通过；内部 id 不作为 slug 命中。
- [x] 新增 `GET /learners/{learnerSlug}/portfolios/{workSlug}`：解析学员 → 列作品 → 按 work slug 命中；注册路由 `cmd/server/router.go`。— 验收：handler 测试覆盖命中、未知 learner 404 `learner_not_found`、作品不存在/不属于该学员 404 `portfolio_not_found`、匿名裁剪、管理员全量、`Vary: Authorization`；`go test ./...` 绿。
- [x] `cmd/migrate` 新增 `portfolio-slugs`：17 件作品显式 slug 对照表 + 初始 `link_status=unknown`；默认 dry-run 打印逐条建议，`-apply` 幂等写回，已有非空 slug/link_status 不覆盖；`-apply` 可写在子命令前后。— 位置：`cmd/migrate/main.go`、`internal/migrate/portfolioslug.go` + `_test.go`。— 验收：对快照副本跑两次 `-apply` 结果一致；迁移前备份 `artifact.json`、部署支持新字段版本后再执行的顺序写入 PR 说明。
- [x] `docs/api-references/provider.md` 把两级作品档案端点从「规划中」移入正式章节，补托管字段、公开/管理字段边界与错误码 `portfolio_not_found`/`learner_slug_conflict`；`src/provider/README.md` 路由与迁移命令同步。

**迭代上限**：本组不实现 check-links 真实探测、不实现快照抓取、不改 terraform、不动 toolkit 发版。

## `0.1.1-alpha.2`（已发布 `provider/v0.1.1-alpha.2`）

- [x] 作品 slug 唯一性守卫：同一 learner 下冲突返回 409 `artifact_slug_conflict`，在 `LearnArtifactStore` 创建/更新锁内校验（覆盖 PATCH 修改 `learner_id` 的边界）；补 slug 格式校验（小写字母/数字/连字符，非法 400 `invalid_slug`）。
- [x] 旧 `url` 与新 `source_url` 的兼容：创建/更新时 `source_url` 为空则复制 `url`；读/巡检缺省回退 `url`；`portfolio-slugs` 迁移补 `source_url=url`（已有非空值不覆盖）；`url` 继续保持必填。

## `0.1.1-alpha.3`（已发布 `provider/v0.1.1-alpha.3`）

- [x] `POST /admin/artifacts/{id}/archive` 坐标登记：请求体仅接受 `hosted_url`（必填）与 `version`（可选，省略保留原值），`snapshot_at` 服务端写入 UTC RFC3339；不做真实抓取、不改 `link_status`；缺 `hosted_url` 400 `hosted_url_required`，未知字段/非法 JSON 400 `invalid_body`，作品不存在 404 `artifact_not_found`；成功 200 返回全量模型。
- [x] `GET /admin/artifacts/health` 分组台账：`total` 与 `dead`（`link_status=dead`，不区分大小写）/`unfixed`（`hosted_url` 空）/`no_proposal`（`proposal_ref` 空）的 `{count, items}`，items 为按 id 升序的全量作品模型；同一作品可属于多组。
- [x] 管理员鉴权复用现有 `authenticate` + `isAdmin`；测试覆盖匿名 401、普通用户 403、不存在 404、请求体校验与分组计数。

## `0.1.1-alpha.4`（已发布 `provider/v0.1.1-alpha.4`）

- [x] 只读接入课堂社区 Gitea：`internal/gitea` 只读客户端（`GITEA_API_BASE` / `GITEA_TOKEN` / `GITEA_ORG`），仅 `GET /api/v1/user` 与 `/api/v1/orgs/{org}/repos`；机器账号 `qtcloud-learn-bot` 属 `quanttide-class` 的 `readers` 只读团队，PAT 仅三个 read scope。
- [x] `GET /admin/artifacts/gitea/health` 核对接入身份与仓库数；`POST /admin/artifacts/align-gitea` 按作品 id → 仓库名显式对照表写 `proposal_ref=quanttide-class/<repo>`（空值才写、已有值保留、幂等）；只读 Gitea。
- [x] `cmd/migrate gitea-refs` 读取组织仓库回填 `proposal_ref`（缺省演练，`-apply` 写回）；生产快照 16 条已回填，官方版 1 条未映射。
- [x] 单测覆盖只读客户端与迁移；文档更新 API 参考、作品托管开发指南、README 与 CHANGELOG；部署注入三个 Gitea 环境变量（token 走 GitHub secret）。

## `0.1.1-alpha.5`（标题级）

- `POST /admin/artifacts/check-links` + `internal/artifacthealth` 探测器：单请求超时 3–5 秒、并发 4–6、整体预算 ≤45 秒（FC 与网关均 60 秒）；相对 URL `/works/...` 跳过并标记 `unknown`；只记录 HTTP 外壳结果，不承诺浏览器可玩；批量写回，避免逐条整表覆盖。
- SSRF 防护：拒绝回环/链路本地/RFC1918 与重定向内网地址，HTTP transport/解析器可注入以便单测；探测不暴露匿名触发，返回本轮 alive/dead/unknown 计数。
- 进程内 `check_links_in_progress` 防重入（409），单实例部署约束内执行。

## `0.1.1-alpha.6`（标题级，作品可渲染合同）

- [ ] `LearnArtifact` 增可选 `content_kind`：`html` / `image` / `video` / `link`（空值兼容旧快照，lite 按 `link` 兜底）；进入公开投影，管理员可写，非法值 400 `invalid_content_kind`。
- [ ] `internal/gitea` 扩展只读源码能力：读仓库 tree（`GET /repos/{owner}/{repo}/git/trees/{ref}?recursive=1`）与 raw 文件；按 `proposal_ref` 找仓，排除 `README.md`/`SOURCE.txt`，入口识别 `index.html`/图片/视频。
- [ ] 管理员同步端点 `POST /admin/artifacts/{id}/sync-gitea`（批量 `POST /admin/artifacts/sync-gitea`）：从 Gitea 只读拉源码，写入作品静态 OSS/CDN（`works/<learner-slug>/<work-slug>/<version>/`），写 `hosted_url`/`content_kind`/`version`/`snapshot_at`；幂等；不在 FC 内逐文件流式代理、不重写作品源码。
- [ ] 固定 `hosted_url` 语义：可嵌入入口 URL（`html` 为入口页；`image`/`video` 为文件 URL；`version` 用于缓存破坏）；`archive` 可选接收 `content_kind`；公开投影含 `content_kind`。
- [ ] 数据补齐（运维动作，另发令）：先备份 → `migrate portfolio-slugs -apply`（补 17 条 `slug`/`link_status`/`source_url`）→ 新建/复用作品静态桶与 CDN → 对 16 仓执行 `sync-gitea` → `link_status` 由 alpha.5 巡检回写；出版 `hosted_url` 用 CDN URL。
- [ ] 前置（跨仓，见 rc.1）：API 网关登记 `GET /learners/{learnerSlug}/portfolios/{workSlug}` 及首轮管理端点；未登记时线上仍 `I404NF`。
- [ ] 文档与测试：API 参考、portfolio-hosting 补 content_kind/hosted_url/sync-gitea 合同；测试覆盖公开投影、非法值与同步幂等。

## `0.1.1-rc.1` / `0.1.1`（标题级）

- [ ] 网关路由登记（跨仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`，另开生产变更任务）：新增 4 条路由（portfolio 公开读、archive、check-links、health），并补现有遗漏的 3 条 `PATCH` 路由；检查 `check-links` 在 60 秒 `ServiceTimeout` 内完成。
- [ ] CI 发版 `provider/v0.1.1-rc.1` → 线上验收 → `provider/v0.1.1`（版本号由用户拍板，改 `internal/version/version.go` 与 CHANGELOG 同一轮）。
- [ ] 迁移顺序验收：先部署支持新字段的版本 → 备份 `artifact.json` → 无旧实例写入时执行 `portfolio-slugs -apply` → 回读并验证后续 PUT/PATCH/重启不丢新字段。
- [ ] 巡检调度器：cli（`v0.1.1`）或外部计划定时调用 `check-links`，否则“每日巡检/连续 3 次”验收无法完成。
- [ ] 破坏性项（移除 `url` 双写、slug 改必需主键、收紧匿名投影、不兼容 schema）另开 `v0.2.0` 任务，不进入 `0.1.x`。
- [ ] 备份/恢复演练：OSS 快照 + RDS（若 provider 后续用库）恢复一次。

## 明确不在自动任务内

- 生产 `terraform apply`、网关脚本真跑、打任何 `provider/*` tag、修改 RDS/OSS 真实数据（迁移 `-apply` 到生产需用户当轮授权）。
- 跨仓改动 `quanttide-platform` 网关、`quanttide-gitea`；`quanttide-learn-toolkit` 本阶段不改（如未来升入共享模型另开任务）。
