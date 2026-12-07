# CHANGELOG

## [0.1.0-alpha.2] - 2026-12-07

### Changed

- 页眉说明改为「2026-12-04 作品研讨会，外加 12-07 前的创意课作品」

### Added

- 学员作品补创意课三件：学员 A 加「创意剪辑 · 从一句话到一款能玩的游戏」（进行中，改版已发、正在收读者反馈），学员 D 加「一款游戏是怎么做出来的（引导视频）」（已完成），新增学员 E 卡「漫画草稿 · 雨夜、聚餐与出差」（已完成）；页眉说明补上创意课作品。作品总数 10 → 13

## [0.1.0-alpha.1] - 2026-12-04

### Added

- 学员作品合集站首版（`src/lite`）：单页四张学员卡 + 作者药丸导航 + 作品网格，React + Vite + TypeScript + vitest + eslint；学员用代号，真名不入仓（署名口径未定）
- 部署清单：`.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 + CDN 刷新）与 `manifests/terraform/lite.tf`（站点桶、CDN 私有回源、根路径改写、强制 HTTPS、CNAME）
