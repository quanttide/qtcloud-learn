# CHANGELOG

## [Unreleased]

### Added

- 成果仓库页（只读）：展示学生作品，支持按班级与学员筛选
- `LearnArtifact` 模型与 `AdminApi.fetchArtifacts`，请求 `GET /artifacts`

### Changed

- 后台 API 对齐学习云 provider：`GET /learners` 与 `GET /artifacts`，去掉 `/api` 前缀与 `/api/v1` 注释；响应按数组解析
- 后台菜单由概览 / 学员 / 立项改为概览 / 学员 / 成果；概览统计改为学员数 / 作品数 / 有作品学员
- 后台 `Learner` 模型对齐学习云字段（`id` / `user_id` / `name` / `badge` / `note`），学员表列改为学员 / 标识 / 计数 / 备注
- 移除无后端支撑的立项页与 `Application` 模型

### Removed

- 移除 LMS 后台「训练营」页及 Schedule / Task 相关 API 与模型（学习云旧接口已下线）

## [0.1.1] - 2026-08-17

### Changed

- LMS 后台网页标题更新（`web/index.html`）

## [0.1.0] - 2026-08-16

### Added

- LMS 管理后台首发（对应 tag `studio/v0.1.0`）：概览 / 学员 / 进度 / 立项 四页
- 独立入口 `lib/main_admin.dart`，与学员端（`main.dart`）分离部署，前后台各构建一个 HTML
- 学员管理（进度 / 立项）与立项管理（组队 / 删除 / 历史），对齐赵原型
- 部署 workflow：`studio/*` tag → Flutter Web 构建（`--target=lib/main_admin.dart`）→ OSS 桶（qtcloud-learn-studio）→ CDN（learn.cloud.quanttide.com）
