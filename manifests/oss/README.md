# OSS 静态托管配置

`website-spa.xml` 是文档站桶（`qtcloud-learn-docs`）的 WebsiteConfiguration：

- 默认页 `index.html`
- 错误页 `404.html`（部署时由 `index.html` 复制而来）
- `ErrorDocument.HttpStatus = 200`：未命中路径回退到 `404.html` 时返回 HTTP 200，避免深链（如 `/intro/learner`、`/dev-guide/class-workspace`）被判定为 404

使用方：`deploy-docs.yml`，每次部署都会通过 `ossutil website --method put` 应用该配置。

手工应用：

```bash
ossutil website --method put oss://qtcloud-learn-docs manifests/oss/website-spa.xml
```
