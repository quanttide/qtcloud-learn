use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 班级子命令：读公开，写需平台管理员。
#[derive(Subcommand)]
pub enum ClassCmd {
    /// 列出班级
    List,
    /// 查看单个班级
    Get {
        /// 班级标识
        id: String,
    },
    /// 新建班级
    Create {
        #[arg(long)]
        id: String,
        #[arg(long)]
        name: String,
        #[arg(long, default_value = "recruiting")]
        status: String,
        #[arg(long)]
        start: Option<String>,
        #[arg(long)]
        quota: Option<String>,
        #[arg(long)]
        window: Option<String>,
        #[arg(long)]
        apply: Option<String>,
    },
    /// 局部更新班级
    Update {
        /// 班级标识
        id: String,
        #[arg(long)]
        name: Option<String>,
        #[arg(long)]
        status: Option<String>,
        #[arg(long)]
        start: Option<String>,
        #[arg(long)]
        quota: Option<String>,
        #[arg(long)]
        window: Option<String>,
        #[arg(long)]
        apply: Option<String>,
    },
    /// 删除班级（不可逆，需 --confirm）
    Delete {
        /// 班级标识
        id: String,
        #[arg(long)]
        confirm: bool,
    },
}

pub fn run(api: &ApiClient, cmd: ClassCmd) -> Result<Out, String> {
    match cmd {
        ClassCmd::List => {
            let v = api.get("classes").map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(&rows, &["id", "name", "status"], "暂无班级");
            Ok(Out::new(v, text))
        }
        ClassCmd::Get { id } => {
            let v = api
                .get(&format!("classes/{id}"))
                .map_err(|e| e.to_string())?;
            let text = format!(
                "{}（{}，状态：{}）",
                s(&v, "id"),
                s(&v, "name"),
                s(&v, "status")
            );
            Ok(Out::new(v, text))
        }
        ClassCmd::Create {
            id,
            name,
            status,
            start,
            quota,
            window,
            apply,
        } => {
            let mut body = json!({"id": id, "name": name, "status": status});
            for (k, val) in [
                ("start", start),
                ("quota", quota),
                ("window", window),
                ("apply", apply),
            ] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api.post("classes", &body).map_err(|e| e.to_string())?;
            let text = format!("已创建班级 {}（{}）", s(&v, "id"), s(&v, "name"));
            Ok(Out::new(v, text))
        }
        ClassCmd::Update {
            id,
            name,
            status,
            start,
            quota,
            window,
            apply,
        } => {
            let mut body = json!({});
            for (k, val) in [
                ("name", name),
                ("status", status),
                ("start", start),
                ("quota", quota),
                ("window", window),
                ("apply", apply),
            ] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api
                .patch(&format!("classes/{id}"), &body)
                .map_err(|e| e.to_string())?;
            let text = format!("已更新班级 {}（状态：{}）", s(&v, "id"), s(&v, "status"));
            Ok(Out::new(v, text))
        }
        ClassCmd::Delete { id, confirm } => {
            if !confirm {
                return Err(format!("删除班级 {id} 需要 --confirm"));
            }
            api.delete(&format!("classes/{id}"))
                .map_err(|e| e.to_string())?;
            Ok(Out::new(json!({"deleted": id}), format!("已删除班级 {id}")))
        }
    }
}
