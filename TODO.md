# qtcloud-learn TODO（预发布版本索引）

> 规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。当前版本与线上事实见 [STATUS.md](STATUS.md)。本文件只做**预发布版本入口**：正式版写在各端 ROADMAP，预发布写在各端 TODO；根目录不复制端位任务。

## 下一正式版与预发布序列

- 下一正式版：`v0.2.0`「班级组织版」（破坏性，四端共同交付）：班级管理员在单一班级工作空间布置作业、接收学员在 Lite 提交的作业、补录离线提交、学籍核对与例外处理；平台管理员授予或收回班级管理员权限；学员经 Lite 登录访问本班共享资源、本人记录并在 Lite 提交本人作业；AI 经 CLI 覆盖全部内部管理读写。预发布待发令后按各端 TODO 启动。
- 当前顺序：provider `alpha.1` 至 `alpha.4` 已发布；接下来做 `cli/v0.2.0-alpha.1`（内部管理命令面并充当验收接入），再用 CLI 真实接入验 provider `v0.2.0-beta.1`；之后是 studio 与 lite 的 `alpha.1` 起各批。预发布节奏 provider `alpha.1 → alpha.2 → alpha.3 → alpha.4 → beta.1 → rc.1 → v0.2.0`；studio、lite、cli 各为 `alpha.1 → alpha.2 → beta.1 → rc.1 → v0.2.0`。`lite` 的班级成员访问与 `provider` 的学员本人访问不依赖外部关系契约（学习者与账号的对应由学习云自己保存）；`v0.2.0` 正式版要等四端验收齐。

## 各 scope 预发布规划

| 端位 | 预发布版本计划 | 正式版规划 |
| :-- | :-- | :-- |
| provider | [src/provider/TODO.md](src/provider/TODO.md) | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| studio | [src/studio/TODO.md](src/studio/TODO.md) | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| lite | [src/lite/TODO.md](src/lite/TODO.md) | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| cli | [src/cli/TODO.md](src/cli/TODO.md) | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |
| docs | [docs/TODO.md](docs/TODO.md) | [docs/ROADMAP.md](docs/ROADMAP.md) |
| tests | [tests/TODO.md](tests/TODO.md) | [tests/ROADMAP.md](tests/ROADMAP.md) |

四端同属 `v0.2.0` 列车，详见各端 TODO；`provider` 的 alpha.1 与 alpha.2 已发布，`alpha.3` 做学员本人访问，不依赖外部关系契约。
