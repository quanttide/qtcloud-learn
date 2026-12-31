# qtcloud-learn CLI

量潮学习云命令行工具（`qtcloud-learn`），Rust 编写，对接 `qtcloud-learn/provider`。它是 **AI / 自动化的内部管理完整操作入口**：覆盖平台管理员与班级管理员的业务读与写，不代持学员身份。

业务规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，当前版本、部署与线上事实见 [STATUS.md](../../STATUS.md)；固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。

## 业务范围

- 面向 AI / agent、平台管理员与运营的终端入口；班级管理员可在被授权班级内执行管理动作。
- 以 `qtcloud-auth` token 的权限为边界；非交互、机器可读输出（`--json`）、稳定退出码；不可逆写命令要求显式确认参数。
- 学员本人访问与本人作业提交在 Lite，不在 CLI；CLI 只做内部管理与管理员补录。
- 不内置密钥，不连接数据库直写；所有操作经 provider API。

## 开发

```bash
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test
cargo run -- --help
```

命令实现与 mock 测试约定见 [TODO.md](TODO.md)；当前可用的命令以 `--help` 为准。

## 目录

```
src/main.rs        # 入口与命令注册
src/api.rs         # provider API 客户端
src/commands/      # 只读与内部管理命令
tests/             # 本地和 mock HTTP 测试
```

## 命令面

`class`、`admin`、`enrollment`、`assignment`、`submission`、`reconcile`、`exception`、`artifact`、`shared`、`learner` 覆盖平台管理员与班级管理员的内部管理读写；`--json` 输出 provider 原始结果，默认输出制表符表格；退出码 0 成功、1 一般错误、3 未登录、4 无权限、5 不存在、6 冲突；删除与收回要求 `--confirm`。命令清单以 `qtcloud-learn --help` 为准。

## 命令清单

每条命令的完整参数以 `qtcloud-learn <命令> --help` 为准；这里只列能做什么、归谁。

| 命令 | 能做什么 | 归谁 |
| :-- | :-- | :-- |
| `class` | 列班级、看单个班级、建班、局部更新、删除（需 `--confirm`） | 读人人可看；建 / 改 / 删归平台管理员 |
| `admin` | 读某班授权记录、读我被授权的班级、授予、收回（需 `--confirm`） | 授权记录与授予 / 收回归平台管理员；`admin me` 任何人可读自己 |
| `enrollment` | 读某班学籍名单、导入学籍（幂等）、读学籍列表 | 导入归平台管理员；名单本班班级管理员与平台管理员可读 |
| `assignment` | 列本班作业、看单个作业、布置作业 | 读本班成员与管理员；布置归本班班级管理员与平台管理员 |
| `submission` | 列某件作业的提交、补录离线提交、读我的提交 | 提交列表与补录归本班班级管理员与平台管理员；`submission me` 任何人可读自己 |
| `reconcile` | 按本班学籍与全部提交核对某件作业（已交 / 未交 / 名单外 / 重复） | 本班班级管理员与平台管理员 |
| `exception` | 列例外、处理例外（`confirmed` 已确认 / `waived` 豁免 / `noted` 仅备注） | 本班班级管理员与平台管理员 |
| `artifact` | 列作品、看作品、建档、局部更新（含关联作业）、删除（需 `--confirm`） | 读公开；建档与删除归平台管理员；更新归平台管理员或本班班级管理员 |
| `shared` | 读某班共享资源（本班学员、本班作品与班级进度） | 本班学籍成员、本班班级管理员与平台管理员 |
| `learner` | 建学习者、列学习者、看详情、局部更新、删除（需 `--confirm`） | 写归平台管理员 |
| `version` | 打印版本 | — |

## 退出码

| 退出码 | 含义 | 典型来源 |
| :-- | :-- | :-- |
| 0 | 成功 | — |
| 1 | 一般错误或网络传输失败 | 5xx、连接失败、无效 JSON |
| 3 | 未登录或凭据无效 | HTTP 401 |
| 4 | 无权限 | HTTP 403（`admin_required` / `class_forbidden`） |
| 5 | 对象不存在 | HTTP 404 |
| 6 | 冲突 | HTTP 409（重复编号、授权已存在等） |

权限类错误除了稳定错误码，还会多打一行中文提示，说明该动作归谁做；退出码与错误码可以稳定地被脚本判断，不要解析那句提示。

## AI 调用示例

AI / 自动化调用只需三步：传基址与 token、按需加 `--json`、按退出码分支。

```bash
# 平台管理员：建班 → 给学习者建档 → 导入学籍 → 授予班级管理员
qtcloud-learn class create --id demo-class --name 示例班 --status recruiting --json
qtcloud-learn learner create --id l-mon --user-id u-monitor --name 班级管理员 --json
qtcloud-learn enrollment import --class demo-class --learner l-mon --username monitor --json
qtcloud-learn admin grant --class demo-class --learner l-mon --json

# 班级管理员：布置作业 → 从学籍名单补录 → 核对 → 处理例外
qtcloud-learn assignment create --class demo-class --title 第一次作业 --json
qtcloud-learn submission backfill --assignment asn-1 --learner l-mon --url https://example.com/work --note 纸质作业已收 --json
qtcloud-learn reconcile show --assignment asn-1 --json
qtcloud-learn exception handle --assignment asn-1 --learner l-mon --resolution waived --note 已确认本学期不交 --json

# 脚本里按退出码分支
if ! qtcloud-learn class get demo-class --json > out.json; then
  case $? in
    3) echo "没带 token 或 token 已失效" ;;
    4) echo "这个账号没有做这件事的权限" ;;
    5) echo "这个班不存在" ;;
    *) echo "调用失败" ;;
  esac
fi
```

学员本人提交与本人访问不在 CLI：学员在 Lite 登录后填写提交表单，管理员补录走 `submission backfill`。

## 环境

- API 基址：`--base-url` 优先于 `QTCLOUD_LEARN_API_BASE`，缺省 `https://api.quanttide.com/qtcloud-learn`。
- 身份：`--token` 或 `QTCLOUD_LEARN_TOKEN` 传入 Bearer token；不打印、不落盘。
