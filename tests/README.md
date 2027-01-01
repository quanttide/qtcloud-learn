# tests（跨端验收 scope）

本目录是 `qtcloud-learn` 的独立测试 scope，负责**跨组件、跨 scope 的验收测试**与发布证据；单个 scope 内的单元/组件测试仍留在原目录，不搬到这里。

| 层 | 位置 | 跑法 |
| :-- | :-- | :-- |
| provider 单元/集成 | `src/provider/**/*_test.go`、`src/provider/cmd/server/integration_test.go` | `cd src/provider && go test ./... -count=1` |
| studio 组件/widget | `src/studio/test/*.dart` | `cd src/studio && flutter test` |
| lite 组件/契约 | `src/lite/src/*.test.tsx` | `cd src/lite && npm test` |
| cli 命令/契约 | `src/cli/tests/cli.rs` | `cd src/cli && cargo test` |
| **跨端验收** | `tests/test_*.py`（pytest 套件：CLI 驱动真实 provider 闭环 + 真浏览器页面链路） | 仓库根 `pytest` |

## 这个 scope 验什么

- 一条真实业务链：平台管理员授权 → 班级管理员布置作业 → 学员在 Lite 提交 → Studio 读取与补录 → 学籍核对 → 处理例外 → Lite 回显。
- 跨端契约：权限矩阵（平台管理员/班级管理员/本班成员/匿名）、来源差异（本人提交/管理员补录）、列表空值 `[]`、旧契约明确失败。
- 失败路径与边界：未登录、越班、非本班学籍、代填他人、旧接口 404/410。

## 跑法与版本

在仓库根跑 `pytest`（配置见根 `pyproject.toml`，依赖 `pytest` 与 `playwright`）；套件会自行编译 provider、CLI 与 Lite 产物，起本地 provider、身份替身与静态站，跑完清理。浏览器用例用本机已装的无头 Chromium（先找 Playwright 缓存里的 `chromium_headless_shell`，再退回 `/usr/bin/google-chrome`）；本机缺 Playwright 或没有可用浏览器时会明确跳过并说明原因，不会静默通过。`tests` 是独立 scope：版本号在根 `pyproject.toml` 的 `version`，发布走 `tests/*` tag（`qtcloud-devops release publish -v tests/vX.Y.Z -y`），发布记录写在本目录 `CHANGELOG.md`。

## 数据与环境

- 只用**合成夹具**：不接生产库、真实身份云用户、真实学员姓名或线上作品链接。
- 跨端套件使用独立临时数据目录与随机端口；每个场景自备前置，不依赖执行顺序。
- 断言以真实返回值与真实落盘为准；mock 只能替代外部依赖，不能替代被测链路本身。

## 不覆盖清单与理由

- **FC 冷启动与对象存储驱动差异**：本地栈跑纯内存/file 驱动，不模拟生产 FC 冷启动与 OSS 对象存储驱动的行为差异，因此这一层不验。
- **邮件与群通知**：通知发送由外部平台与运营配置承担，本层只验学习云契约，不发真实通知也不验送达。
- **真身份云登录跳转**：本地使用身份云替身，只验令牌鉴权契约，不验真实身份云登录页跳转与浏览器登录流程。
- **判得准不准与真人体验**：判分由测试夹具构造准则与结论，验契约与状态机，不评价评分质量与真人使用体验。

## 文档

- 维护规则：[CONTRIBUTING.md](CONTRIBUTING.md)
- 正式版规划：[ROADMAP.md](ROADMAP.md)
- 预发布批次：[TODO.md](TODO.md)
- 变更记录：[CHANGELOG.md](CHANGELOG.md)
- 当前版本与线上事实：[STATUS.md](../STATUS.md)
