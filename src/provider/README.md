# 学习云 Provider (`qtcloud-learn-provider`)

量潮学习云的服务端。Go 编写。

领域模型对齐《量潮学习管理标准》（`docs/specification`）：核心模型 **Class**、**Enrollment**、**Learner**、**LearnArtifact**。旧的 `Completion` / `Schedule` / `Task` 接口已下线。

## 开发

```bash
# 运行测试
go test ./...

# 启动服务（默认 :8080）
go run ./cmd/server
```

## 目录

```
cmd/server/          # 服务入口与路由（资源 CRUD、两级作品档案与 /healthz）
internal/domain/     # 领域模型（Class / Enrollment 等 toolkit alias；Learner / LearnArtifact 为 provider 本地扩展字段）
internal/store/      # 仓储（core repo.Collection + 快照存储适配器）与快照持久化（文件 / OSS）
internal/handler/    # HTTP handler（班级、报名、学习者、作品、两级作品档案等）
internal/version/    # 版本信息
```

## API

API 无版本前缀（`/api/v1` 一类前缀禁止），每个资源在根路径提供接口：

| 资源 | 方法与路径 | 权限与约束 |
|------|------------|------|
| 班级 | `GET /classes`、`GET /classes/{id}` | 公开只读 |
| 班级 | `POST /classes`、`PUT /classes/{id}`、`PATCH /classes/{id}`、`DELETE /classes/{id}` | 管理员（身份云 `role=admin`）；存在报名或作品引用时拒绝删除（409） |
| 报名 | `POST /classes/{id}/enrollments` | 登录学员，报名自己（Bearer 的 `sub`） |
| 报名 | `GET /enrollments` | 登录学员看自己的；管理员可按 `class_id` 看名单与计数 |
| 报名 | `POST /admin/enrollments` | 管理员导入既有报名（`class_id` + `user_id` 或 `learner_id`，迁移用，幂等，不受招生状态限制） |
| 课时完成度 | `POST /enrollments/{enrollmentId}/progress` | 仅报名本人（Bearer 的 `sub`）；body `{"lesson_slug":"…","status":"done"}`，`status` 缺省 `done`、传 `undo` 撤销完成，幂等 |
| 课时完成度 | `GET /enrollments/{enrollmentId}/progress` | 仅报名本人；返回 `{"enrollment_id":"…","lessons":[…]}`，按写入先后排序 |
| 学习者 | `GET /learners`、`GET /learners/{id}` | 公开只读（按 id 排序）；匿名按公开投影裁剪（`id`/`name`/`badge`/`bio`/`slug`；`slug` 为空时省略），管理员全量，响应带 `Vary: Authorization` |
| 学习者 | `POST /learners`、`PUT /learners/{id}`、`PATCH /learners/{id}`、`DELETE /learners/{id}` | 管理员（支持显式 id，导入幂等）；`user_id`、`slug`（含存量 `learner-<序号>-<slug>` 派生）非空时唯一，冲突分别 409 `learner_user_id_conflict` / `learner_slug_conflict`；`slug` 格式非法 400 `invalid_slug`（小写字母/数字/连字符）；有报名或作品引用时拒绝删除（409） |
| 学生作品 | `GET /artifacts`、`GET /artifacts/{id}` | 公开只读；支持 `learner_id` / `class_id` / `assignment_id` / `class_name` 筛选；匿名投影保留既有公开字段并含 `slug`/`hosted_url`/`snapshot_at`/`version`/`link_status`/`last_checked_at`，不含 `artifact_refs`/`source_url`/`check_detail`/`proposal_ref`/`publish_ref` |
| 学生作品 | `GET /learners/{learnerSlug}/portfolios/{workSlug}` | 公开只读：按学员公开 slug 与作品公开 slug 返回作品档案；未知 learner 404 `learner_not_found`，作品不存在或不属于该学员 404 `portfolio_not_found`；匿名公开投影、管理员全量，响应带 `Vary: Authorization` |
| 学生作品 | `GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}` | 公开内容：按请求从 Gitea 的 `proposal_ref` 仓读取 raw 文件返回正确 Content-Type（默认 `entry_path`/`index.html`）；不落静态存储，拒绝 `README.md`/`SOURCE.txt` 与 `..` 路径 |
| 学生作品 | `POST /artifacts`、`PUT /artifacts/{id}`、`PATCH /artifacts/{id}`、`DELETE /artifacts/{id}` | 管理员；校验学习者与班级存在；`artifact_refs` 去重并拒绝空元素；`slug` 格式非法 400 `invalid_slug`，同一 `learner_id` 下冲突 409 `artifact_slug_conflict`；`source_url` 为空时复制 `url`；托管字段（`slug`/`hosted_url`/`source_url`/`snapshot_at`/`version`/`link_status`/`last_checked_at`/`check_detail`/`proposal_ref`/`publish_ref`）可选读写 |
| 作品托管 | `POST /admin/artifacts/{id}/archive` | 管理员登记快照坐标：`hosted_url` 必填、`version` 可选（省略保留原值）、`snapshot_at` 服务端写入；不抓取快照、不改 `link_status`；非法/缺字段 400，作品不存在 404 |
| 作品托管 | `GET /admin/artifacts/health` | 管理员托管台账：`total` 与 `dead` / `unfixed` / `no_proposal` 分组（全量作品与计数，按 id 升序）；匿名 401，非管理员 403 |
| 作品托管 | `POST /admin/artifacts/check-links` | 管理员触发外链 HTTP 外壳探测（可传 `ids` 限定）；回写 `link_status/last_checked_at/check_detail` 并返回 `{total,alive,dead,unknown}`；防重入 409 |
| 作品托管 | `POST /admin/artifacts/check-content` | 管理员巡检仓内作品依赖完整性（入口 + HTML/JS/CSS 相对依赖，对照 Gitea 文件树）；回写可选 `content_check`（不进匿名投影），返回 `{total,ok,missing_entry,missing_dependency,unreadable,skipped,items?}`；防重入 409 |
| 作品对齐 | `GET /admin/artifacts/gitea/health` | 管理员核对只读 Gitea 接入：组织仓库可读性、凭据身份与仓库数；未配置 503 `gitea_not_configured`，Gitea 不可访问 502 `gitea_unavailable` |
| 作品对齐 | `POST /admin/artifacts/align-gitea` | 管理员按作品 id → 仓库名显式对照表把空 `proposal_ref` 写为 `quanttide-class/<repo>`；已有非空值保留、幂等；只读 Gitea、不改远端 |

健康检查：`GET /healthz` 存活。

错误响应统一为 `{"error":{"code","message"}}`：`code` 是稳定机器标识，`message` 供人阅读；状态冲突信息在 `message` 中给出。

### 鉴权

写接口在 provider 边界校验 qtcloud-auth token：通过身份云 `/userinfo` 核对（`QTCLOUD_LEARN_API_BASE_URL` 缺省 `https://api.quanttide.com`，派生 `/qtcloud-auth`）。管理员操作要求 `role=admin`；报名身份取自 `sub`；读接口公开，其中学习者与学生作品的匿名读按公开投影裁剪，管理员身份读取全量，公开读遇到无效凭据按匿名处理。

### 存储

- 仓储基于 `quanttide-core-toolkit` 的 `repo.Collection`。
- Class / Learner / LearnArtifact：整份快照（`class.json`、`lea.json`、`artifact.json`，保持旧 `{"data","seq"}` 格式）。
- Enrollment：一条记录一个对象（`enr/{class_id}/{learner_id}.json`），同一班级同一学员唯一，避免整份快照并发覆盖。
- Progress：课时完成度整份快照（`progress.json`），键含报名标识 + 课时 slug，撤销完成即删除该条记录。

持久化按单实例部署设计：快照表是进程内缓存、整表覆盖写，报名仅在启动时加载一次，多实例之间不共享实时状态，不要以多实例同时读写同一批数据。

### 数据迁移

存量快照的模型迁移与体检由 `cmd/migrate` 完成，读写后端与 provider 同源（`OSS_BUCKET` 或 `DATA_DIR`）：

```bash
# 把单值 artifact_ref 迁移为 artifact_refs 列表（缺省演练，-apply 写回）
go run ./cmd/migrate artifact-refs
go run ./cmd/migrate -apply artifact-refs

# 为存量作品补公开 slug（17 件对照表）、初始 link_status=unknown 与 source_url=url 镜像（缺省演练，-apply 写回）
go run ./cmd/migrate portfolio-slugs
go run ./cmd/migrate portfolio-slugs -apply   # 等价于 migrate -apply portfolio-slugs

# 体检学习者 user_id 重复映射，存在重复时退出码 1
go run ./cmd/migrate user-ids

# 读取 Gitea 组织仓库（GITEA_API_BASE/GITEA_TOKEN/GITEA_ORG）并把作品 proposal_ref 对齐为 quanttide-class/<repo>（缺省演练，-apply 写回）
go run ./cmd/migrate gitea-refs
go run ./cmd/migrate gitea-refs -apply

# 读取 Gitea 仓库树并回填 content_kind/entry_path/hosted_url（需 CONTENT_BASE_URL；缺省演练，-apply 写回）
CONTENT_BASE_URL=https://<provider-host> go run ./cmd/migrate content-refs
CONTENT_BASE_URL=https://<provider-host> go run ./cmd/migrate content-refs -apply
```

报名标识 `enrollmentId` 为 `{class_id}:{learner_id}`，由报名接口（`POST /classes/{id}/enrollments`、`GET /enrollments`）在报名对象的 `id` 字段返回。

## 相关文档

- [CHANGELOG.md](CHANGELOG.md) — 变更记录
- [class-management.md](../docs/dev-guide/class-management.md) — 学习云承接班级与学习管理规划
