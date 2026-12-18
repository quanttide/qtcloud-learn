# 学习云 Provider (`qtcloud-learn-provider`)

量潮学习云的服务端。Go 编写。

领域模型对齐《量潮学习管理标准》（`docs/specification`）：核心模型 **Class**、**Enrollment**、**Learner**、**LearnArtifact**；旧 `Learner × Completion + Schedule + Task` 冻结，待旧接口下线后移除。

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
internal/store/      # 内存存储（BaseStore + 各实体 Store）与快照持久化（文件 / OSS）
internal/handler/    # HTTP handler（班级、报名、作品、旧冻结接口等）
internal/version/    # 版本信息
seeds/               # 学习档案清洗后的旧 Schedule / Task 种子数据（冻结）
```

## API

API 无版本前缀（`/api/v1` 一类前缀禁止），每个资源在根路径提供接口：

| 资源 | 方法与路径 | 权限 |
|------|------------|------|
| 班级 | `GET /classes`、`GET /classes/{id}` | 公开只读 |
| 班级 | `POST /classes`、`PUT /classes/{id}`、`DELETE /classes/{id}` | 管理员（身份云 `role=admin`） |
| 报名 | `POST /classes/{id}/enrollments` | 登录学员，报名自己（Bearer 的 `sub`） |
| 报名 | `GET /enrollments` | 登录学员看自己的；管理员可按 `class_id` 看名单与计数 |
| 报名 | `POST /admin/enrollments` | 管理员导入既有报名（迁移用，幂等，不受招生状态限制） |
| 学习者 | `/learners` | 公开读取（旧 CRUD 接口暂留） |
| 学生作品 | `GET /artifacts` | 公开只读；数据来自持久化存储，未导入时为空列表 |
| 完成记录 / 路径 / 任务 | `/completions`、`/schedules`、`/tasks` | 冻结旧接口，待下线 |

健康检查：`GET /healthz`。

### 鉴权

写接口在 provider 边界校验 qtcloud-auth token：通过身份云 `/userinfo` 核对（`QTCLOUD_LEARN_API_BASE_URL` 缺省 `https://api.quanttide.com`，派生 `/qtcloud-auth`）。管理员操作要求 `role=admin`；报名身份取自 `sub`；读接口保持公开。

### 存储

- Class / Learner / LearnArtifact / 旧模型：整份快照（`class.json`、`lea.json`、`artifact.json` 等）。
- Enrollment：一条记录一个对象（`enr/{class_id}/{learner_id}.json`），同一班级同一学员唯一，避免整份快照并发覆盖。

## 相关文档

- [CHANGELOG.md](CHANGELOG.md) — 变更记录
- [class-management.md](../docs/dev-guide/class-management.md) — 学习云承接班级与学习管理规划
