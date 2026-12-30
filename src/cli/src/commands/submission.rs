use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 提交子命令：读提交、管理员补录离线提交、读本人提交。
/// 学员本人提交在 Lite，CLI 只做管理员补录。
#[derive(Subcommand)]
pub enum SubmissionCmd {
    /// 列出某件作业的提交（本班班级管理员或平台管理员）
    List {
        #[arg(long)]
        assignment: String,
    },
    /// 管理员为学籍内学员补录离线提交（来源=管理员补录）
    Backfill {
        #[arg(long)]
        assignment: String,
        #[arg(long)]
        learner: String,
        #[arg(long)]
        url: String,
        #[arg(long, default_value = "")]
        note: String,
    },
    /// 读当前登录者的本人提交（可带班级过滤）
    Me {
        #[arg(long)]
        class: Option<String>,
    },
}

pub fn run(api: &ApiClient, cmd: SubmissionCmd) -> Result<Out, String> {
    match cmd {
        SubmissionCmd::List { assignment } => {
            let v = api
                .get(&format!("assignments/{assignment}/submissions"))
                .map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(
                &rows,
                &["id", "learner_id", "learner_name", "source", "submitted_at"],
                "该作业暂无提交",
            );
            Ok(Out::new(v, text))
        }
        SubmissionCmd::Backfill {
            assignment,
            learner,
            url,
            note,
        } => {
            let body = json!({"learner_id": learner, "url": url, "note": note});
            let v = api
                .post(
                    &format!("admin/assignments/{assignment}/submissions"),
                    &body,
                )
                .map_err(|e| e.to_string())?;
            let text = format!(
                "已补录提交 {}（{}，来源：{}）",
                s(&v, "id"),
                s(&v, "learner_id"),
                s(&v, "source")
            );
            Ok(Out::new(v, text))
        }
        SubmissionCmd::Me { class } => {
            let path = match class {
                Some(c) => format!("me/submissions?class_id={c}"),
                None => "me/submissions".to_string(),
            };
            let v = api.get(&path).map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(
                &rows,
                &["id", "assignment_id", "url", "source", "submitted_at"],
                "暂无本人提交",
            );
            Ok(Out::new(v, text))
        }
    }
}
