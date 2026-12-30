use clap::Subcommand;

use crate::api::ApiClient;
use crate::commands::{arr, rows_table, s, Out};

/// 学籍核对子命令。
#[derive(Subcommand)]
pub enum ReconcileCmd {
    /// 按本班学籍与全部提交核对某件作业
    Show {
        #[arg(long)]
        assignment: String,
    },
}

pub fn run(api: &ApiClient, cmd: ReconcileCmd) -> Result<Out, String> {
    match cmd {
        ReconcileCmd::Show { assignment } => {
            let v = api
                .get(&format!("assignments/{assignment}/reconcile"))
                .map_err(|e| e.to_string())?;
            let rows = arr(&v, "rows");
            let summary = format!(
                "名单 {} 人，已交 {}，未交 {}，名单外 {}，重复 {}",
                s(&v, "total_roster"),
                s(&v, "submitted"),
                s(&v, "missing"),
                s(&v, "outside_roster"),
                s(&v, "duplicate_names")
            );
            let table = rows_table(
                &rows,
                &["learner_id", "name", "status", "count"],
                "暂无核对行",
            );
            Ok(Out::new(v, format!("{summary}\n{table}")))
        }
    }
}
