//! 子命令实现。
//!
//! 每个子命令返回 [`Out`]：`value` 是 provider 的结构化结果（`--json` 时原样输出），
//! `text` 是给人和脚本默认看的人类可读文本。

use serde_json::Value;

pub mod admin;
pub mod artifact;
pub mod assignment;
pub mod class;
pub mod enrollment;
pub mod exception;
pub mod learner;
pub mod reconcile;
pub mod shared;
pub mod submission;

/// 子命令输出：结构化结果 + 人类可读文本。
#[derive(Debug)]
pub struct Out {
    pub value: Value,
    pub text: String,
}

impl Out {
    pub fn new(value: Value, text: String) -> Self {
        Out { value, text }
    }

    /// 只回一段文本（如版本信息），结构化结果同文本。
    pub fn text(text: String) -> Self {
        Out {
            value: Value::String(text.clone()),
            text,
        }
    }
}

/// 取字符串字段，缺失给空串。
pub fn s(v: &Value, key: &str) -> String {
    match v.get(key) {
        Some(Value::String(x)) => x.clone(),
        Some(Value::Null) | None => String::new(),
        Some(other) => other.to_string(),
    }
}

/// 把 JSON 数组按列做成制表符表格；空数组给说明文字。
pub fn rows_table(rows: &[Value], cols: &[&str], empty: &str) -> String {
    if rows.is_empty() {
        return empty.to_string();
    }
    let mut out = cols.join("\t");
    for row in rows {
        out.push('\n');
        let cells: Vec<String> = cols.iter().map(|c| s(row, c)).collect();
        out.push_str(&cells.join("\t"));
    }
    out
}

/// 取对象里的数组（缺失或非数组给空数组）。
pub fn arr(v: &Value, key: &str) -> Vec<Value> {
    v.get(key)
        .and_then(|x| x.as_array())
        .cloned()
        .unwrap_or_default()
}
