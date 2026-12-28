# provider ROADMAP

qtcloud-learn 服务端（`src/provider/`，Go）。当前版本 `0.1.0`（tag `provider/v0.1.0`，2026-12-22 契约冻结）：Class / Enrollment / Learner / LearnArtifact 四实体根路径 REST、Bearer 鉴权与管理员校验、匿名公开投影、JSON/OSS 整表快照持久化、`cmd/migrate` 迁移体检。下一版 `v0.1.1` 以**向后兼容增量**增加**学生作品托管与健康台账**（破坏性收口留 `v0.2.0`）：slug 寻址 → 快照坐标 → 外链巡检 → 管理台账，调用链为 `lite 作品页 → GET /learners/{l}/portfolios/{w}` 与 `教师/运营 → /admin/artifacts/*`。接口与模块见 [API 参考](../../docs/api-references/provider.md)，方案正本见 [作品托管与公开档案](../../docs/dev-guide/portfolio-hosting.md)。

## 已拍板口径（2026-12-28）

- **模型落点**：托管字段与 learner slug 作为 **provider 本地扩展模型** 落在 `internal/domain`，保留 toolkit 核心字段并用测试锁定字段集；本版不改 `quanttide-learn-toolkit` 三语言契约，若 `0.2.0` 需要跨端共享再评估升入 toolkit。
- **slug 来源**：学员 slug 采用可选 `Learner.slug`，存量 `learner-<序号>-<slug>` 由 `EffectiveSlug` 派生兼容，公开 `/learners` 投影返回 `slug`；作品 slug 由 provider 维护 17 件作品的显式对照表（`portfolio-slugs` 迁移），不从中文标题自动生成，`slug` 进入公开投影供 lite 消费。
- **公开投影**：匿名保留现有作品公开字段并增加 `slug/hosted_url/snapshot_at/version/link_status/last_checked_at`；`source_url/check_detail/proposal_ref/publish_ref/artifact_refs` 仅管理员或内部可见（`proposal_ref/publish_ref` 公开链接留后续版本）。
- **`url` 与 `source_url`**：`0.1.1` 继续保留 `url` 必填与现有契约；`source_url` 为空时写入/迁移复制 `url`，读与巡检缺省回退 `url`（alpha.2 已实现），移除 `url` 的收口留 `0.2.0`。
- **slug 校验**：作品 slug 按同一 `learner_id` 唯一（409 `artifact_slug_conflict`），learner 与作品 slug 均做小写字母/数字/连字符格式校验（400 `invalid_slug`），alpha.2 已实现。
- **巡检边界**：FC 与 API 网关均为 60 秒超时，`check-links` 按单请求超时 3–5 秒、并发 4–6、整体预算 ≤45 秒设计；相对 URL（`/works/...`）跳过并标记 `unknown`；SSRF 防护拒绝回环/链路本地/RFC1918 并覆盖重定向；进程内 `check_links_in_progress` 防重入，批量写回；provider 不内置调度器，每日巡检由 cli/外部计划触发。

## v0.1.1：作品托管坐标、两级档案端点与外链健康（兼容增量）

这一版不改变四实体主契约，在 `LearnArtifact` 管理模型上以**增量可选字段**承载托管信息，并新增按两级 slug 的公开读与管理员巡检/台账端点；旧 `/artifacts`、`/artifacts/{id}` 与 `url` 必填契约保持不变，现有 JSON/OSS 快照零值兼容。

### 做

| 项 | 对应位置 | 验收 |
| :-- | :-- | :-- |
| 托管字段：`slug/hosted_url/source_url/snapshot_at/version/link_status/last_checked_at/check_detail/proposal_ref/publish_ref` | `internal/domain/models.go`（provider 本地扩展类型 + 字段集对照测试）、`internal/handler/artifact.go` 投影 | 旧快照无字段可正常加载；匿名投影保留既有公开作品字段并增加 `slug/hosted_url/snapshot_at/version/link_status/last_checked_at`，不含 `source_url/artifact_refs/check_detail/proposal_ref/publish_ref` |
| 学员 slug：`Learner.slug` + 存量派生 + 唯一性 | `internal/domain/slug.go`、`internal/store/learner.go`、`internal/handler/learner.go` | 公开端点接受 `lijiehan` 等 URL slug；存量 `learner-01-lijiehan` 派生 `lijiehan`，内部 id 不暴露为 URL；未知 slug 返回 404 `learner_not_found`；显式 slug 冲突 409 `learner_slug_conflict`；公开 `/learners` 返回 `slug` |
| `GET /learners/{learnerSlug}/portfolios/{workSlug}` | `cmd/server/router.go`、`internal/handler/portfolio.go` | 命中返回作品档案公开投影；作品 slug 不存在或不属于该学员返回 404 `portfolio_not_found`；带管理员 token 返回全量；响应带 `Vary: Authorization` |
| `POST /admin/artifacts/{id}/archive` | `internal/handler/artifact.go` | 管理员登记快照坐标（请求体至少 `hosted_url`，`version` 可选，`snapshot_at` 由服务端写入；本期不抓取快照）；非管理员 403 `admin_required`；作品不存在 404 |
| `POST /admin/artifacts/check-links` | 新增 `internal/artifacthealth`（探测）+ handler | 对全部（或请求指定 id 的）`source_url`（缺省回退 `url`）并发探测；单请求超时、并发、整体预算可配且在 60 秒内；相对 URL 跳过并标 `unknown`；回写 `link_status/last_checked_at/check_detail`；返回本轮 alive/dead/unknown 计数；需管理员；进程内防重入返回 409 `check_links_in_progress` |
| `GET /admin/artifacts/health` | 新增 handler | 返回死链、未固化（`hosted_url` 空）、未接提案（`proposal_ref` 空）分组清单与计数；需管理员，匿名 401/403 |
| 迁移子命令 `portfolio-slugs` | `cmd/migrate/main.go`、`internal/migrate/portfolioslug.go` | 默认 dry-run 打印 17 件作品的 slug 建议、初始 `link_status=unknown` 与 `source_url=url` 镜像；`-apply` 幂等写回，已有非空值不覆盖；`-apply` 可写在子命令前后；迁移前备份，且先部署支持新字段的 provider 版本后再迁移 |
| 路由与网关登记材料 | `cmd/server/router.go` 路由表、`docs/api-references/provider.md` | 新端点在文档「正式章节」与代码一致；给范畴仓 `api-gateway/deploy.sh` 的变更条目含 4 条新路由，并补现有遗漏的 3 条 `PATCH` 路由（跨仓生产变更另发令） |
| 作品可渲染合同（alpha.6）：`content_kind`（html/image/video/link）、`hosted_url` 与公开内容端点（请求时从 Gitea 读取 raw 文件返回，不落静态存储） | `internal/domain/models.go`、`internal/handler/artifact.go`、`internal/gitea`、docs | 公开投影含 `content_kind`/`hosted_url`；内容端点 404/路径穿越/Content-Type 测试；不复制快照 |

### 不做

- 不在 provider 实现 Gitea 提案/评审/发布状态机——只存 `proposal_ref` / `publish_ref` 字符串坐标。
- 不重写/不执行作品源码，也不把作品当静态资源预复制：作品是网站数据，`alpha.6` 起 provider 按请求从 Gitea 读取 raw 文件并返回，不在函数盘、OSS 或 CDN 另存快照。
- 不引入多实例共享写/分布式锁：持久化仍是单实例整表快照，巡检任务避免多副本并发写。
- 不改变 `state` 自由文案语义，不把 `link_status` 与 `state` 或发布授权（`LearnerProfile`）合并。
- 不删旧 `/artifacts` 端点，不改 Class/Enrollment/Progress 既有字段与状态码。

### 约束

- 错误沿用 `{"error":{"code","message"}}` 与既有 HTTP 状态档位；新错误码用稳定 snake_case（`portfolio_not_found`、`learner_slug_conflict`、`artifact_slug_conflict`、`invalid_slug`、`check_links_in_progress` 等），写入 API 参考。
- 鉴权沿用 `internal/handler/auth.go` 的 Bearer + 身份云 `/userinfo`、`role=admin` 判定；公开读无效凭据按匿名处理并带 `Vary: Authorization`。
- 持久化兼容：新字段全部 `omitempty`/零值；OSS/JSON 快照整表覆盖写的现状不变；迁移前备份 `artifact.json`。
- 版本节奏（2026-12-28 拍板，当晚改为 beta 起点）：alpha 序列已发到 **`v0.1.1-alpha.10` 并终止**（alpha.1 模型+slug+只读端点+迁移 … alpha.6 可渲染合同、alpha.9 CORS、alpha.10 5xx 重试，详见 CHANGELOG）；未完成功能不再续 alpha，统一编入 **`v0.1.1-beta.1`（公开 `GET /portfolios` + 档案学员身份 + 全公开读 CORS）→ `beta.2`（仓内依赖巡检）→ `beta.3`（内容流式/Range/ETag）→ `rc.1` → 正式 `0.1.1`**，执行细单见 [TODO.md](TODO.md)；范围过大可顺延 `0.1.2`，不跳 minor。beta 批次完成即默认发 beta tag 并回读；**`rc.1`/正式号与 tag、网关生产变更仍由用户发令**，发布轮才改 `internal/version/version.go`。删除双写、收紧投影、slug 改必需主键等破坏性动作不在本版，统一积压到 `v0.2.0`（见文末）。
- `cmd/migrate` 子命令各自解析参数，支持 `migrate -apply portfolio-slugs` 与 `migrate portfolio-slugs -apply` 两种写法；迁移必须在支持新字段的 provider 部署后、备份后、无旧实例写入时执行。

## 验证

```bash
cd src/provider
gofmt -l ./...                 # 无输出
go vet ./...
go test ./...                  # 含 portfolio / migrate / slug 测试
go run ./cmd/migrate portfolio-slugs            # dry-run
go run ./cmd/migrate portfolio-slugs -apply     # 显式授权后；写回前备份 artifact.json
```

本地冒烟（`DATA_DIR=/tmp/qtlearn-dev go run ./cmd/server`）：

- `curl localhost:8080/healthz` → `ok`；
- 导入种子并执行 `portfolio-slugs -apply` 后，`GET /learners/lijiehan/portfolios/lianliankan-onet` 返回 200 与安全投影；未知 learner/work slug 为 404；
- 无 token 访问 `GET /admin/artifacts/health` 或 `POST /admin/artifacts/check-links` → 401/403；带管理员 token 返回台账/计数并可在 `GET /artifacts` 看到回写的 `link_status`（beta 段实现后验收）。

线上验收（`provider/v0.1.1-rc.1` 经 CI 部署、网关路由登记后）：

- `https://api.quanttide.com/qtcloud-learn/learners/lijiehan/portfolios/lianliankan-onet` 经网关 200（若该路径需网关新增逐条路由，未登记前会空体 404，属跨仓待办）；
- 迁移后新字段在后续 PUT/PATCH 与重启后保留；旧 `/learners` 与 `/artifacts` 公开投影无 `note`/`user_id`/管理字段泄漏；
- 一次真实 `check-links` 能把已知死链（原 `a0d8cbf...workbuddy.host` 复刻版）标为 `dead`，其余误报可解释（alpha.5 实现后验收）。

## v0.2.0 破坏性变更边界（本版不做）

- 移除旧 `url` 与新 `source_url` 的双写/回退兼容层，收口字段语义。
- slug 从可选映射收紧为作品必需公开主键，改变 `/artifacts/{id}` 按内部 id 寻址的旧行为。
- 收紧匿名公开投影，移除当前仍下发的字段；不兼容的持久化 schema 升级且无自动迁移。
- 若托管字段需成为跨端共享契约，再评估升入 `quanttide-learn-toolkit` 三语言模型（并同步发版）。

> 以上任一项启动前需用户确认并发 `v0.2.0`；新增可选字段、端点、巡检与迁移均在 `v0.1.x`。
