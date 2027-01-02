# ============================================================
# 文档站 docs（docs.learn.cloud.<base_domain>，prod 默认 quanttide.com）
#
# 部署链路（.github/workflows/deploy-docs.yml）：
#   docs/* tag → Actions（terraform 只 apply 本文件资源 → myst build --html）
#   → ossutil cp → OSS 桶（静态网站托管）→ 阿里云 CDN（docs.learn.cloud.<base_domain>）
#   → 用户浏览器
#
# 说明：
#   - 本 root 与 provider / lite / studio 共用一份状态（qtcloud-learn/terraform.tfstate），
#     各 workflow 只 -target 自己的资源，避免全量 apply 牵连对方。
#   - 桶私有，CDN 私有回源鉴权与根路径改写照 lite.tf 同一套；
#     账号级 RAM 角色 AliyunCDNAccessingPrivateOSSRole 已存在，本仓不重复建。
#   - 证书：docs.learn.cloud.<base_domain> 是三层子域，*.<base_domain> 泛域名不覆盖，
#     用 acme.sh DNS-01 单域名证书（ECC）；terraform 不管理证书内容（避免私钥入库）。
#     证书绑定后再打开 https_force。
#   - 前置：基域已完成 ICP 备案。
# ============================================================

resource "alicloud_oss_bucket" "docs" {
  bucket = var.oss_docs_bucket

  tags = {
    App         = "qtcloud-learn-docs"
    Environment = var.environment
  }

  # 静态网站托管：index.html 为入口，404.html 兜底
  # （子目录首页 SupportSubDir 不在 provider schema 里，由 deploy-docs.yml 的
  #   `ossutil website --method put manifests/oss/website-spa.xml` 设置；
  #   桶被重建后必须重新跑一次部署，否则 /intro/ 等深链退回首页副本）
  website {
    index_document = "index.html"
    error_document = "404.html"
  }
}

resource "alicloud_cdn_domain_new" "docs" {
  domain_name = "docs.learn.cloud.${var.base_domain}"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_docs_bucket}.${var.oss_endpoint}"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

# 私有 Bucket 回源开关（l2_oss_key：private_oss_auth=on）
resource "alicloud_cdn_domain_config" "docs_private_back" {
  domain_name   = alicloud_cdn_domain_new.docs.domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

# 根路径改写：私有回源与 OSS 网站托管默认首页重写的已知冲突（/ 回源 403）
resource "alicloud_cdn_domain_config" "docs_root_rewrite" {
  domain_name   = alicloud_cdn_domain_new.docs.domain_name
  function_name = "back_to_origin_url_rewrite"
  function_args {
    arg_name  = "source_url"
    arg_value = "^/$"
  }
  function_args {
    arg_name  = "target_url"
    arg_value = "/index.html"
  }
  function_args {
    arg_name  = "flag"
    arg_value = "break"
  }
}

# 强制 HTTPS：证书绑定到 CDN 后启用，HTTP 301 到 HTTPS
resource "alicloud_cdn_domain_config" "docs_https_force" {
  domain_name   = alicloud_cdn_domain_new.docs.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────

resource "alicloud_alidns_record" "docs" {
  domain_name = var.base_domain
  rr          = "docs.learn.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.docs.cname
  ttl         = 600
}
