use clap::Subcommand;
use serde_json::json;

use crate::api::ApiClient;
use crate::commands::{rows_table, s, Out};

/// 作品子命令：读作品、新建、局部更新（关联作业用 `--assignment`）、删除。
#[derive(Subcommand)]
pub enum ArtifactCmd {
    /// 列出作品（可按班级、学员、作业过滤）
    List {
        #[arg(long)]
        class: Option<String>,
        #[arg(long)]
        learner: Option<String>,
        #[arg(long)]
        assignment: Option<String>,
    },
    /// 查看单个作品
    Get {
        /// 作品标识
        id: String,
    },
    /// 新建作品并可直接关联作业
    Create {
        #[arg(long)]
        id: String,
        #[arg(long)]
        learner: String,
        #[arg(long)]
        class: String,
        #[arg(long)]
        title: String,
        #[arg(long)]
        note: String,
        #[arg(long)]
        state: String,
        #[arg(long)]
        url: String,
        #[arg(long)]
        assignment: Option<String>,
    },
    /// 局部更新作品（含把作品关联到作业）
    Update {
        /// 作品标识
        id: String,
        #[arg(long)]
        assignment: Option<String>,
        #[arg(long)]
        title: Option<String>,
        #[arg(long)]
        note: Option<String>,
        #[arg(long)]
        state: Option<String>,
        #[arg(long)]
        url: Option<String>,
    },
    /// 删除作品（不可逆，需 --confirm）
    Delete {
        /// 作品标识
        id: String,
        #[arg(long)]
        confirm: bool,
    },
}

pub fn run(api: &ApiClient, cmd: ArtifactCmd) -> Result<Out, String> {
    match cmd {
        ArtifactCmd::List {
            class,
            learner,
            assignment,
        } => {
            let mut query: Vec<String> = Vec::new();
            if let Some(c) = class {
                query.push(format!("class_id={c}"));
            }
            if let Some(l) = learner {
                query.push(format!("learner_id={l}"));
            }
            if let Some(a) = assignment {
                query.push(format!("assignment_id={a}"));
            }
            let path = if query.is_empty() {
                "artifacts".to_string()
            } else {
                format!("artifacts?{}", query.join("&"))
            };
            let v = api.get(&path).map_err(|e| e.to_string())?;
            let rows = v.as_array().cloned().unwrap_or_default();
            let text = rows_table(
                &rows,
                &[
                    "id",
                    "learner_id",
                    "class_id",
                    "assignment_id",
                    "title",
                    "state",
                ],
                "暂无作品",
            );
            Ok(Out::new(v, text))
        }
        ArtifactCmd::Get { id } => {
            let v = api
                .get(&format!("artifacts/{id}"))
                .map_err(|e| e.to_string())?;
            let text = format!(
                "{}（{}，状态：{}）",
                s(&v, "id"),
                s(&v, "title"),
                s(&v, "state")
            );
            Ok(Out::new(v, text))
        }
        ArtifactCmd::Create {
            id,
            learner,
            class,
            title,
            note,
            state,
            url,
            assignment,
        } => {
            let mut body = json!({
                "id": id, "learner_id": learner, "class_id": class,
                "title": title, "note": note, "state": state, "url": url
            });
            if let Some(a) = assignment {
                body["assignment_id"] = json!(a);
            }
            let v = api.post("artifacts", &body).map_err(|e| e.to_string())?;
            let text = format!("已新建作品 {}（{}）", s(&v, "id"), s(&v, "title"));
            Ok(Out::new(v, text))
        }
        ArtifactCmd::Update {
            id,
            assignment,
            title,
            note,
            state,
            url,
        } => {
            let mut body = json!({});
            for (k, val) in [
                ("assignment_id", assignment),
                ("title", title),
                ("note", note),
                ("state", state),
                ("url", url),
            ] {
                if let Some(x) = val {
                    body[k] = json!(x);
                }
            }
            let v = api
                .patch(&format!("artifacts/{id}"), &body)
                .map_err(|e| e.to_string())?;
            let text = format!(
                "已更新作品 {}（作业：{}）",
                s(&v, "id"),
                s(&v, "assignment_id")
            );
            Ok(Out::new(v, text))
        }
        ArtifactCmd::Delete { id, confirm } => {
            if !confirm {
                return Err(format!("删除作品 {id} 需要 --confirm"));
            }
            api.delete(&format!("artifacts/{id}"))
                .map_err(|e| e.to_string())?;
            Ok(Out::new(json!({"deleted": id}), format!("已删除作品 {id}")))
        }
    }
}
