use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 学习者子命令：读公开，写需平台管理员。
#[derive(Subcommand)]
pub enum LearnerCmd {
    /// 创建学习者
    Create {
        #[arg(long)]
        id: Option<String>,
        /// 身份云账号编号（登录身份与学习者的对应）
        #[arg(long)]
        user_id: Option<String>,
        #[arg(long)]
        name: Option<String>,
        #[arg(long)]
        badge: Option<String>,
        #[arg(long)]
        bio: Option<String>,
        #[arg(long)]
        note: Option<String>,
    },
    /// 列出学习者
    List,
    /// 查看学习者详情
    Get {
        /// 学习者标识
        id: String,
    },
    /// 局部更新学习者
    Update {
        /// 学习者标识
        id: String,
        #[arg(long)]
        name: Option<String>,
        #[arg(long)]
        badge: Option<String>,
        #[arg(long)]
        bio: Option<String>,
        #[arg(long)]
        note: Option<String>,
        #[arg(long)]
        user_id: Option<String>,
    },
    /// 删除学习者（不可逆，需 --confirm）
    Delete {
        /// 学习者标识
        id: String,
        #[arg(long)]
        confirm: bool,
    },
}

pub fn run(api: &ApiClient, cmd: LearnerCmd) -> Result<Out, String> {
    match cmd {
        LearnerCmd::Create {
            id,
            user_id,
            name,
            badge,
            bio,
            note,
        } => {
            let mut body = json!({});
            for (k, val) in [
                ("id", id),
                ("user_id", user_id),
                ("name", name),
                ("badge", badge),
                ("bio", bio),
                ("note", note),
            ] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api.post("learners", &body).map_err(|e| e.to_string())?;
            let text = format!(
                "已创建学习者 {}（user_id: {}，name: {}）",
                s(&v, "id"),
                s(&v, "user_id"),
                s(&v, "name")
            );
            Ok(Out::new(v, text))
        }
        LearnerCmd::List => {
            let v = api.get("learners").map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(&rows, &["id", "user_id", "name", "slug"], "暂无学习者");
            Ok(Out::new(v, text))
        }
        LearnerCmd::Get { id } => {
            let v = api
                .get(&format!("learners/{id}"))
                .map_err(|e| e.to_string())?;
            let text = format!(
                "学习者 {}（user_id: {}，name: {}）",
                s(&v, "id"),
                s(&v, "user_id"),
                s(&v, "name")
            );
            Ok(Out::new(v, text))
        }
        LearnerCmd::Update {
            id,
            name,
            badge,
            bio,
            note,
            user_id,
        } => {
            let mut body = json!({});
            for (k, val) in [
                ("name", name),
                ("badge", badge),
                ("bio", bio),
                ("note", note),
                ("user_id", user_id),
            ] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api
                .patch(&format!("learners/{id}"), &body)
                .map_err(|e| e.to_string())?;
            let text = format!("已更新学习者 {}（name: {}）", s(&v, "id"), s(&v, "name"));
            Ok(Out::new(v, text))
        }
        LearnerCmd::Delete { id, confirm } => {
            if !confirm {
                return Err(format!("删除学习者 {id} 需要 --confirm"));
            }
            api.delete(&format!("learners/{id}"))
                .map_err(|e| e.to_string())?;
            Ok(Out::new(
                json!({"deleted": id}),
                format!("已删除学习者 {id}"),
            ))
        }
    }
}
