# provider ROADMAP

qtcloud-learn 服务端（`src/provider/`，Go）。当前版本 `0.1.0`（tag `provider/v0.1.0`，2026-12-22 契约冻结）：Class / Enrollment / Learner / LearnArtifact 四实体根路径 REST、Bearer 鉴权与管理员校验、匿名公开投影、JSON/OSS 整表快照持久化、`cmd/migrate` 迁移体检。下一版 `v0.1.1` 以**向后兼容增量**增加**学生作品托管与健康台账**（破坏性收口留 `v0.2.0`）：slug 寻址 → 快照坐标 → 外链巡检 → 管理台账，调用链为 `lite 作品页 → GET /learners/{l}/portfolios/{w}` 与 `教师/运营 → /admin/artifacts/*`。接口与模块见 [API 参考](../../docs/api-references/provider.md)，方案正本见 [作品托管与公开档案](../../docs/dev-guide/portfolio-hosting.md)。

## v0.1.1：作品托管坐标、两级档案端点与外链健康（兼容增量）

这一版不改变四实体主契约，在 `LearnArtifact` 管理模型上以**增量可选字段**承载托管信息，并新增按两级 slug 的公开读与管理员巡检/台账端点；旧 `/artifacts`、`/artifacts/{id}` 与 `url` 必填契约保持不变，现有 JSON/OSS 快照零值兼容。

### 做

| 项 | 对应位置 | 验收 |
| :-- | :-- | :-- |
| 托管字段：`slug/hosted_url/source_url/snapshot_at/version/link_status/last_checked_at/check_detail/proposal_ref/publish_ref` | `internal/domain/models.go`（或 toolkit alias）、`internal/handler/artifact.go` 投影 | 旧快照无字段可正常加载；匿名投影仅含 `slug/hosted_url/snapshot_at/version/link_status`，不含 `check_detail/proposal_ref` 等管理字段 |
| 学员 slug ↔ learner id 映射 | `internal/store/learner.go`、新增 slug 解析 | 公开端点接受 `lijiehan` 等 URL slug；内部 id（`learner-01-*`/`lea-N`）不暴露为 URL；未知 slug 返回 404 `learner_not_found` |
| `GET /learners/{learnerSlug}/portfolios/{workSlug}` | `cmd/server/router.go`、新增 `internal/handler/portfolio.go` | 命中返回作品档案投影；作品 slug 不存在或不属于该学员返回 404 `portfolio_not_found`；带管理员 token 返回全量 |
| `POST /admin/artifacts/{id}/archive` | `internal/handler/artifact.go` | 管理员登记/触发快照坐标（本期可先落 `hosted_url/snapshot_at/version`，实际抓取可后置）；非管理员 403 `admin_required`；作品不存在 404 |
| `POST /admin/artifacts/check-links` | 新增 `internal/artifacthealth`（探测）+ handler | 对全部（或请求指定 id 的）`source_url/url` 并发探测，超时与并发上限可配；回写 `link_status/last_checked_at/check_detail`；返回本轮 alive/dead/unknown 计数；需管理员 |
| `GET /admin/artifacts/health` | 新增 handler | 返回死链、未固化（`hosted_url` 空）、未接提案（`proposal_ref` 空）分组清单与计数；需管理员，匿名 401/403 |
| 迁移子命令 `portfolio-slugs`（或扩展 `migrate`） | `cmd/migrate/main.go`、`internal/migrate/portfolioslug.go` | 默认 dry-run 打印 17 件作品的 slug 建议与初始 `link_status`；`-apply` 幂等写回，重复运行不产生重复/不覆盖人工修订的 slug |
| 路由与网关登记材料 | `cmd/server/router.go` 路由表、`docs/api-references/provider.md` | 新端点在文档「正式章节」与代码一致；需要公网网关的条目整理成给范畴仓 `api-gateway/deploy.sh` 的变更说明（跨仓生产变更另发令） |

### 不做

- 不在 provider 实现 Gitea 提案/评审/发布状态机——只存 `proposal_ref` / `publish_ref` 字符串坐标。
- 不做服务端抓取并托管 HTML 快照文件本身（第一阶段快照由 lite `public/works/` 或 OSS 承载）；`archive` 先做坐标登记，服务端镜像抓取列为后续。
- 不引入多实例共享写/分布式锁：持久化仍是单实例整表快照，巡检任务避免多副本并发写。
- 不改变 `state` 自由文案语义，不把 `link_status` 与 `state` 或发布授权（`LearnerProfile`）合并。
- 不删旧 `/artifacts` 端点，不改 Class/Enrollment/Progress 既有字段与状态码。

### 约束

- 错误沿用 `{"error":{"code","message"}}` 与既有 HTTP 状态档位；新错误码用稳定 snake_case（`portfolio_not_found`、`artifact_slug_conflict`、`check_links_in_progress` 等），写入 API 参考。
- 鉴权沿用 `internal/handler/auth.go` 的 Bearer + 身份云 `/userinfo`、`role=admin` 判定；公开读无效凭据按匿名处理并带 `Vary: Authorization`。
- 持久化兼容：新字段全部 `omitempty`/零值；OSS/JSON 快照整表覆盖写的现状不变；迁移前备份 state/快照。
- 版本节奏（2026-12-28 拍板）：本版全部为可选字段与新增端点，属兼容增量，走 `provider/v0.1.1-alpha.N`（契约+迁移+只读）→ `beta.1`（管理动作+巡检）→ `rc.1` → 正式 `v0.1.1`；范围过大可顺延 `v0.1.2`，不跳 minor。**版本号与 tag 由用户拍板**，发布轮才改 `internal/version/version.go`。删除双写、收紧投影、slug 改必需主键等破坏性动作不在本版，统一积压到 `v0.2.0`（见文末）。
- 若 slug 字段决定进 `quanttide-learn-toolkit`，必须先改 toolkit 三语言模型并发版，再升级 `go.mod`，不得在 provider 单独分叉共享模型。

## 验证

```bash
cd src/provider
gofmt -l ./...                 # 无输出
go vet ./...
go test ./...                  # 含新增 portfolio/health/migrate 测试
go run ./cmd/migrate portfolio-slugs            # dry-run
go run ./cmd/migrate portfolio-slugs -apply     # 显式授权后
```

本地冒烟（`DATA_DIR=/tmp/qtlearn-dev go run ./cmd/server`）：

- `curl localhost:8080/healthz` → `ok`；
- 导入种子后 `GET /learners/lijiehan/portfolios/lianliankan-onet` 返回 200 与安全投影；未知 slug 为 404；
- 无 token `POST /admin/artifacts/check-links` → 401/403；带管理员 token 返回计数并可在 `GET /artifacts` 看到回写的 `link_status`。

线上验收（`provider/v0.1.1-rc.1` 经 CI 部署、网关路由登记后）：

- `https://api.quanttide.com/qtcloud-learn/learners/lijiehan/portfolios/lianliankan-onet` 经网关 200（若该路径需网关新增逐条路由，未登记前会空体 404，属跨仓待办）；
- 一次真实 `check-links` 能把已知死链（原 `a0d8cbf...workbuddy.host` 复刻版）标为 `dead`，其余误报可解释。

## v0.2.0 破坏性变更边界（本版不做）

- 移除旧 `url` 与新 `source_url` 的双写/回退兼容层，收口字段语义。
- slug 从可选映射收紧为作品必需公开主键，改变 `/artifacts/{id}` 按内部 id 寻址的旧行为。
- 收紧匿名公开投影，移除当前仍下发的字段；不兼容的持久化 schema 升级且无自动迁移。

> 以上任一项启动前需用户确认并发 `v0.2.0`；新增可选字段、端点、巡检与迁移均在 `v0.1.x`。
