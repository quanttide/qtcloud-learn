use clap::Subcommand;

use crate::api::ApiClient;
use crate::commands::{arr, rows_table, s, Out};

/// 本班共享资源子命令：本班学员的作品、学员公开档案与班级进度。
#[derive(Subcommand)]
pub enum SharedCmd {
    /// 读某班共享资源（本班学籍成员、本班班级管理员与平台管理员可读）
    Get {
        #[arg(long)]
        class: String,
    },
}

pub fn run(api: &ApiClient, cmd: SharedCmd) -> Result<Out, String> {
    match cmd {
        SharedCmd::Get { class } => {
            let v = api
                .get(&format!("classes/{class}/shared"))
                .map_err(|e| e.to_string())?;
            let artifacts = rows_table(
                &arr(&v, "artifacts"),
                &["id", "title", "learner_id", "state"],
                "暂无本班作品",
            );
            let learners = rows_table(
                &arr(&v, "learners"),
                &["id", "name", "badge"],
                "暂无学员公开档案",
            );
            let progress = rows_table(
                &arr(&v, "progress"),
                &["assignment_id", "title", "submitted_count", "roster_count"],
                "暂无班级进度",
            );
            let text = format!(
                "班级 {}\n[作品]\n{artifacts}\n[学员]\n{learners}\n[进度]\n{progress}",
                s(&v, "class_id")
            );
            Ok(Out::new(v, text))
        }
    }
}
