# manifests/terraform

## 环境与状态

| 环境 | `environment` | `base_domain` | 状态 key（桶 `quanttide-terraform-state`） | 独立桶名 |
| :-- | :-- | :-- | :-- | :-- |
| prod | `prod` | `quanttide.com` | `qtcloud-learn/terraform.tfstate` | `oss_data_bucket=qtcloud-learn-data`、`oss_lite_bucket=qtcloud-learn-lite`、`oss_docs_bucket=qtcloud-learn-docs`、`oss_studio_bucket=qtcloud-learn-studio` |
| staging | `staging` | `quanttidetech.com` | `qtcloud-learn/staging.tfstate` | `oss_data_bucket=qtcloud-learn-staging-data`、`oss_lite_bucket=qtcloud-learn-staging-lite`、`oss_docs_bucket=qtcloud-learn-staging-docs`、`oss_studio_bucket=qtcloud-learn-staging-studio` |

- 两份状态互不覆盖：prod 与 staging 用不同 `TF_STATE_KEY`；staging 只操作自己的状态文件与独立桶，不碰 prod 资源。
- 资源命名：FC 函数与 RAM 角色按 `app_name_prefix = <project>-<environment>` 区分（prod 为 `qtcloud-learn-prod`，staging 为 `qtcloud-learn-staging`）；CDN 域名与 DNS 根域由 `var.base_domain` 派生（`docs.learn.cloud.${var.base_domain}`、`lite.learn.cloud.${var.base_domain}`）；桶名由 `oss_data_bucket` / `oss_lite_bucket` / `oss_docs_bucket` / `oss_studio_bucket` 传入，staging 使用上表新桶名，不复用 prod 桶。
- prod 默认值保持不变（`environment=prod`、`base_domain=quanttide.com`、prod 桶名）；不重建已有 prod 资源。
- staging 初始化示例（只读 plan，不写状态）：
  ```bash
  terraform init -backend-config="bucket=quanttide-terraform-state" \
    -backend-config="key=qtcloud-learn/staging.tfstate" \
    -backend-config="region=cn-hangzhou"
  terraform plan \
    -var="environment=staging" -var="base_domain=quanttidetech.com" \
    -var="oss_data_bucket=qtcloud-learn-staging-data" \
    -var="oss_lite_bucket=qtcloud-learn-staging-lite" \
    -var="oss_docs_bucket=qtcloud-learn-staging-docs" \
    -var="oss_studio_bucket=qtcloud-learn-staging-studio" \
    -var="image=unused-by-plan" -var="oss_access_key_id=unused-by-plan" \
    -var="oss_access_key_secret=unused-by-plan" -var="jwt_public_key=unused-by-plan"
  ```
- 前端 static 站点的 staging 回读域名为 `docs.learn.cloud.quanttidetech.com` / `lite.learn.cloud.quanttidetech.com` / `studio.learn.cloud.quanttidetech.com`；后端 provider 的 staging 网关域名为 `api.quanttidetech.com`（网关域名登记不在本目录）。
