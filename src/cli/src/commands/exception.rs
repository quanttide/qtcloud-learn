use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{arr, rows_table, s, Out};

/// 例外子命令：读例外列表、逐条处理并留痕。
#[derive(Subcommand)]
pub enum ExceptionCmd {
    /// 列出某件作业的例外
    List {
        #[arg(long)]
        assignment: String,
    },
    /// 处理一条例外（confirmed 已确认 / waived 豁免 / noted 仅备注）
    Handle {
        #[arg(long)]
        assignment: String,
        #[arg(long)]
        learner: String,
        #[arg(long)]
        resolution: String,
        #[arg(long, default_value = "")]
        note: String,
    },
}

pub fn run(api: &ApiClient, cmd: ExceptionCmd) -> Result<Out, String> {
    match cmd {
        ExceptionCmd::List { assignment } => {
            let v = api
                .get(&format!("assignments/{assignment}/exceptions"))
                .map_err(|e| e.to_string())?;
            let rows = arr(&v, "exceptions");
            let text = rows_table(
                &rows,
                &["learner_id", "learner_name", "kind", "status", "resolution"],
                "暂无例外",
            );
            Ok(Out::new(v, text))
        }
        ExceptionCmd::Handle {
            assignment,
            learner,
            resolution,
            note,
        } => {
            let body = json!({"resolution": resolution, "note": note});
            let v = api
                .post(
                    &format!("assignments/{assignment}/exceptions/{learner}/handle"),
                    &body,
                )
                .map_err(|e| e.to_string())?;
            let text = format!(
                "已处理例外 {}（{}，结论：{}）",
                s(&v, "learner_id"),
                s(&v, "status"),
                s(&v, "resolution")
            );
            Ok(Out::new(v, text))
        }
    }
}
