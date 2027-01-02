variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-learn"
}

variable "environment" {
  description = "环境：prod / staging（命名前缀用 app_name_prefix = project-environment）"
  type        = string
  default     = "prod"
}

variable "base_domain" {
  description = "服务域名根域：prod 默认 quanttide.com，staging 传 quanttidetech.com"
  type        = string
  default     = "quanttide.com"
}

variable "image" {
  description = "FC 容器镜像（ACR 地址）。由 CI 注入"
  type        = string
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}

variable "oss_access_key_id" {
  description = "OSS 持久化凭证（FC 环境变量注入）"
  type        = string
}

variable "oss_access_key_secret" {
  description = "OSS 持久化凭证（FC 环境变量注入）"
  type        = string
}

variable "jwt_public_key" {
  description = "qtcloud-auth JWT RS256 公钥 PEM（FC 环境变量注入）"
  type        = string
  sensitive   = true
}

variable "learn_api_base_url" {
  description = "provider 依赖的身份云 API 网关基址（身份云 issuer 为 <base>/qtcloud-auth）：prod 默认 https://api.quanttide.com，staging 传 https://api.quanttidetech.com"
  type        = string
  default     = "https://api.quanttide.com"
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（lite 站点桶回源源站）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_data_bucket" {
  description = "provider 数据持久化桶名（OSS 全局唯一；prod 默认 qtcloud-learn-data，staging 用独立新桶）"
  type        = string
  default     = "qtcloud-learn-data"
}

variable "oss_lite_bucket" {
  description = "学员作品合集 lite 站点桶名（OSS 全局唯一；prod 默认 qtcloud-learn-lite，staging 用独立新桶）"
  type        = string
  default     = "qtcloud-learn-lite"
}

variable "oss_docs_bucket" {
  description = "文档站 docs 站点桶名（OSS 全局唯一；prod 默认 qtcloud-learn-docs，staging 用独立新桶）"
  type        = string
  default     = "qtcloud-learn-docs"
}

variable "oss_studio_bucket" {
  description = "管理后台 studio 站点桶名（OSS 全局唯一；staging 用 qtcloud-learn-staging-studio）"
  type        = string
  default     = "qtcloud-learn-studio"
}

variable "gitea_api_base" {
  description = "qtcloud-learn 只读访问课堂社区 Gitea 的基址（FC 环境变量 GITEA_API_BASE）"
  type        = string
  default     = "https://qtcloudtea-prod-eqpmuyoyoh.cn-hangzhou.fcapp.run"
}

variable "gitea_token" {
  description = "qtcloud-learn-bot 只读 PAT（FC 环境变量 GITEA_TOKEN；未设置时该能力关闭）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "gitea_org" {
  description = "课堂社区 Gitea 组织名（FC 环境变量 GITEA_ORG）"
  type        = string
  default     = "quanttide-class"
}
