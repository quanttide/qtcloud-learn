# ============================================================
# 学员作品合集 lite（lite.learn.cloud.<base_domain>，prod 默认 quanttide.com）
#
# 部署链路（.github/workflows/deploy-lite.yml）：
#   lite/* tag → Actions（npm ci + vite build + ossutil cp）→ 本桶（静态网站托管）
#   → 阿里云 CDN（lite.learn.cloud.<base_domain>）→ 用户浏览器
#
# 说明：
#   - 桶私有，CDN 走私有回源鉴权：① 账号级 RAM 角色 AliyunCDNAccessingPrivateOSSRole
#     账号内唯一，已由兄弟仓首次部署创建，本仓不重复建；② 域名级开关 l2_oss_key
#     （private_oss_auth=on，STS 同账号回源）。
#   - 根路径改写：私有回源（签名请求）与 OSS 静态网站托管默认首页重写存在已知冲突
#     （/ 回源 403），改为 CDN 侧直接回源 /index.html。
#   - 证书：lite.learn.cloud.<base_domain> 是三层子域，*.<base_domain> 泛域名不覆盖，
#     用 acme.sh DNS-01 单域名证书（ZeroSSL ECC，2026-12-04 签发，2027-02 到期）；
#     续期 reloadcmd 为 ~/.acme.sh/deploy-cdn-cert-learn-lite.sh（与 course-lite 同款，
#     续期后自动重绑 CDN）。terraform 不管理证书内容（避免私钥入库）。证书已绑定，
#     下方 https_force 开启强制 HTTPS。
#   - 前置：基域已完成 ICP 备案。
# ============================================================

resource "alicloud_oss_bucket" "lite" {
  bucket = var.oss_lite_bucket

  tags = {
    App         = "qtcloud-learn-lite"
    Environment = var.environment
  }

  # 静态网站托管：index.html 为入口（Vite SPA 单页，锚点导航无深链接）
  website {
    index_document = "index.html"
    error_document = "index.html"
  }
}

resource "alicloud_cdn_domain_new" "lite" {
  domain_name = "lite.learn.cloud.${var.base_domain}"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_lite_bucket}.${var.oss_endpoint}"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

# 私有 Bucket 回源开关（l2_oss_key：private_oss_auth=on）
resource "alicloud_cdn_domain_config" "lite_private_back" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

# 根路径改写：私有回源与 OSS 网站托管默认首页重写的已知冲突（/ 回源 403）
resource "alicloud_cdn_domain_config" "lite_root_rewrite" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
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
resource "alicloud_cdn_domain_config" "lite_https_force" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────

resource "alicloud_alidns_record" "lite" {
  domain_name = var.base_domain
  rr          = "lite.learn.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.lite.cname
  ttl         = 600
}
