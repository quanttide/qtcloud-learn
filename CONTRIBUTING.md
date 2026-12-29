# 贡献指南（qtcloud-learn）

本文件放本仓长期适用的固定规则；[ROADMAP.md](ROADMAP.md) 与各端 `ROADMAP.md` 只写业务结果与正式版规划，`TODO.md` 与各端 `TODO.md` 只写预发布版本计划，不再重复这些规则。

## 1. 文档分工（固定）

- **ROADMAP 只写正式版**：业务定位、为谁创造价值、每个正式版交付的可感知业务结果、验收与非目标。不写预发布批次、不写实现任务。
- **TODO 只写预发布**：按 `v<目标正式版>-alpha.N → beta.1 → rc.1` 排版本号；只把当前 alpha 段写成可勾选任务，后续段只写范围和出口判据；不重列已发布历史（历史见各端 `CHANGELOG.md`）。
- **根目录只引用，不复制**：根 `ROADMAP.md`、根 `TODO.md` 只做应用级索引，指向 `src/<端>/ROADMAP.md` 与 `src/<端>/TODO.md` 的版本段。
- **批次名只用版本号**：`provider/v0.1.4-alpha.1`、`studio/v0.1.4-alpha.1`、`provider/v0.1.4-beta.1` 等；不用 T1/T2 或自造阶段名。
- **范围收窄时先改规划**：每个正式版只装一件可被使用者感知的业务结果；未建成的环节拆到下一正式版，不往当前版里凑功能。
- **每条需求标注来源**：`现状`（今天真实发生，只作约束与问题背景，不当规格）/ `目标`（本版要达成）/ `推测`（待验证假设）。
- **每版必须有非目标**：明确不做什么；不做的事情不能悄悄出现在功能清单里。

## 2. 版本与发布

- 版本号与正式版号由用户拍板；agent 不自行改版本字段、不打正式 tag、不触发生产发布。
- 预发布 `alpha.N` / `beta.1`：本地闸门绿后可发布并线上回读（`version.json`、受保护端点匿名 401、公开端点 200、浏览器启动）。
- `rc.1`、正式 tag、生产网关变更、terraform apply、生产数据迁移 `-apply`、三层 submodule 指针推送：需用户明确发令。
- 缺陷热修占下一个 patch 号，原排在下个功能版整体顺延；已发 tag 不移动、不重打。
- 兼容增量走 `v0.1.x`；删除/改名/收紧契约/不兼容 schema 留 `v0.2.0`（用户明确要求某路径退出的除外）。

## 3. 产品与数据固定规则

1. **身份只来自登录**：`qtcloud-auth` 登录会话 `sub` → `Learner`；学员提交必须用登录账号，服务端忽略/拒绝请求体的 `learner_id` / 自填学号或姓名。身份不可信，`已交` 就是错的。
2. **名单只认学籍**：班级学籍 `Enrollment`（`class_id + learner_id`）是名单唯一权威；对账不接收外部粘贴名单。
3. **不引入飞书运行时数据**：名单、提交、通知、身份都不从飞书读取；不做粘贴解析、导入导出、迁移桥。
4. **作业独立于课程云**：学习云独立布置和管理作业，不调用/关联 `qtcloud-course`，不保存课程/课时外键或课时同步逻辑。“课时对应哪次作业”是上层量潮课堂的主数据管理职责；学习云只提供本班作业、提交、作品与核对记录。
5. **端位边界**：Studio 承载班级管理员操作 + 学生本人提交视图；Lite 只做公开作品与本人状态只读，不加提交或管理功能；CLI 只读与经授权运维；provider 不提供界面。Studio 管理壳以**班级工作空间**为上下文：顶部班级切换器选择当前班，空间内只保留 **概览 / 学员 / 作业**；不设「班级」一级导航，也不使用 DataSpace 作为产品/代码命名。学员是学习主体，班级是装载学员、学籍、作业、提交/作品与核对结果的项目式工作容器；`学籍` 只作为学员模块内二级能力；作品/成果不单独出现在学员模块，统一并入对应作业详情。响应式保持同一结构——宽屏固定侧栏 + 顶部班级切换器，窄屏用汉堡抽屉和顶部紧凑切换器，不使用底部导航栏。
6. **班级角色只有两类**：班级内只分 **学生** 与 **管理员**（管理角色）；不细分班长、副班长、学习委员、委员、班助、代表。班级管理员由平台 admin 任命，在所属班级拥有作业、学籍核对、提交与例外处理等管理权限；学生通过 `Enrollment` 确认班级归属并提交本人作业。历史细角色数据可解析兼容，但新任命统一使用 `admin`/管理角色，不向前端暴露多角色与动作域组合；跨班、任命、改角色仍仅平台 admin。
7. **账号绑定不在学习云**：qtcloud-auth 账号与学员的绑定/换绑/解绑是量潮课堂（qtclass）的主数据职责；qtcloud-learn 不新增绑定账号界面、接口或写入链路，不做账号绑定迁移功能。学习云只消费登录身份 `sub` 做班级业务授权；现有 `Learner.user_id` 仅保留历史兼容读取，后续按 qtclass 接管方案收敛，避免 qtcloud-* 之间过度依赖。
8. **列表端点永远返回数组**：Go 的 nil slice 会编码成 `null`；`/me/*` 等列表端点必须显式返回 `[]`。
9. **平台约束**：FC HTTP 触发器不认 `PATCH`，写操作挂 POST 动作别名并保留 PATCH 给本地/网关；新路由要在 `categories/quanttide-platform/scripts/api-gateway/deploy.sh` 登记并回读；CORS 放行 `Authorization` 与写方法。
10. **最小披露与隐私**：公开投影不含 `note`、`user_id` 等内部字段；名单按班级角色授权可见；真实姓名/作品/纪要公开需授权。
11. **班级标识与招生口径**：班级 `id` 与 `course` 风格对齐（如 `vibe-coding`、`vibe-creating`、`production-internship`），不加 `-1` 等实例后缀；`name` 只表示班级业务名（AI编程班等）。当前采用滚动招生，不引入「首期」、期次名、`term`、`cohort_name` 或固定开课窗口作为业务字段；历史班级快照里的此类字段应清空或忽略。

## 4. 端位技术边界

- **provider**：只做领域与授权、数据存取；不做界面、课程内容研发、研发治理状态机；作品按请求从 Gitea 读取，不静态复制。
- **Studio**：一个 Flutter 客户端按角色呈现：班级管理工作台、学生本人提交视图、平台管理员监督；前端不持有全局 admin token；401/403 有明确反馈。
- **Lite**：公开只读；无任何写控件；只读守卫测试保留。
- **CLI**：只读与经授权运维；不实现班委日常写命令、不内置密钥。

## 5. 工程闸门

- provider：`cd src/provider && gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`。集成测试在 `cmd/server/integration_test.go`。
- studio：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test && flutter build web --release --target=lib/main_admin.dart`。
- lite：`cd src/lite && npm run lint && npm test && npm run build` + 390×844 真浏览器回归。
- cli：`cd src/cli && cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test`。
- 提交推送按仓族三层（子模块 → 父仓 → 根仓）走 `repo-family-push`；根仓只 `git add` 自己那条路径。

## 6. 规划与记录

- 预发布完成后回填 CHANGELOG/TODO 的真实发布证据（commit、run、线上回读）；不把「计划」写成已完成。
- 计划变更、决策与发布证据记入 `quanttide-founder-private/data/report/hermes/`（或办公云 `hermes` 工作空间 report）。
- `ROADMAP.md` 写业务和正式版，不写端点/字段/闸门命令（这些在 TODO）。
