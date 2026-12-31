//! CLI 子命令集成测试：以进程内可录请求的迷你 provider 验证命令面、输出与退出码。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::sync::{Arc, Mutex};
use std::thread;

use qtcloud_learn_cli::api::ApiClient;
use qtcloud_learn_cli::commands;

#[derive(Clone, Debug)]
struct Recorded {
    method: String,
    path: String,
    body: String,
    auth: String,
}

type Log = Arc<Mutex<Vec<Recorded>>>;

/// 启动可录请求的迷你 provider：按路径返回固定应答，把每个请求记进 log。
fn spawn_server() -> (String, Log) {
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let addr = listener.local_addr().unwrap();
    let log: Log = Arc::new(Mutex::new(Vec::new()));
    let log_for_thread = Arc::clone(&log);

    thread::spawn(move || {
        for stream in listener.incoming() {
            let Ok(mut stream) = stream else { continue };
            let mut buf = Vec::new();
            let mut tmp = [0u8; 4096];
            loop {
                match stream.read(&mut tmp) {
                    Ok(0) => break,
                    Ok(n) => {
                        buf.extend_from_slice(&tmp[..n]);
                        if buf.windows(4).any(|w| w == b"\r\n\r\n") {
                            break;
                        }
                    }
                    Err(_) => break,
                }
            }
            let header_end = buf
                .windows(4)
                .position(|w| w == b"\r\n\r\n")
                .unwrap_or(buf.len());
            let headers = String::from_utf8_lossy(&buf[..header_end]).to_string();
            let content_length: usize = headers
                .lines()
                .find(|l| l.to_ascii_lowercase().starts_with("content-length:"))
                .and_then(|l| l.split(':').nth(1))
                .and_then(|v| v.trim().parse().ok())
                .unwrap_or(0);
            while buf.len() < header_end + 4 + content_length {
                match stream.read(&mut tmp) {
                    Ok(0) => break,
                    Ok(n) => buf.extend_from_slice(&tmp[..n]),
                    Err(_) => break,
                }
            }
            let first = String::from_utf8_lossy(&buf).to_string();
            let line = first.lines().next().unwrap_or("GET / HTTP/1.1").to_string();
            let mut parts = line.split_whitespace();
            let method = parts.next().unwrap_or("GET").to_string();
            let path = parts.next().unwrap_or("/").to_string();
            let body = String::from_utf8_lossy(&buf[header_end + 4..])
                .trim()
                .to_string();
            let auth = headers
                .lines()
                .find(|l| l.to_ascii_lowercase().starts_with("authorization:"))
                .and_then(|l| l.split_once(':'))
                .map(|(_, v)| v.trim().to_string())
                .unwrap_or_default();
            log_for_thread.lock().unwrap().push(Recorded {
                method: method.clone(),
                path: path.clone(),
                body: body.clone(),
                auth,
            });

            let (status, resp_body) = reply(&method, &path, &body);
            let resp = format!(
                "HTTP/1.1 {status}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                resp_body.len(),
                resp_body
            );
            let _ = stream.write_all(resp.as_bytes());
        }
    });

    (format!("http://{addr}"), log)
}

/// 固定应答表：覆盖 CLI 子命令会打到的路径。
fn reply(method: &str, path: &str, _body: &str) -> (u16, String) {
    let p = path.split('?').next().unwrap_or(path);
    let json = |v: serde_json::Value| (200, v.to_string());
    let unauthorized = || {
        (
            401,
            r#"{"error":{"code":"authorization_required","message":"未登录或凭据无效"}}"#
                .to_string(),
        )
    };
    let forbidden = || {
        (
            403,
            r#"{"error":{"code":"class_forbidden","message":"not a member of this class"}}"#
                .to_string(),
        )
    };

    match (method, p) {
        ("GET", "/classes") => {
            json(serde_json::json!([{"id":"c1","name":"甲班","status":"running"}]))
        }
        ("POST", "/classes") => {
            json(serde_json::json!({"id":"c1","name":"甲班","status":"recruiting"}))
        }
        ("PATCH", "/classes/c1") => json(serde_json::json!({"id":"c1","status":"running"})),
        ("GET", "/classes/c1/admins") => json(serde_json::json!([
            {"id":"grant-1","class_id":"c1","learner_id":"l1","status":"active"}
        ])),
        ("POST", "/classes/c1/admins") => json(
            serde_json::json!({"id":"grant-1","class_id":"c1","learner_id":"l1","status":"active"}),
        ),
        ("POST", "/admins/grant-1/revoke") => {
            json(serde_json::json!({"id":"grant-1","status":"revoked"}))
        }
        ("GET", "/me/admin-classes") => json(serde_json::json!([])),
        ("POST", "/admin/enrollments") => json(
            serde_json::json!({"enrollment":{"id":"c1:l1","class_id":"c1","learner_id":"l1"},"created":true}),
        ),
        ("GET", "/classes/c1/enrollments") => json(
            serde_json::json!({"enrollments":[{"id":"c1:l1","learner_id":"l1","name":"张三"}]}),
        ),
        ("POST", "/classes/c1/assignments") => {
            json(serde_json::json!({"id":"asn-1","title":"第一件作业"}))
        }
        ("GET", "/classes/c1/assignments") => {
            json(serde_json::json!([{"id":"asn-1","title":"第一件作业","status":"published"}]))
        }
        ("GET", "/assignments/asn-1/submissions") => json(serde_json::json!([])),
        ("POST", "/admin/assignments/asn-1/submissions") => {
            json(serde_json::json!({"id":"sub-1","learner_id":"l1","source":"admin"}))
        }
        ("GET", "/me/submissions") => json(serde_json::json!([])),
        ("GET", "/assignments/asn-1/reconcile") => json(serde_json::json!({
            "total_roster":2,"submitted":1,"missing":1,"outside_roster":0,"duplicate_names":0,
            "rows":[{"learner_id":"l1","name":"张三","status":"submitted","count":1}]
        })),
        ("GET", "/assignments/asn-1/exceptions") => json(
            serde_json::json!({"exceptions":[{"learner_id":"l2","kind":"missing","status":"open"}]}),
        ),
        ("POST", "/assignments/asn-1/exceptions/l2/handle") => {
            json(serde_json::json!({"learner_id":"l2","status":"handled","resolution":"waived"}))
        }
        ("POST", "/artifacts") => json(serde_json::json!({"id":"art-1","title":"作品甲"})),
        ("PATCH", "/artifacts/art-1") => {
            json(serde_json::json!({"id":"art-1","assignment_id":"asn-1"}))
        }
        ("GET", "/classes/c1/shared") => json(serde_json::json!({
            "class_id":"c1",
            "artifacts":[{"id":"art-1","title":"作品甲","learner_id":"l1","state":"已完成"}],
            "learners":[{"id":"l1","name":"张三"}],
            "progress":[{"assignment_id":"asn-1","title":"第一件作业","submitted_count":1,"roster_count":2}]
        })),
        ("GET", "/classes/forbidden/shared") => forbidden(),
        ("GET", "/classes/noauth/shared") => unauthorized(),
        ("POST", "/learners") => json(serde_json::json!({"id":"l1","user_id":"u1","name":"张三"})),
        ("GET", "/learners") => json(serde_json::json!([{"id":"l1","user_id":"u1","name":"张三"}])),
        _ => (
            404,
            r#"{"error":{"code":"not_found","message":"not found"}}"#.to_string(),
        ),
    }
}

fn client_with_token(base: &str) -> ApiClient {
    ApiClient::new(base).with_token(Some("adm-token".to_string()))
}

#[test]
fn commands_send_expected_requests() {
    let (base, log) = spawn_server();
    let api = client_with_token(&base);

    let out = commands::class::run(
        &api,
        commands::class::ClassCmd::Create {
            id: "c1".into(),
            name: "甲班".into(),
            status: "recruiting".into(),
            start: None,
            quota: None,
            window: None,
            apply: None,
        },
    )
    .unwrap();
    assert!(out.text.contains("已创建班级 c1"), "{}", out.text);

    let out = commands::class::run(&api, commands::class::ClassCmd::List).unwrap();
    assert!(out.text.contains("甲班"), "{}", out.text);
    assert_eq!(out.value.as_array().unwrap().len(), 1);

    let out = commands::admin::run(
        &api,
        commands::admin::AdminCmd::Grant {
            class: "c1".into(),
            learner: "l1".into(),
        },
    )
    .unwrap();
    assert!(out.text.contains("已授予 l1"), "{}", out.text);

    let out =
        commands::admin::run(&api, commands::admin::AdminCmd::List { class: "c1".into() }).unwrap();
    assert!(out.text.contains("grant-1"), "{}", out.text);

    let out = commands::admin::run(
        &api,
        commands::admin::AdminCmd::Revoke {
            id: "grant-1".into(),
            confirm: true,
        },
    )
    .unwrap();
    assert!(out.text.contains("已收回授权"), "{}", out.text);

    let err = commands::admin::run(
        &api,
        commands::admin::AdminCmd::Revoke {
            id: "grant-1".into(),
            confirm: false,
        },
    )
    .unwrap_err();
    assert!(err.contains("--confirm"), "{err}");

    let out = commands::enrollment::run(
        &api,
        commands::enrollment::EnrollmentCmd::Import {
            class: "c1".into(),
            learner: "l1".into(),
            username: "zs".into(),
        },
    )
    .unwrap();
    assert!(out.text.contains("c1:l1"), "{}", out.text);

    let out = commands::assignment::run(
        &api,
        commands::assignment::AssignmentCmd::Create {
            class: "c1".into(),
            title: "第一件作业".into(),
            brief: None,
            due_at: None,
            status: None,
        },
    )
    .unwrap();
    assert!(out.text.contains("已布置作业 asn-1"), "{}", out.text);

    let out = commands::submission::run(
        &api,
        commands::submission::SubmissionCmd::Backfill {
            assignment: "asn-1".into(),
            learner: "l1".into(),
            url: "https://x/a".into(),
            note: String::new(),
        },
    )
    .unwrap();
    assert!(out.text.contains("来源：admin"), "{}", out.text);

    let out = commands::reconcile::run(
        &api,
        commands::reconcile::ReconcileCmd::Show {
            assignment: "asn-1".into(),
        },
    )
    .unwrap();
    assert!(out.text.contains("名单 2 人"), "{}", out.text);
    assert!(out.text.contains("submitted"), "{}", out.text);

    let out = commands::exception::run(
        &api,
        commands::exception::ExceptionCmd::Handle {
            assignment: "asn-1".into(),
            learner: "l2".into(),
            resolution: "waived".into(),
            note: "已联系".into(),
        },
    )
    .unwrap();
    assert!(out.text.contains("已处理例外 l2"), "{}", out.text);

    let out = commands::artifact::run(
        &api,
        commands::artifact::ArtifactCmd::Update {
            id: "art-1".into(),
            assignment: Some("asn-1".into()),
            title: None,
            note: None,
            state: None,
            url: None,
        },
    )
    .unwrap();
    assert!(out.text.contains("作业：asn-1"), "{}", out.text);

    let out = commands::shared::run(
        &api,
        commands::shared::SharedCmd::Get { class: "c1".into() },
    )
    .unwrap();
    assert!(out.text.contains("班级 c1"), "{}", out.text);
    assert!(out.text.contains("第一件作业"), "{}", out.text);

    let recs = log.lock().unwrap().clone();
    let find = |method: &str, path: &str| {
        recs.iter()
            .find(|r| r.method == method && r.path == path)
            .cloned()
    };
    assert!(find("POST", "/classes/c1/admins").is_some());
    assert!(find("POST", "/admins/grant-1/revoke").is_some());
    assert!(find("POST", "/admin/assignments/asn-1/submissions").is_some());
    assert!(find("POST", "/assignments/asn-1/exceptions/l2/handle").is_some());
    assert!(find("PATCH", "/artifacts/art-1").is_some());
    assert!(find("GET", "/classes/c1/shared").is_some());
    // token 以 Bearer 透传，不落进请求体
    assert!(
        recs.iter().all(|r| r.auth == "Bearer adm-token"),
        "auth headers: {:?}",
        recs.iter().map(|r| r.auth.clone()).collect::<Vec<_>>()
    );
    // 关联作业的 PATCH 请求体带 assignment_id
    let patch = find("PATCH", "/artifacts/art-1").unwrap();
    assert!(
        patch.body.contains("\"assignment_id\":\"asn-1\""),
        "{}",
        patch.body
    );
}

#[test]
fn api_errors_map_to_status_and_code() {
    let (base, _) = spawn_server();
    let api = client_with_token(&base);

    let err = commands::shared::run(
        &api,
        commands::shared::SharedCmd::Get {
            class: "noauth".into(),
        },
    )
    .unwrap_err();
    assert!(err.contains("HTTP 401"), "{err}");
    assert!(err.contains("authorization_required"), "{err}");

    let err = commands::shared::run(
        &api,
        commands::shared::SharedCmd::Get {
            class: "forbidden".into(),
        },
    )
    .unwrap_err();
    assert!(err.contains("HTTP 403"), "{err}");
    assert!(err.contains("class_forbidden"), "{err}");

    let parsed = qtcloud_learn_cli::api::parse_error(
        403,
        r#"{"error":{"code":"class_forbidden","message":"无权限"}}"#,
    );
    assert_eq!(parsed.exit_code(), 4);
    let parsed = qtcloud_learn_cli::api::parse_error(
        401,
        r#"{"error":{"code":"authorization_required","message":"未登录"}}"#,
    );
    assert_eq!(parsed.exit_code(), 3);
    let parsed = qtcloud_learn_cli::api::parse_error(
        404,
        r#"{"error":{"code":"class_not_found","message":"不存在"}}"#,
    );
    assert_eq!(parsed.exit_code(), 5);
    let parsed = qtcloud_learn_cli::api::parse_error(
        409,
        r#"{"error":{"code":"grant_already_exists","message":"冲突"}}"#,
    );
    assert_eq!(parsed.exit_code(), 6);
}

#[test]
fn version_text() {
    let out = commands::Out::text(format!("qtcloud-learn {}", env!("CARGO_PKG_VERSION")));
    assert!(out.text.contains("qtcloud-learn"));
}

#[test]
fn permission_hints_are_actionable() {
    use qtcloud_learn_cli::api::hint_for;
    let admin = parse_error_text(
        403,
        r#"{"error":{"code":"admin_required","message":"admin required"}}"#,
    );
    assert!(hint_for(&admin).unwrap().contains("平台管理员"));
    let forbidden = parse_error_text(
        403,
        r#"{"error":{"code":"class_forbidden","message":"not a class admin"}}"#,
    );
    assert!(hint_for(&forbidden).unwrap().contains("被授权"));
    let unauth = parse_error_text(
        401,
        r#"{"error":{"code":"authorization_required","message":"unauthorized"}}"#,
    );
    assert!(hint_for(&unauth).unwrap().contains("--token"));
    let missing = parse_error_text(
        404,
        r#"{"error":{"code":"class_not_found","message":"class not found"}}"#,
    );
    assert!(hint_for(&missing).is_none());
    assert!(hint_for("请求失败：连接被拒绝").is_none());
}

fn parse_error_text(status: u16, body: &str) -> String {
    qtcloud_learn_cli::api::parse_error(status, body).to_string()
}
