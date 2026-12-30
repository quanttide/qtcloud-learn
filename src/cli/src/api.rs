//! Provider API 客户端：Bearer token、统一错误体解析与退出码映射。

use serde_json::Value;

/// API 调用错误：状态码、稳定错误码与人类可读信息。
#[derive(Debug, Clone)]
pub struct ApiError {
    pub status: u16,
    pub code: String,
    pub message: String,
    pub transport: bool,
}

impl ApiError {
    /// 稳定退出码：0 成功、1 一般错误、3 未登录、4 无权限、5 不存在、6 冲突。
    pub fn exit_code(&self) -> i32 {
        if self.transport {
            return 1;
        }
        match self.status {
            401 => 3,
            403 => 4,
            404 => 5,
            409 => 6,
            _ => 1,
        }
    }
}

impl std::fmt::Display for ApiError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        if self.transport {
            write!(f, "请求失败：{}", self.message)
        } else if self.code.is_empty() {
            write!(f, "HTTP {}：{}", self.status, self.message)
        } else {
            write!(f, "HTTP {}（{}）：{}", self.status, self.code, self.message)
        }
    }
}

impl std::error::Error for ApiError {}

/// 指向 `qtcloud-learn/provider` 的 HTTP 客户端。
pub struct ApiClient {
    base_url: String,
    token: Option<String>,
}

impl ApiClient {
    pub fn new(base_url: &str) -> Self {
        ApiClient {
            base_url: base_url.trim_end_matches('/').to_string(),
            token: None,
        }
    }

    pub fn with_token(mut self, token: Option<String>) -> Self {
        self.token = token.filter(|t| !t.trim().is_empty());
        self
    }

    pub fn token(&self) -> Option<&str> {
        self.token.as_deref()
    }

    pub fn get(&self, resource: &str) -> Result<Value, ApiError> {
        self.request("GET", resource, None)
    }

    pub fn post(&self, resource: &str, body: &Value) -> Result<Value, ApiError> {
        self.request("POST", resource, Some(body))
    }

    pub fn put(&self, resource: &str, body: &Value) -> Result<Value, ApiError> {
        self.request("PUT", resource, Some(body))
    }

    pub fn patch(&self, resource: &str, body: &Value) -> Result<Value, ApiError> {
        self.request("PATCH", resource, Some(body))
    }

    pub fn delete(&self, resource: &str) -> Result<Value, ApiError> {
        self.request("DELETE", resource, None)
    }

    fn request(
        &self,
        method: &str,
        resource: &str,
        body: Option<&Value>,
    ) -> Result<Value, ApiError> {
        let url = format!("{}/{}", self.base_url, resource.trim_start_matches('/'));
        let mut req = match method {
            "GET" => ureq::get(&url),
            "POST" => ureq::post(&url),
            "PUT" => ureq::put(&url),
            "PATCH" => ureq::patch(&url),
            "DELETE" => ureq::delete(&url),
            _ => {
                return Err(ApiError {
                    status: 0,
                    code: String::new(),
                    message: format!("不支持的请求方法: {method}"),
                    transport: true,
                })
            }
        };
        if let Some(token) = &self.token {
            req = req.set("Authorization", &format!("Bearer {token}"));
        }
        let payload = body.unwrap_or(&Value::Null);
        let resp = if method == "GET" || method == "DELETE" {
            req.call()
        } else {
            req.set("Content-Type", "application/json")
                .send_json(payload)
        };

        let (status, text) = match resp {
            Ok(r) => {
                let st = r.status();
                let body = r.into_string().unwrap_or_default();
                (st, body)
            }
            Err(ureq::Error::Status(st, r)) => (st, r.into_string().unwrap_or_default()),
            Err(e) => {
                return Err(ApiError {
                    status: 0,
                    code: String::new(),
                    message: e.to_string(),
                    transport: true,
                })
            }
        };

        if !(200..300).contains(&status) {
            return Err(parse_error(status, &text));
        }
        if text.trim().is_empty() {
            return Ok(Value::Null);
        }
        serde_json::from_str(&text).map_err(|e| ApiError {
            status,
            code: "invalid_json".to_string(),
            message: format!("无效 JSON: {e}"),
            transport: false,
        })
    }
}

/// 解析统一错误体 `{"error":{"code","message"}}`；解析不到时回落原始文本。
pub fn parse_error(status: u16, text: &str) -> ApiError {
    if let Ok(v) = serde_json::from_str::<Value>(text) {
        if let Some(err) = v.get("error") {
            if let Some(obj) = err.as_object() {
                return ApiError {
                    status,
                    code: obj
                        .get("code")
                        .and_then(|c| c.as_str())
                        .unwrap_or("")
                        .to_string(),
                    message: obj
                        .get("message")
                        .and_then(|m| m.as_str())
                        .unwrap_or("")
                        .to_string(),
                    transport: false,
                };
            }
        }
    }
    ApiError {
        status,
        code: String::new(),
        message: text.trim().to_string(),
        transport: false,
    }
}
