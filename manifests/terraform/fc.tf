# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC（应用级）
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（${local.app_name_prefix}）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

# staging 独立数据桶（prod 数据桶 qtcloud-learn-data 为既有资源，不由本清单管理；count=0 不影响 prod）
resource "alicloud_oss_bucket" "data_staging" {
  count  = var.environment == "staging" ? 1 : 0
  bucket = var.oss_data_bucket

  tags = {
    App         = "${local.app_name_prefix}-data"
    Environment = var.environment
  }
}

# 函数计算（FC 3.0）：custom-container 容器镜像（数据持久化走 OSS）
resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "${local.app_name_prefix} LMS API（学员/进度/立项）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  environment_variables = {
    OSS_BUCKET                 = var.oss_data_bucket
    OSS_ENDPOINT               = "https://oss-cn-hangzhou.aliyuncs.com"
    OSS_KEY_PREFIX             = "fc/"
    QTCLOUD_LEARN_API_BASE_URL = var.learn_api_base_url
    ALIYUN_ACCESS_KEY_ID       = var.oss_access_key_id
    ALIYUN_ACCESS_KEY_SECRET   = var.oss_access_key_secret
    JWT_PUBLIC_KEY             = var.jwt_public_key
    GITEA_API_BASE             = var.gitea_api_base
    GITEA_TOKEN                = var.gitea_token
    GITEA_ORG                  = var.gitea_org
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# HTTP 触发器：直接访问（后续经 API 网关统一接入）
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
