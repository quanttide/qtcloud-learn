# AGENTS.md - qtcloud-learn

本文给 AI / agent 定**特殊文件的维护规则**；产品与工程固定规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 特殊文件的职责

| 文件 | 只写什么 | 不写什么 |
| :-- | :-- | :-- |
| `STATUS.md` | 已核实的当前事实：各端当前版本、tag、部署与线上回读、业务数据事实、已知现状 | 未来计划、尚未验证的结论、方案 |
| `ROADMAP.md`、`<scope>/ROADMAP.md`（`src/<端>`、`docs`、`tests`） | 应用/scope 定位、为谁创造价值、正式版业务结果与规划 | 当前版本与部署事实、alpha/beta 任务、现状基线 |
| `TODO.md`、`<scope>/TODO.md`（`src/<端>`、`docs`、`tests`） | 预发布计划、批次、任务与出口判据 | 当前正式基线、已发布版本的现状与历史、部署证据 |
| `CONTRIBUTING.md` | 长期适用的产品、数据、文档与工程固定规则 | 当前状态、版本计划、逐任务清单 |
| `<scope>/CHANGELOG.md`（`src/<端>`、`docs`、`tests`） | 已发布版本的变更历史与发布证据；docs 走自己的 `docs/*` tag 线（每次 tag 对应一次文档站发布），tests 随应用交付不单独打 tag | 未来计划 |
| `README.md` | 项目介绍、入口、目录与文档导航 | 状态细节、任务清单 |
| `AGENTS.md` | AI 维护特殊文件的规则 | 产品规划、项目现状 |

所有 scope（含 `src/<端>`、`docs/`、`tests/`）的现状统一写在根 `STATUS.md`，不按 scope 拆 STATUS 文件。

## 写作与更新规则

1. **先分类，再落笔**：`docs/` 与 `tests/` 与 `src/<端>` 是并列的独立 scope，各自维护 README、ROADMAP、TODO、CHANGELOG 等特殊文件，规则相同。当前已发生且可核实的事实 → `STATUS.md`；正式版目标与规划 → ROADMAP；下一预发布批次与任务 → TODO；长期规则 → CONTRIBUTING；已发布变更 → CHANGELOG；导航 → README。同一件事只放一处，其他文件只链接。
2. **ROADMAP/TODO 不写现状**：它们写当前版本、部署 run、线上回读、线上数据量只会过期；改为链接 `[STATUS.md](STATUS.md)`。ROADMAP/TODO 不得出现“当前正式版 / 当前状态 / 现状基线”小节。
3. **STATUS 只写有证据的事实**：每条当前事实写日期与证据（tag、commit、CI run、线上回读、接口观察）。没核实的不写，计划不冒充现状；STATUS 不得提前写未来承诺。
4. **维护顺序**：
   - 预发布 / 正式版发布、部署或线上回读后：同轮更新 CHANGELOG（历史）→ TODO（勾选与下一批）→ `STATUS.md`（当前版本、run、回读）→ 仅当正式版目标/定位变化才改 ROADMAP。
   - 只改计划：只改 ROADMAP/TODO；不动 STATUS 中任何当前事实，除非事实本身变化。
   - 规则变化：先改 CONTRIBUTING（或 AGENTS），再在各文件保留链接，不复制全文。
5. **冲突处理**：当前事实以 `STATUS.md` 为准，未来计划以 ROADMAP/TODO 为准，已发事实以 CHANGELOG 为准。发现互相矛盾先修 STATUS 或拆清计划/现状，不要把错误照抄到另一份。
6. **不越发布闸门**：AI 不自行改版本字段、不打正式 tag、不做生产部署、不推送父仓/根仓子模块指针；版本号与正式发布由用户拍板，操作按 CONTRIBUTING 与 `repo-family-push`。
7. **不改写历史**：已发布的 CHANGELOG 条目与历史报告不重写；需要更正时写新的更正记录或在报告里留痕。
8. **读后再改**：改 ROADMAP/TODO/STATUS/CONTRIBUTING 前先读 `AGENTS.md`、`STATUS.md`、`CONTRIBUTING.md` 与目标文件，不以旧对话里的摘要代替磁盘现状；状态引用的版本、run、tag 与线上事实要以磁盘和实际回读为准。
9. **特殊文件的改动只在本仓 main 收口**：默认只提交并推送 `qtcloud-learn` 自身；父仓/根仓指针不由 AI 自动改动，发令后按 `repo-family-push` 走。
10. **预发布完成即发布验收**：每个预发布批次（alpha/beta/rc）完成后的当轮即发布并线上回读验收，不再逐次请示：本地闸门绿 → 提交推送 main → 更新本端版本字段与 CHANGELOG → 打该端 tag → 盯部署 run 逐 job 到 success → 线上回读 → 同轮回填各端 CHANGELOG、TODO 与根 STATUS 的发布证据。正式版、不可逆破坏性操作与父仓/根仓指针推送仍需用户发令。
