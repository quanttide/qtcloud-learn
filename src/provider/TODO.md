# provider TODO（执行任务单）

> 版本策略（2026-12-28）：兼容增量（可选字段/新端点/巡检/迁移）走 `0.1.1-alpha.1` 起；破坏性收口统一留 `0.2.0`。

> 直接可派的任务，按预发布段分组。**当前只把 `0.1.1-alpha.1` 写成可勾选条目**；后续段留标题级，前一段验收后再细化。版本号未拍板前不改 `internal/version/version.go`、不打 tag；生产 `terraform apply` 与 CI 发版不在自动任务内。

## 当前基线

- 已发布 `provider/v0.1.0`（2026-12-22），`internal/version.Version = "0.1.0"`。
- 路由 24 条（`cmd/server/router.go`），测试文件 11 个；持久化 file/OSS 整表快照。
- 托管方案正本：`docs/dev-guide/portfolio-hosting.md`（第 5、7 节）。

---

## `0.1.1-alpha.1`：托管字段 + slug 只读端点 + 迁移（建议第一个可独立验收组）

> 一次只派这一组；做到 `go test ./...` 绿、本地冒烟通过即停，不与巡检/管理端点混在同一单。

- [ ] **契约落点决策落地**：确认托管字段放 provider view model 还是 toolkit；若进 toolkit，先在 `quanttide-learn-toolkit/packages/go` 加字段、发版并升级 `go.mod`（跨仓动作另开任务，本仓先按 provider 本地扩展类型推进并留 TODO 指向）。— 验收：`go build ./...` 通过，无三语言契约分叉未记录。
- [ ] 在作品模型/投影增加托管字段（ROADMAP 表中 10 个），JSON tag 与 `omitempty` 齐全；公开投影白名单只含安全 5 字段。— 位置：`internal/handler/artifact.go` 的 `artifactView`、`internal/domain/models.go`。— 验收：新增单元测试断言匿名输出不含 `check_detail/proposal_ref/publish_ref`。
- [ ] learner slug 映射：在 learner 存储/视图支持 `slug`（首期可用集中映射 `learnerSlug(id)`，5 人固定映射写在 `internal/.../slug.go` 并加测试）。— 验收：`lijiehan→learner-01-lijiehan`（以真实 seed/id 为准）等 5 条映射测试通过，未知 slug 返回错误。
- [ ] 新增 `GET /learners/{learnerSlug}/portfolios/{workSlug}`：解析学员 → 列作品 → 按 work slug 命中；注册路由 `cmd/server/router.go`。— 验收：handler 测试覆盖命中、学员不存在 404、作品不属于学员/不存在 404、匿名裁剪；`go test ./...` 绿。
- [ ] `cmd/migrate` 新增 `portfolio-slugs`：读现有作品，输出/写回建议 slug（含 `lianliankan-onet` 等）与初始 `link_status=unknown`；默认 dry-run，`-apply` 幂等。— 位置：`cmd/migrate/main.go`、`internal/migrate/portfolioslug.go` + `_test.go`。— 验收：对当前 OSS/JSON 快照副本跑两次 `-apply` 结果一致；迁移前备份命令写入 PR 说明。
- [ ] `docs/api-references/provider.md` 把该端点从「规划中」移入正式章节（仅在路由合入后），补错误码 `portfolio_not_found`/`artifact_slug_conflict`。

**迭代上限**：本組不实现 check-links 真实探测、不实现快照抓取、不改 terraform。若发现必须动 toolkit 发版，先交付不依赖该改动的 slug 映射+端点测试，toolkit 升级拆下一单。

## `0.1.1-alpha.2`（标题级，待 alpha.1 验收后细化）

- 作品 slug 唯一性守卫（同一 learner 下冲突返回 409 `artifact_slug_conflict`）与 PUT/PATCH 合并语义测试。
- 旧 `url` 与新 `source_url` 的兼容：写入双写/读时回退策略，迁移补 `source_url=url`。

## `0.1.1-beta.1`（标题级）

- [ ] `POST /admin/artifacts/check-links` + `internal/artifacthealth` 探测器（超时、并发上限、重定向、状态码、回写）。
- [ ] `GET /admin/artifacts/health` 分组台账。
- [ ] `POST /admin/artifacts/{id}/archive` 坐标登记。
- [ ] 管理员鉴权与审计；探测不跟随到内网地址（SSRF 防护：拒绝回环/链路本地/RFC1918，除非显式允许）。

## `0.1.1-rc.1` / `0.1.1`（标题级）

- [ ] 网关路由登记（跨仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`，另开生产变更任务）。
- [ ] CI 发版 `provider/v0.1.1-rc.1` → 线上验收 → `provider/v0.1.1`（号由用户拍板，改 `internal/version/version.go` 与 CHANGELOG 同一轮）。
- [ ] 破坏性项（移除 `url` 双写、slug 改必需主键、收紧匿名投影、不兼容 schema）另开 `v0.2.0` 任务，不进入 `0.1.x`。
- [ ] 备份/恢复演练：OSS 快照 + RDS（若 provider 后续用库）恢复一次。

## 明确不在自动任务内

- 生产 `terraform apply`、网关脚本真跑、打任何 `provider/*` tag、修改 RDS/OSS 真实数据（迁移 `-apply` 到生产需用户当轮授权）。
- 跨仓改动 `quanttide-learn-toolkit`、`quanttide-platform` 网关、`quanttide-gitea`。
