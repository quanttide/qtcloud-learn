# docs CHANGELOG

本文件记录 `docs` scope 的变更。文档内容随应用版本交付；文档站走自己的 `docs/*` tag 线，每次 tag 对应一次站点发布，条目按站点内容写。首版走预发布（alpha），稳定后转正式。应用版本事实见根 [STATUS.md](../STATUS.md)。

## [0.1.0-alpha.1] - 2026-12-30

### Added

- 文档站上线：`docs/` 按 qtclass 体例成站（介绍、用户指南、开发者指南、API 参考），配 `docs/myst.yml` 站点目录与 `docs/index.md` 入口页；推 `docs/*` tag 触发 `.github/workflows/deploy-docs.yml` 用 MyST 构建并发布到 <https://docs.learn.cloud.quanttide.com>（OSS 桶 `qtcloud-learn-docs`，IaC 见 `manifests/terraform/docs.tf`）
- 站内文档中指向仓根的相对链接改为绝对地址（仓库页 `https://github.com/quanttide/qtcloud-learn/blob/main/...`），站点内可点

## [Unreleased]

### Changed

- 2026-12-30：产品介绍按以学生为中心的教学平台重写，拆为 `intro/index.md`（定位与学员、班级、作业三篇索引）、`intro/learner.md`、`intro/class.md`、`intro/assignment.md`（`index.md` 补写为什么要学习云、与其他云的边界与四类使用者）；全库同步：班级是集体学习的载体、中心对象是学员在班级里的一次一次作业、学员可向本班分享学习进度（删除同班资源只读不可互改与唯一写入口的旧规则）、财务用语改教育用语（含「底账」「记账」，以及「对账」统一改为「核对」、「预算」改为「时限」）。
- 2026-12-30：docs 四分区按班级组织版重建。产品介绍改为班级工作空间定位；用户指南覆盖平台管理员、班级管理员、学员与访客；开发指南补目标架构与现行实现界线；班级工作空间、四端边界与作品托管三篇设计重写；API 参考清理旧权限措辞、补作业/提交/对账/例外索引，并把 `ClassAdminGrant` 与管理员补录列为规划中；删除旧学习档案与旧班级承接文档。
- 2026-12-30：`docs` 作为独立 scope 配齐 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`，根 README 与规划索引登记入口。
