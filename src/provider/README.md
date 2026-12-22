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
cmd/server/          # 服务入口与路由（资源 CRUD 与 /healthz）
internal/domain/     # 领域模型 type alias（Class / Enrollment / Learner / LearnArtifact 等）
internal/store/      # 仓储（core repo.Collection + 快照存储适配器）与快照持久化（文件 / OSS）
internal/handler/    # HTTP handler（班级、报名、作品、旧冻结接口等）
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
| 学习者 | `GET /learners`、`GET /learners/{id}` | 公开只读（按 id 排序）；匿名按公开投影裁剪（`id`/`name`/`badge`/`bio`），管理员全量，响应带 `Vary: Authorization` |
| 学习者 | `POST /learners`、`PUT /learners/{id}`、`PATCH /learners/{id}`、`DELETE /learners/{id}` | 管理员（支持显式 id，导入幂等）；`user_id` 非空时唯一，冲突 409；有报名或作品引用时拒绝删除（409） |
| 学生作品 | `GET /artifacts`、`GET /artifacts/{id}` | 公开只读；支持 `learner_id` / `class_id` / `class_name` 筛选；匿名不含 `artifact_refs` |
| 学生作品 | `POST /artifacts`、`PUT /artifacts/{id}`、`PATCH /artifacts/{id}`、`DELETE /artifacts/{id}` | 管理员；校验学习者与班级存在；`artifact_refs` 去重并拒绝空元素 |

健康检查：`GET /healthz` 存活；`GET /readyz` 就绪（检查快照后端可读，纯内存模式恒就绪）。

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

# 体检学习者 user_id 重复映射，存在重复时退出码 1
go run ./cmd/migrate user-ids
```

报名标识 `enrollmentId` 为 `{class_id}:{learner_id}`，由报名接口（`POST /classes/{id}/enrollments`、`GET /enrollments`）在报名对象的 `id` 字段返回。

## 相关文档

- [CHANGELOG.md](CHANGELOG.md) — 变更记录
- [class-management.md](../docs/dev-guide/class-management.md) — 学习云承接班级与学习管理规划
