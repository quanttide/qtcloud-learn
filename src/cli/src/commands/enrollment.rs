use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{arr, rows_table, s, Out};

/// 学籍名单子命令：读名单、按名单导入既有学籍；学员不能自助登记。
#[derive(Subcommand)]
pub enum EnrollmentCmd {
    /// 读某班学籍名单
    Roster {
        #[arg(long)]
        class: String,
    },
    /// 管理员按名单导入既有学籍（幂等）
    Import {
        #[arg(long)]
        class: String,
        #[arg(long)]
        learner: String,
        #[arg(long, default_value = "")]
        username: String,
    },
    /// 读学籍列表（可带班级过滤；管理员看名单与计数）
    List {
        #[arg(long)]
        class: Option<String>,
    },
}

pub fn run(api: &ApiClient, cmd: EnrollmentCmd) -> Result<Out, String> {
    match cmd {
        EnrollmentCmd::Roster { class } => {
            let v = api
                .get(&format!("classes/{class}/enrollments"))
                .map_err(|e| e.to_string())?;
            let rows = arr(&v, "enrollments");
            let text = rows_table(
                &rows,
                &["id", "learner_id", "name", "created_at"],
                "该班暂无学籍",
            );
            Ok(Out::new(v, text))
        }
        EnrollmentCmd::Import {
            class,
            learner,
            username,
        } => {
            let body = json!({"class_id": class, "learner_id": learner, "username": username});
            let v = api
                .post("admin/enrollments", &body)
                .map_err(|e| e.to_string())?;
            let enr = v.get("enrollment").cloned().unwrap_or_else(|| json!({}));
            let text = format!(
                "已导入学籍 {}（新建：{}）",
                s(&enr, "id"),
                v["created"].as_bool().unwrap_or(false)
            );
            Ok(Out::new(v, text))
        }
        EnrollmentCmd::List { class } => {
            let path = match class {
                Some(c) => format!("enrollments?class_id={c}"),
                None => "enrollments".to_string(),
            };
            let v = api.get(&path).map_err(|e| e.to_string())?;
            let rows = arr(&v, "enrollments");
            let text = rows_table(
                &rows,
                &["class_id", "learner_id", "username", "created_at"],
                "暂无学籍",
            );
            Ok(Out::new(v, text))
        }
    }
}
