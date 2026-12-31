# qtcloud-learn TODO（预发布版本索引）

> 规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。当前版本与线上事实见 [STATUS.md](STATUS.md)。本文件只做**预发布版本入口**：正式版写在各端 ROADMAP，预发布写在各端 TODO；根目录不复制端位任务。

## 下一正式版与预发布序列

- 下一正式版：`v0.2.0`「班级组织版」（破坏性，四端共同交付）：班级管理员在单一班级工作空间布置作业、接收学员在 Lite 提交的作业、补录离线提交、学籍核对与例外处理；平台管理员授予或收回班级管理员权限；学员经 Lite 登录访问本班共享资源、本人记录并在 Lite 提交本人作业；AI 经 CLI 覆盖全部内部管理读写。版本名「班级组织版」待用户定名。
- 列车成员：provider、studio、lite、cli 四端，加 tests（跨端验收）与 docs（文档随应用交付）；六条线各自 tag、各自发布，正式版由用户发令统一收口。

### 已走完的批次

| scope | 已发布 | 备注 |
| :-- | :-- | :-- |
| provider | `alpha.1`–`alpha.4`、`beta.1`、`beta.2` | 契约已冻结：授权、补录、本班共享资源与班级进度、旧契约与旧评审字段退出 |
| cli | `alpha.1` | 内部管理命令面完成，并作为 provider 闭环验收工具 |
| studio | `alpha.1`、`alpha.2` | 统一班级工作空间与管理员授权页已完成；旧原型与旧模型已退役 |
| lite | `alpha.1` | 登录、本班共享资源、本人记录与本人提交已完成 |
| tests | `alpha.1`–`alpha.3`、`beta.1` | 闭环、旧契约退出、成员访问、Lite 学员链路真浏览器验收 |
| docs | `docs/v0.1.0-alpha.1`、`docs/v0.1.0-alpha.2` | 文档站上线与写作规则收口；随应用的文档尚未写回 |

### 剩余批次与顺序

| 顺序 | 批次 | 内容 | 出口判据 |
| :-- | :-- | :-- | :-- |
| 1 | tests `v0.2.0-beta.2` | Studio 管理链路真浏览器验收：管理员授权授予与收回、班级管理员只进被授权班、布置作业、看到学员提交与管理员补录、学籍核对、例外处理、作品关联；桌面与 390×844 | 桌面与手机视口都跑通；页面事实与真实服务回读一致；失败留截图与控制台 |
| 2 | studio `v0.2.0-beta.1` | 按浏览器验收结果修缺陷，收口管理端 | `flutter analyze` / `flutter test` / Web 构建全绿；发布并线上回读 |
| 3 | lite `v0.2.0-beta.1` | 旧查询参数与兼容层清理 + 端到端验收 + 手机回归（原 alpha.2 并入本批） | 闸门全绿；真浏览器验收；发布并线上回读 |
| 4 | cli `v0.2.0-beta.1` | 命令文档与错误码文案收口 + 线上只读冒烟 + 三平台构建（原 alpha.2 并入本批） | 文档与命令一致；冒烟留存 `--json` 输出；三平台构建通过；发布并回读 |
| 5 | docs `docs/v0.1.0-beta.1` | 把已实现的事实写回（授权、补录与来源、本班共享资源与班级进度、Lite 提交、旧契约退出）并按写作规则收口：四分区边界、站点目录与全库链接自检 | 已实现端点从「规划中」移入正式章节；用户指南动作线逐项对得上；全库链接自检通过；财务用语扫描为 0 |
| 6 | 四端与 tests `v0.2.0-rc.1` | 冻结回归，只修阻塞，不新增场景与功能 | 各端闸门全绿；`pytest` 全套重复通过 |
| 7 | `v0.2.0` 正式版（四端 + tests）与 `docs/v0.1.0` 文档站正式版 | 版本名定名、切版本、打 tag、部署、三层指针；文档站随用户发令发布 | 由用户发令 |

弱化与合并说明：cli 与 lite 原计划的 `alpha.2` 内容很薄，已并入各自 `beta.1`，不再单独发版；provider 无新增批次，验收中发现的缺陷只在 `rc.1` 修阻塞。若浏览器验收发现契约缺陷，修在该端当前批次或 `provider/v0.2.0-beta.3`（只修缺陷、不加契约）。

### 未决事项（不阻塞上述批次）

- 版本名「班级组织版」与「班级是集体学习的载体」字面冲突，命名归用户；定名后统一替换文档、站点目录与后续 CHANGELOG 条目（历史条目不改写）。
- 「学习档案记的是能力而不是分数」这句定位在数据里没有对应实体，去留待用户定。
- 作品公开投影两处不一致：公开作品集（`GET /portfolios`）不带作品说明，本班共享资源里的作品带作品说明；作品说明到底算公开内容还是内部字段，口径待用户定，定了再在 provider 里统一。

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
