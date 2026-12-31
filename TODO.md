# qtcloud-learn TODO（预发布版本索引）

> 规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。当前版本与线上事实见 [STATUS.md](STATUS.md)。本文件只做**预发布版本入口**：正式版写在各端 ROADMAP，预发布写在各端 TODO；根目录不复制端位任务。

## 下一正式版与预发布序列

- 下一正式版：`v0.2.0`「班级组织版」（破坏性，四端共同交付）：班级管理员在单一班级工作空间布置作业、接收学员在 Lite 提交的作业、补录离线提交、学籍核对与例外处理；平台管理员授予或收回班级管理员权限；学员经 Lite 登录访问本班共享资源、本人记录并在 Lite 提交本人作业；AI 经 CLI 覆盖全部内部管理读写。版本名「班级组织版」待用户定名。
- 列车成员：provider、studio、lite、cli 四端，加 tests（跨端验收）与 docs（文档随应用交付）；六条线各自 tag、各自发布，正式版由用户发令统一收口。

### 已走完的批次

| scope | 已发布 | 备注 |
| :-- | :-- | :-- |
| provider | `alpha.1`–`alpha.4`、`beta.1`–`beta.3` | 契约已冻结：授权、补录、本班共享资源与班级进度、旧契约与旧评审字段退出；`beta.3` 修本班班级管理员更新作品被 403 拒的问题 |
| cli | `alpha.1`、`beta.1` | 内部管理命令面完成，并作为 provider 闭环验收工具；权限类错误中文提示、命令清单与 AI 示例补齐 |
| studio | `alpha.1`、`alpha.2`、`beta.1` | 统一班级工作空间与管理员授权页已完成；旧原型与旧模型已退役；`beta.1` 修作品对话框「解除」传错参数 |
| lite | `alpha.1`、`beta.1` | 登录、本班共享资源、本人记录与本人提交已完成；旧 `?learner=` 档案入口退役、旧 `/works` 改写地址到班级页 |
| tests | `alpha.1`–`alpha.3`、`beta.1`、`beta.2`、`beta.3` | 闭环、旧契约退出、成员访问、Lite 与 Studio 两条页面链路的真浏览器验收，以及跨页面的一轮完整收作业 |
| docs | `docs/v0.1.0-alpha.1`、`docs/v0.1.0-alpha.2`、`docs/v0.1.0-beta.1`、`docs/v0.1.0-beta.2` | 文档站上线、写作规则收口；已实现的事实写回（授权、补录与来源、共享资源与进度、Lite 提交、已退出契约） |

### 先定的三项口径（用户拍板，不占版本号）

| 待定 | 卡住哪一步 |
| :-- | :-- |
| 作品说明（`note`）算公开内容还是内部字段 | provider `v0.2.0-beta.3` 统一作品公开投影的改法（现状：公开作品集不带作品说明、本班共享资源里的作品带作品说明） |
| 版本名「班级组织版」与「班级是集体学习的载体」字面冲突，改什么名 | docs `docs/v0.1.0-beta.1` 的文字替换与 `v0.2.0` 正式版的名字 |
| 「学习档案记的是能力而不是分数」这句定位去留 | 产品介绍与根定位文字（不阻塞代码） |

### v0.2.0 的分工边界（规划按代码现状写，不把没做的能力算进来）

| 使用者 | 在哪做 | 能做什么 |
| :-- | :-- | :-- |
| 平台管理员 | CLI（建班、学习者建档、学籍导入、作品建档）；Studio（授权页、看全部班级）；或 CLI 授予/收回 | 低频、跨班与规则外事务；v0.2.0 不把建班、学习者建档、学籍导入、作品建档做进 Studio 页面 |
| 班级管理员 | Studio | 看本班、只读看学籍名单、布置作业、看本人提交、补录离线提交、学籍核对、例外处理、把已建档的作品关联到作业 |
| 学员 | Lite | 登录、读本班共享资源（同学作品、学员公开档案、班级进度）与本人记录、提交本人作业 |
| 匿名访客 | Lite 公开页 | 浏览公开班级与公开作品 |

### 剩余批次与顺序

| 顺序 | 批次 | 内容 | 出口判据 |
| :-- | :-- | :-- | :-- |
| 1 | tests `v0.2.0-beta.3` | 跨页面端到端验收：一套真栈上一轮收作业从头走到尾（平台管理员经 CLI 造班与授权 → 班级管理员在 Studio 布置作业 → 学员在 Lite 提交 → Studio 核对、补录、处理例外、关联作品 → 学员在 Lite 看到班级进度与本人记录 → 匿名只读公开内容）；替代「真实班级试跑」，不往线上写数据 | 每一步页面事实与真实服务回读一致；一次跑完不靠人工中间操作；失败留截图与控制台 |
| 2 | 四端与 tests `v0.2.0-rc.1` | 冻结回归，只修阻塞（含试跑发现的阻塞），不新增场景与功能 | 各端闸门全绿；`pytest` 全套重复通过；试跑问题清零或有明确不修理由 |
| 3 | `v0.2.0` 正式版（四端 + tests）与 `docs/v0.1.0` 文档站 | 版本名定名、切版本、打 tag、部署、三层指针；文档站随用户发令发布 | 由用户发令 |

弱化与合并说明：若浏览器验收发现契约缺陷，修在该端当前批次或只修缺陷的补丁批次——本轮的 Studio 浏览器验收（tests `v0.2.0-beta.2`）已发现两处并修掉：provider `v0.2.0-beta.3`（本班班级管理员更新本班作品被 403 拒）与 studio `v0.2.0-beta.1`（作品对话框「解除」传错参数）。cli 与 lite 原计划的 `alpha.2` 并入各自 `beta.1`；docs 原来拆成好几段的随应用文档收成一批 `docs/v0.1.0-beta.1`（不再造「随应用」的交叉批次名）；provider 不新增契约，`beta.3` 与 `rc.1` 只修缺陷。Studio 页面缺口（建班、学习者建档、学籍导入、作品建档）不在 `v0.2.0` 补，平台管理员用 CLI 完成；要不要把它们做进 Studio 页面，等 `v0.2.0` 验收后再谈。跨平台构建（CLI 三平台产物）本仓尚无发布流水线、本机只有 linux 目标，已记在 cli 批次的验收里作为未做项。

## 各 scope 预发布规划

| 端位 | 预发布版本计划 | 正式版规划 |
| :-- | :-- | :-- |
| provider | [src/provider/TODO.md](src/provider/TODO.md) | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| studio | [src/studio/TODO.md](src/studio/TODO.md) | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| lite | [src/lite/TODO.md](src/lite/TODO.md) | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| cli | [src/cli/TODO.md](src/cli/TODO.md) | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |
| docs | [docs/TODO.md](docs/TODO.md) | [docs/ROADMAP.md](docs/ROADMAP.md) |
| tests | [tests/TODO.md](tests/TODO.md) | [tests/ROADMAP.md](tests/ROADMAP.md) |

六条线同属一次交付，详见各 scope TODO；其中 docs 的站点版本线独立（`docs/v0.1.0-…`）。剩余批次与顺序以本文件上一节为准。
