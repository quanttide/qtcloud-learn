# 验收维护规则（qtcloud-learn tests）

本文件放 `tests/` 长期适用的维护规则：跨端验收怎么分、怎么写、怎么跑、怎么发版本。产品、数据与工程的固定规则仍在仓根 [CONTRIBUTING.md](../CONTRIBUTING.md)；AI 维护特殊文件的规则见仓根 [AGENTS.md](../AGENTS.md)。

## 1. 这个 scope 只验跨端

`tests` 验的是跨组件、跨 scope 的业务链与契约：一条真实业务动线从平台管理员授权起，经班级管理员布置、学员本人提交、管理员补录、学籍核对、例外处理、作品关联，到本班共享资源与班级进度回显，再到收回授权后被拒。单个 scope 的单元与组件测试留在原目录（`src/provider`、`src/studio`、`src/lite`、`src/cli`），不搬到这里，也不在这里重写一份。

被测链路必须是真的：真 provider、真 CLI、真页面（后续批次）。外部依赖可替身（本机身份云替身、浏览器驱动），但业务结果只能来自被测组件本身；不用 mock 顶替 provider，也不在这里复制端内实现。

## 2. 主 scope 是 Python 项目

仓库根 [pyproject.toml](../pyproject.toml) 是把主 scope 当 Python 项目管理的地方：项目名就是仓库名 `qtcloud-learn`，`version` 即 `tests` scope 版本，`pytest` 配置写在 `[tool.pytest.ini_options]`。因此验收套件用 Python 写、用 pytest 跑，在仓库根 `pytest` 一条命令跑全量，不另建虚拟环境脚手架或第二套测试框架。

## 3. 用例与业务口径对齐

用例名与断言按业务动作写（建班与学籍、授予、布置作业、提交、补录、名单、核对、例外留痕、作品关联、共享资源与班级进度、收回），不写成端点清单或自造阶段名。口径一律跟仓根 CONTRIBUTING 走：用教育用语（禁记账、账本、底账、对账、预算）；学籍是名单唯一权威；本人提交是主路径、管理员补录须本班学籍；共享资源不含提交链接、来源、内部字段。业务口径变化时先改断言，再回看实现与文档。

## 4. 数据、环境与失败信息

只用合成夹具：不接生产库、真实身份云用户、真实姓名或线上链接。每个用例自备前置、拿到一套全新的栈（随机端口、临时目录），不依赖执行顺序；失败信息要能指出断在哪一段、哪个端点或哪条命令。

## 5. 跑法与闸门

跑法只有一条：仓库根 `pytest`（依赖 `pytest`）。改动套件或改到业务口径后，本地 `pytest` 全绿才提交；测试不写进 provider / studio / lite / cli 各自的测试目录。

## 6. 版本与发布

`tests` 是独立 scope，走 `tests/*` tag 线：版本号在根 `pyproject.toml`，变更先记入 [CHANGELOG.md](CHANGELOG.md) 的 `Unreleased`，发布时切成版本条目（如 `[0.2.0-alpha.2] - 日期`）并用 `qtcloud-devops release publish -v tests/vX.Y.Z -y` 打 tag 建 Release（无部署流水线）；发布后回填 tag、`pytest` 结果与根 `STATUS.md` 的 Tests 行。正式版 tag 与父仓、根仓指针推送需用户发令，已发 tag 不移动、不重打。

## 7. 链接与历史

指向仓根文件（STATUS、ROADMAP、TODO 等）的链接用 GitHub 绝对地址。已发布的 CHANGELOG 条目与历史证据不重写；需要更正时写新的更正条目或当轮报告里留痕。
