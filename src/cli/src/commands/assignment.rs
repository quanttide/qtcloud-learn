use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 作业子命令：布置、查看。
#[derive(Subcommand)]
pub enum AssignmentCmd {
    /// 列出某班作业
    List {
        #[arg(long)]
        class: String,
    },
    /// 查看单个作业
    Get {
        /// 作业标识
        id: String,
    },
    /// 布置作业
    Create {
        #[arg(long)]
        class: String,
        #[arg(long)]
        title: String,
        #[arg(long)]
        brief: Option<String>,
        #[arg(long)]
        due_at: Option<String>,
        #[arg(long)]
        status: Option<String>,
    },
}

pub fn run(api: &ApiClient, cmd: AssignmentCmd) -> Result<Out, String> {
    match cmd {
        AssignmentCmd::List { class } => {
            let v = api
                .get(&format!("classes/{class}/assignments"))
                .map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(&rows, &["id", "title", "status", "due_at"], "该班暂无作业");
            Ok(Out::new(v, text))
        }
        AssignmentCmd::Get { id } => {
            let v = api
                .get(&format!("assignments/{id}"))
                .map_err(|e| e.to_string())?;
            let text = format!(
                "{}（{}，状态：{}）",
                s(&v, "id"),
                s(&v, "title"),
                s(&v, "status")
            );
            Ok(Out::new(v, text))
        }
        AssignmentCmd::Create {
            class,
            title,
            brief,
            due_at,
            status,
        } => {
            let mut body = json!({"title": title});
            for (k, val) in [("brief", brief), ("due_at", due_at), ("status", status)] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api
                .post(&format!("classes/{class}/assignments"), &body)
                .map_err(|e| e.to_string())?;
            let text = format!("已布置作业 {}（{}）", s(&v, "id"), s(&v, "title"));
            Ok(Out::new(v, text))
        }
    }
}
