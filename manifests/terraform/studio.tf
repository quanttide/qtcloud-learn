# ============================================================
# 管理后台 studio（studio.learn.cloud.<base_domain>，prod 默认 quanttide.com）
#
# 部署链路（.github/workflows/deploy-studio.yml）：
#   studio/* tag → Actions（flutter build web + ossutil cp）→ 本桶（静态网站托管）
#   → 阿里云 CDN（studio.learn.cloud.<base_domain>）→ 管理员浏览器
#
# 说明：
#   - 仅 staging 管理：prod studio 桶 / CDN / DNS 为既有资源，不归本清单；
#     count = var.environment == "staging" ? 1 : 0，staging 建 qtcloud-learn-staging-studio
#     与 studio.learn.cloud.quanttidetech.com，prod state 不出现该资源。
#   - 桶私有，CDN 走私有回源鉴权：账号级 RAM 角色 AliyunCDNAccessingPrivateOSSRole
#     已存在，本仓不重复建；域名级开关 l2_oss_key（private_oss_auth=on）。
#   - 根路径改写：私有回源与 OSS 网站托管默认首页重写的已知冲突（/ 回源 403），
#     改为 CDN 侧直接回源 /index.html。
#   - 证书：studio.learn.cloud.<base_domain> 是三层子域，*.<base_domain> 泛域名不覆盖，
#     用 acme.sh DNS-01 单域名证书（ECC），手工绑定 CDN；terraform 不管理证书内容
#     （避免私钥入库）。证书绑定后再打开 studio_https_force。
#   - 前置：基域已完成 ICP 备案。
# ============================================================

resource "alicloud_oss_bucket" "studio" {
  count  = var.environment == "staging" ? 1 : 0
  bucket = var.oss_studio_bucket

  tags = {
    App         = "qtcloud-learn-studio"
    Environment = var.environment
  }

  website {
    index_document = "index.html"
    error_document = "404.html"
  }
}

resource "alicloud_cdn_domain_new" "studio" {
  count       = var.environment == "staging" ? 1 : 0
  domain_name = "studio.learn.cloud.${var.base_domain}"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_studio_bucket}.${var.oss_endpoint}"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "studio_private_back" {
  count         = var.environment == "staging" ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.studio[0].domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

resource "alicloud_cdn_domain_config" "studio_root_rewrite" {
  count         = var.environment == "staging" ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.studio[0].domain_name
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

resource "alicloud_cdn_domain_config" "studio_https_force" {
  count         = var.environment == "staging" ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.studio[0].domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

resource "alicloud_alidns_record" "studio" {
  count       = var.environment == "staging" ? 1 : 0
  domain_name = var.base_domain
  rr          = "studio.learn.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.studio[0].cname
  ttl         = 600
}
