use clap::{Parser, Subcommand};

use qtcloud_learn_cli::{api, commands};

const DEFAULT_BASE_URL: &str = "https://api.quanttide.com/qtcloud-learn";

/// 量潮学习云 CLI（内部管理完整操作入口）
#[derive(Parser)]
#[command(name = "qtcloud-learn", version, about)]
struct Cli {
    /// Provider API 地址（默认取 QTCLOUD_LEARN_API_BASE，再缺省为线上网关）
    #[arg(long, global = true)]
    base_url: Option<String>,

    /// Bearer token（默认取 QTCLOUD_LEARN_TOKEN；不打印、不落盘）
    #[arg(long, global = true)]
    token: Option<String>,

    /// 机器可读输出：把 provider 的返回原样打成 JSON
    #[arg(long, global = true)]
    json: bool,

    #[command(subcommand)]
    command: Commands,
}

#[derive(Subcommand)]
enum Commands {
    /// 打印版本信息
    Version,
    /// 班级
    Class {
        #[command(subcommand)]
        cmd: commands::class::ClassCmd,
    },
    /// 班级管理员授权
    Admin {
        #[command(subcommand)]
        cmd: commands::admin::AdminCmd,
    },
    /// 学籍名单
    Enrollment {
        #[command(subcommand)]
        cmd: commands::enrollment::EnrollmentCmd,
    },
    /// 作业
    Assignment {
        #[command(subcommand)]
        cmd: commands::assignment::AssignmentCmd,
    },
    /// 提交（管理员补录与提交列表）
    Submission {
        #[command(subcommand)]
        cmd: commands::submission::SubmissionCmd,
    },
    /// 学籍核对
    Reconcile {
        #[command(subcommand)]
        cmd: commands::reconcile::ReconcileCmd,
    },
    /// 例外
    Exception {
        #[command(subcommand)]
        cmd: commands::exception::ExceptionCmd,
    },
    /// 作品
    Artifact {
        #[command(subcommand)]
        cmd: commands::artifact::ArtifactCmd,
    },
    /// 本班共享资源
    Shared {
        #[command(subcommand)]
        cmd: commands::shared::SharedCmd,
    },
    /// 学习者
    Learner {
        #[command(subcommand)]
        cmd: commands::learner::LearnerCmd,
    },
}

fn main() {
    let cli = Cli::parse();
    let base_url = cli
        .base_url
        .or_else(|| std::env::var("QTCLOUD_LEARN_API_BASE").ok())
        .filter(|s| !s.trim().is_empty())
        .unwrap_or_else(|| DEFAULT_BASE_URL.to_string());
    let token = cli
        .token
        .or_else(|| std::env::var("QTCLOUD_LEARN_TOKEN").ok());
    let api = api::ApiClient::new(&base_url).with_token(token);

    let result = match cli.command {
        Commands::Version => Ok(commands::Out::text(format!(
            "qtcloud-learn {}",
            env!("CARGO_PKG_VERSION")
        ))),
        Commands::Class { cmd } => commands::class::run(&api, cmd),
        Commands::Admin { cmd } => commands::admin::run(&api, cmd),
        Commands::Enrollment { cmd } => commands::enrollment::run(&api, cmd),
        Commands::Assignment { cmd } => commands::assignment::run(&api, cmd),
        Commands::Submission { cmd } => commands::submission::run(&api, cmd),
        Commands::Reconcile { cmd } => commands::reconcile::run(&api, cmd),
        Commands::Exception { cmd } => commands::exception::run(&api, cmd),
        Commands::Artifact { cmd } => commands::artifact::run(&api, cmd),
        Commands::Shared { cmd } => commands::shared::run(&api, cmd),
        Commands::Learner { cmd } => commands::learner::run(&api, cmd),
    };

    match result {
        Ok(out) => {
            if cli.json {
                match serde_json::to_string_pretty(&out.value) {
                    Ok(text) => println!("{text}"),
                    Err(e) => {
                        eprintln!("错误：{e}");
                        std::process::exit(1);
                    }
                }
            } else {
                println!("{}", out.text);
            }
        }
        Err(message) => {
            let code = exit_code_for(&message);
            eprintln!("错误：{message}");
            if let Some(hint) = api::hint_for(&message) {
                eprintln!("提示：{hint}");
            }
            std::process::exit(code);
        }
    }
}

/// 错误文本里的 HTTP 状态映射到稳定退出码（3 未登录、4 无权限、5 不存在、6 冲突，其余 1）。
fn exit_code_for(message: &str) -> i32 {
    for (prefix, code) in [
        ("HTTP 401", 3),
        ("HTTP 403", 4),
        ("HTTP 404", 5),
        ("HTTP 409", 6),
    ] {
        if message.starts_with(prefix) {
            return code;
        }
    }
    1
}
