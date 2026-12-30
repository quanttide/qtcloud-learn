# 学习云 Provider（qtcloud-learn-provider）

量潮学习云的 Go 服务端，为 Studio、Lite、CLI 与授权读取方提供班级组织的领域、授权与数据服务。

业务规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，当前版本、部署与线上事实见 [STATUS.md](../../STATUS.md)；固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。

## 业务范围

- 班级、学籍（Enrollment，同时是班级成员身份）、学习者、作品与班级工作空间的权威数据。
- 班级管理员授权、作业、提交（学员本人提交与管理员补录）、学籍核对、例外与作品关联的内部管理契约。
- 学员本班的共享资源访问与公开作品投影；接口范围以 [provider API 参考](../../docs/api-references/provider.md) 与当前路由为准。
- 不做界面与交互（Studio / Lite / CLI 负责）；不做课程内容与课时（归课程云）；学习者与账号的对应关系由学习云自己保存（`Learner.user_id`），不提供账号绑定入口。

## 开发

```bash
go test ./...           # 单元与集成测试
go vet ./...            # 静态检查
go fmt ./...            # 格式化
go run ./cmd/server     # 本地启动，默认 :8080
```

本地契约与结构约定见 [开发指南](../../docs/dev-guide/index.md)。存储与数据迁移工具位于 `internal/store`、`cmd/migrate`；生产迁移和发布按 [CONTRIBUTING.md](../../CONTRIBUTING.md) 的发令与闸门执行。

## 目录

```
cmd/server/          # 服务入口与路由
cmd/migrate/         # 历史快照迁移与体检
internal/domain/     # 领域模型
internal/store/      # 集合存储与快照持久化
internal/handler/    # HTTP handler 与鉴权
internal/gitea/      # 作品内容的只读 Gitea 接入
internal/migrate/    # 迁移逻辑
internal/version/    # 版本信息
```

## 数据与接口

- 存储采用整表快照与按对象 persisted 的组合；同一批数据的并发写入约束见存储层实现。
- 接口无版本前缀；错误体统一为 `{"error":{"code","message"}}`，列出与字段约定见 [provider API 参考](../../docs/api-references/provider.md)。
- 公开读按投影裁剪内部字段；授权写接口以 qtcloud-auth token 的身份与角色为准。
