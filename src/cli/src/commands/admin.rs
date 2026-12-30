use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 班级管理员授权子命令：读、授予、收回仅平台管理员；`me` 读当前账号的有效授权。
#[derive(Subcommand)]
pub enum AdminCmd {
    /// 读某班的授权记录（含已收回）
    List {
        #[arg(long)]
        class: String,
    },
    /// 授予某学习者本班班级管理员权限
    Grant {
        #[arg(long)]
        class: String,
        #[arg(long)]
        learner: String,
    },
    /// 收回授权（不可逆，需 --confirm）
    Revoke {
        /// 授权记录 id
        id: String,
        #[arg(long)]
        confirm: bool,
    },
    /// 当前账号的有效班级管理员授权
    Me,
}

pub fn run(api: &ApiClient, cmd: AdminCmd) -> Result<Out, String> {
    match cmd {
        AdminCmd::List { class } => {
            let v = api
                .get(&format!("classes/{class}/admins"))
                .map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(
                &rows,
                &[
                    "id",
                    "class_id",
                    "learner_id",
                    "status",
                    "granted_at",
                    "revoked_at",
                ],
                "暂无授权记录",
            );
            Ok(Out::new(v, text))
        }
        AdminCmd::Grant { class, learner } => {
            let body = json!({"learner_id": learner});
            let v = api
                .post(&format!("classes/{class}/admins"), &body)
                .map_err(|e| e.to_string())?;
            let text = format!(
                "已授予 {} 为 {} 的班级管理员（{}，{}）",
                s(&v, "learner_id"),
                s(&v, "class_id"),
                s(&v, "id"),
                s(&v, "status")
            );
            Ok(Out::new(v, text))
        }
        AdminCmd::Revoke { id, confirm } => {
            if !confirm {
                return Err(format!("收回授权 {id} 需要 --confirm"));
            }
            let v = api
                .post(&format!("admins/{id}/revoke"), &json!({}))
                .map_err(|e| e.to_string())?;
            let text = format!("已收回授权 {}（状态：{}）", s(&v, "id"), s(&v, "status"));
            Ok(Out::new(v, text))
        }
        AdminCmd::Me => {
            let v = api.get("me/admin-classes").map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(
                &rows,
                &["id", "class_id", "learner_id", "status"],
                "当前账号没有有效班级管理员授权",
            );
            Ok(Out::new(v, text))
        }
    }
}
