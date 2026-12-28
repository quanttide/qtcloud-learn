# 开发指南

量潮学习云（`qtcloud-learn`）的开发指引。面向在本仓做 provider / lite / studio / cli 开发与联调的工程师和 agent。

## 文档分区

| 分区 | 内容 | 入口 |
| :-- | :-- | :-- |
| 产品介绍 `docs/intro/` | 产品定位、解决的问题、产品构成、领域模型与边界 | [intro/index.md](../intro/index.md) |
| 用户指南 `docs/user-guide/` | 外部观众、学员、教师/运营三类角色的使用说明 | [user-guide/index.md](../user-guide/index.md) |
| 开发指南 `docs/dev-guide/` | 仓库结构、本地开发、档案/班级/Lite 边界、作品托管方案 | 本页 |
| API 参考 `docs/api-references/` | provider 当前已实现的 HTTP 接口契约与错误码 | [api-references/provider.md](../api-references/provider.md) |

## 仓库结构

```
src/
├── provider/  # 服务端（Go，HTTP API + 持久化 + cmd/migrate）
├── studio/    # 管理端（Flutter）
├── cli/       # 命令行工具（Rust，按路线图推进）
└── lite/      # 学习者公开档案站（React + Vite 静态站，部署到 lite.learn.cloud.quanttide.com）
scripts/
└── import-lite-learners.py  # seed 快照 → 学习云的幂等导入（默认 dry-run）
manifests/terraform/         # 学习云基础设施（含 lite 站点桶/CDN）
```

## 入门命令

| 子项目 | 技术栈 | 常用命令（目录以各子项目为准） |
|--------|--------|--------------------------------|
| provider | Go | `cd src/provider && go test ./...` / `go run ./cmd/server`；迁移 `go run ./cmd/migrate ...` |
| lite | React + Vite | `cd src/lite && npm ci && npm test && npm run build` |
| studio | Flutter | `cd src/studio && flutter analyze && flutter test` |
| cli | Rust | `cd src/cli && cargo test && cargo run -- --help` |

provider 本地运行可用 `DATA_DIR` 指向本地 JSON 持久化目录；`OSS_BUCKET` 非空时切换 OSS 整表快照后端。配置项见 [API 参考 · 运行与配置](../api-references/provider.md#运行与配置)。

## 开发时的事实源约定

- 领域模型以学习管理标准（域仓 `quanttide-learn/docs/specification/`）与 `quanttide-learn-toolkit` 为单一事实源；provider 用 type alias 对齐，不在本仓复制一套分叉模型。
- 匿名公开读按公开投影裁剪：学习者只下发 `id / name / badge / bio`，作品不下发 `artifact_refs`；`note`、`user_id` 仅管理员可见。
- `LearnArtifact.state` 是自由文案的管理状态，不是枚举、不是公开授权开关；公开授权走独立的发布控制（规划中的 `LearnerProfile`，见 Lite/Studio 边界文档）。
- 文档必须区分「已实现」与「规划中」：新增端点未合入路由前，只写在方案文档并标注未实现，不改进 API 参考的现行契约。

## 重点设计文档

- [作品托管与公开档案](portfolio-hosting.md) — **当前实验主线**：两级 URL（`/learners/<slug>/portfolios/<slug>`）、作品快照托管、provider 托管字段与外链巡检、CDN 深链 fallback、分步落地与验收。
- [Lite 与 Studio 职责划分](lite-studio-split.md) — 只读公开档案 vs 管理端；发布授权模型；迁移阶段与实施进展。
- [学习管理档案设计](learning-profile.md) — 轨迹 / 考核 / 产出 / 画像四区信息架构。
- [学习云承接班级与学习管理规划](class-management.md) — Class / Enrollment / Learner / LearnArtifact 模型与 qtclass 集成边界（状态：已完成承接）。

## 相关路线图

- provider 产品路线图：`GET https://api.quanttide.com/qtcloud-devops/repos/qtcloud-learn/scopes/root/plans`（devops 调度中心持有版本规划；以实际可用端点为准）
- 各 scope（`lite` / `provider` / `cli` / `studio`）详细计划在 qtcloud-devops 中按 `(repo, scope, version)` 查询。
