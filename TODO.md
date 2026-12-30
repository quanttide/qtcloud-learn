# qtcloud-learn TODO（预发布版本索引）

> 规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。本文件只做**预发布版本入口**：正式版写在各端 ROADMAP，预发布写在各端 TODO；根目录不复制端位任务。

## 当前状态

- 正式基线：provider / studio `v0.1.4`、lite `v0.1.0`；CLI 尚无正式版。
- `v0.1.4` 已正式发布（内部班级管理基线）：provider/v0.1.4（run `52554675708`）与 studio/v0.1.4（run `52554676084`）均已部署并回读；它仍是上一代入口与权限模型，v0.2.0 统一切换为班级管理员授权与班级工作空间。
- 下一正式版：`v0.2.0`「内部管理版」（破坏性）：班级管理员在单一班级工作空间完成作业、登记提交、学籍核对与例外处理；平台管理员授予或收回班级管理员权限；普通学员不进入学习云。预发布待发令后按各端 TODO 启动。
- 下一预发布序列：`v0.2.0-alpha.1`（管理员授权契约与工作台起手）→ `alpha.2`（学员入口与旧契约下线）→ `alpha.3`（账号—学习者关系切换，qtclass 只读契约就绪后启动）→ `beta.1`（内部管理验收与文档）→ `rc.1` → `v0.2.0`。

## 各端预发布规划

| 端位 | 预发布版本计划 | 正式版规划 |
| :-- | :-- | :-- |
| provider | [src/provider/TODO.md](src/provider/TODO.md) | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| studio | [src/studio/TODO.md](src/studio/TODO.md) | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| lite | [src/lite/TODO.md](src/lite/TODO.md) | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| cli | [src/cli/TODO.md](src/cli/TODO.md) | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |

`v0.1.4` 正式版已发布；当前下一预发布批次为 `v0.2.0-alpha.1`，待用户发令启动。`alpha.3` 以 qtclass 的账号—学习者读取契约为前置，不阻断 `alpha.1` / `alpha.2`。
