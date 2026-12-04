# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-04

### Added

- 学员作品合集站首版（`src/lite`）：单页四张学员卡 + 作者药丸导航 + 作品网格，React + Vite + TypeScript + vitest + eslint；学员用代号，真名不入仓（署名口径未定）
- 部署清单：`.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 + CDN 刷新）与 `manifests/terraform/lite.tf`（站点桶、CDN 私有回源、根路径改写、强制 HTTPS、CNAME）
