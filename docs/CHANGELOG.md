# docs CHANGELOG

本文件记录 `docs` scope 的变更。文档内容随应用版本交付；文档站走自己的 `docs/*` tag 线，每次 tag 对应一次站点发布，条目按站点内容写。首版走预发布（alpha），稳定后转正式。应用版本事实见根 [STATUS.md](../STATUS.md)。

## [0.1.0-beta.4] - 2027-01-02（预发布）

### Changed

- 预发布环境适配：部署 workflow 改为 GitHub Release published 触发；pre-release 走 staging（域名 `docs.learn.cloud.quanttidetech.com`、独立桶 `qtcloud-learn-staging-docs`、独立状态 `qtcloud-learn/staging.tfstate`、Environment `staging`），正式 release 走 prod（Environment `prod`，需审批）。

## [0.1.0-beta.3] - 2027-01-01（预发布）

### Changed

- 2027-01-01：`docs/intro/class.md` 补三点：班级按期次开、结业后整份记录只读；同一个班里分在学与通过期末考后的候选两个阶段；同一份名单课堂看学习中的学员、招聘看备考与候选，各看一面不各存一份；原「不按期次开课」改为按期次滚动招生。
- 2027-01-01：`docs/intro/assignment.md` 补练习与考试两类：练习由人核对交没交、会不会，错了能补；期末考按提案、中期、交付、复盘四步每步提交留档，按该课程验收标准逐条判定、有一条不过整体不过；练习核对与考试结论分开记；原「不引入评分」改为不引入考勤、支付或审批。
- 2027-01-01：`docs/intro/learner.md` 补账号即同一身份（学籍、作品、资格挂同一身份）；资格可查、可被撤回或过期且每次变化留记录；资格不等于毕业，毕业由班级按练习与考试一起判；结业后记录只读。
- 2027-01-01：`docs/dev-guide/assignment-and-exam.md` 在「一句话」后新增「这条链为什么这么排」，写清认出人→容器→来路与阶段→练习/考试收口→资格不等于结业→度量与只读的因果，并标明用户向三页 class / assignment / learner；正文其余不动。
- 2027-01-01：`docs/user-guide/index.md` 新增「你会拿到什么、去哪查」三句并链到班级、作业、学员三页，写清资格是什么、在哪查、毕业另算。

### 发布记录（2027-01-01）

- tag `docs/v0.1.0-beta.3`；本地 `myst build --html` 通过；全库相对链接自检通过。

## [0.1.0-beta.2] - 2026-12-31（预发布）

### Changed

- 2026-12-31：用户指南把跨端端到端验收（tests `v0.2.0-beta.3`）跑通的功能写到页面级：外部访客看公开班级与公开作品清单、可按班级与学员筛选；学员三页签（班级 / 作业 / 我的，打开站点先落在作业页）、未登录只给登录表单与「未登录时只能浏览公开的班级与作品」、作业卡片上的「未提交 / 已提交」「最近一次提交」「班级进度：已交 几 / 名单 几」与已交学员、再次提交、没有学籍时的提示；班级管理员的「使用帮助」与「作业核对怎么用」、桌面四个页签与手机窄屏「打开导航」抽屉、概览三个计数、学员页「班级学生」三列表格（只读）、布置新作业与每件作业的「作品 / 补录提交 / 查看核对」、核对结果与例外处理（已确认 / 豁免 / 仅备注）、提交记录区分「本人提交（账号 …）」与「管理员补录（操作人 …）」、补录与作品关联/解除对话框；平台管理员授权页的授予、收回确认与记录上的有效/已收回、授予人、时间。
- 2026-12-31：新增一节「一轮收作业从头到尾长什么样」，把平台管理员经 CLI 造班 → 班级管理员 Studio 布置 → 学员 Lite 提交 → Studio 核对、补录、例外、关联作品 → 学员 Lite 回显 → 匿名只读公开内容的六步写成一条完整走查，并指向 tests scope 的端到端用例。
- 2026-12-31：常见问题补「作业页提示当前账号还没有本班学籍怎么办」与「Studio 里怎么建班、加学员、建作品」两条，答案指向平台管理员经 CLI 完成。

### 发布记录（2026-12-31）

- tag `docs/v0.1.0-beta.2`；本地 `myst build --html` 通过；全库相对链接自检通过；站点目录不变（仍为四分区、文档维护规则与首页）。

## [0.1.0-beta.1] - 2026-12-31（预发布）

### Added

- 2026-12-31：API 参考新增「已退出的上一代契约」一节：权限接口、提交评审、课时完成度、自助登记学籍、粘贴核对与班级展示字段各自的失败形态（404/405/400），替代原来的「现行遗留」与「规划中」节。
- 2026-12-31：用户指南与开发指南写明 v0.2.0 的真实分工：平台管理员经 CLI 建班、给学习者建档、导入学籍、给作品建档；Studio 的学籍名单只读，可把已建档作品关联到作业或解除；授权页与 CLI 都能授予或收回班级管理员权限。

### Changed

- 2026-12-31：写回已实现的事实——API 参考的学籍一节改为只由平台管理员经 `POST /admin/enrollments` 导入，班级管理员只读名单；作品的 `PUT`/`PATCH /artifacts/{id}` 写明平台管理员可更新任意作品、本班被授权的班级管理员可更新本班作品（不得改到别班），建档与删除只归平台管理员；接口索引同步。
- 2026-12-31：去掉 API 参考里残留的上一代说法（登录要求中的课时完成度、学籍标识寻址说明、删除班级说明里的课时完成度）；用户指南补正学员动作编号，班级管理员段写明手机窄屏页签收进导航抽屉、作品展示字段由平台管理员维护。
- 2026-12-31：文档维护规则第 9 条与 docs README 的表述改为「现行章节只写可调用的契约，已停用的单列在文末」；docs ROADMAP 的验收口径同步。
- 2026-12-31：开发指南的本地验证表补 tests 一行（仓库根 `pytest`，含无头 Chromium 的页面用例）；端位分工按已实现能力改写。
- 2026-12-31：全库相对链接自检（93 条）无坏链；财务用语扫描为 0（维护规则里的禁止示例与已发布历史 CHANGELOG 除外）。

### 发布记录（2026-12-31）

- tag `docs/v0.1.0-beta.1`；本地 `myst build --html` 通过；站点目录含四分区、文档维护规则与首页。

## [Unreleased]

### Changed

- 2027-01-02：`docs/README.md` 的部署触发说明改为 GitHub Release published 触发；只有正式 release 与 tag 含 `-rc.` 的 rc 预发布才部署，alpha/beta 预发布不部署云上
- 文档站只留读者要读的内容：移除实现细节（持久化后端与环境变量、迁移命令、Gitea 接入配置与账号、径测阈值与并发、SSRF 与防重入实现、内部路径）；领域模型、可见性分层、提交与核对规则、作品托管机制与边界改由软件工程档案承载
- 删除 `docs/dev-guide/class-workspace.md`、`scope-boundaries.md`、`portfolio-hosting.md`，并从站点目录注销；`docs/dev-guide/index.md` 只留端位分工、仓库结构与本地验证；产品介绍与用户指南中对上述三篇的入链改指 API 参考
- `docs/api-references/provider.md` 删除「运行与配置」一节，接口示例与正文去掉缓存头具体取值与内部对照表路径

### Changed

- 2026-12-31：Studio 管理链路真浏览器验收（tests `v0.2.0-beta.2`）发现两处缺陷并修掉：班级管理员在 Studio 关联作品被服务端以 403 拒绝（provider `v0.2.0-beta.3` 放开本班作品更新）；Studio 作品对话框「解除」传错作品编号（studio `v0.2.0-beta.1`）。根 TODO 的剩余批次前移，下次写回时按这两点如实写。

### Changed

- 2026-12-30：版本计划再整理——根 TODO 写明先定的三项口径、v0.2.0 的真实分工边界（建班、学习者建档、学籍导入与作品建档由平台管理员经 CLI，Studio 学籍名单只读；作品关联在 Studio）、剩余批次含真实班级试跑；根 ROADMAP 与 studio/provider 规划去掉与实现不符的能力，docs TODO 记下三项待定对文档的影响。

### Changed

- 2026-12-30：全局规划重排——根 ROADMAP 新增「正式版版图」与「版本线与发布规则」（v0.2.0 只装在班作业循环；周节奏、评审公示、报名、入班、出班待排；应用四端与 tests 共用一个版本号，docs 站点线独立）；docs ROADMAP 的内容写回一行不再写成版本号。

### Changed

- 2026-12-30：版本计划收口——文档 scope 仍只有 `docs/v0.1.0` 一条版本线，下一批为 `docs/v0.1.0-beta.1`（已实现事实写回 + 四分区与链接复检）；不再写「随应用 v0.2.0」的交叉批次名。根 TODO 写明已走完的批次、剩余批次与顺序、取消与合并说明。

### Changed

- 2026-12-30：提交记录不再返回上一代评审字段 `review_state` / `review_note`（provider v0.2.0-beta.2，由 tests scope 旧契约退出用例发现）；API 参考的上一代契约退出说明同步补记。

### Changed

- 2026-12-30：班级进度改用已有事实定义，不再新造「进度」实体：本班共享资源里的进度就是本班每件作业谁交了（由作业与提交事实推出，不含提交链接、备注、来源与处理记录）；根 CONTRIBUTING 规则 15 与用户指南、开发指南、API 参考、各端规划同步去掉「学员向本班分享自己的学习进度」的待定项；API 参考的本班共享资源一节补 `progress` 字段；provider v0.2.0-alpha.4 实现并发布。

### Changed

- 2026-12-30：口径更正为登录身份与学习者的对应由学习云自己保存（`Learner.user_id`），不依赖 qtclass 关系契约：根 CONTRIBUTING 第 8 条、README、ROADMAP、TODO、产品介绍三篇、用户指南、开发指南、API 参考与各端规划同步改写；API 参考随 provider v0.2.0-alpha.3 新增「本班共享资源」一节（`GET /classes/{id}/shared`），并删除已下线的自助登记学籍小节。

### Changed

- 2026-12-30：API 参考随 provider v0.2.0-alpha.2 更新：移除提交评审、课时完成度、自助登记学籍端点与「现行遗留」节；班级模型去掉 `course` 与展示投影字段，改为不绑定课程。

### Changed

- 2026-12-30：API 参考随 provider v0.2.0-alpha.1 更新：正式章节新增班级管理员授权（`GET/POST /classes/{id}/admins`、`POST /admins/{id}/revoke`、`GET /me/admin-classes`）与管理员补录提交（`POST /admin/assignments/{id}/submissions`），学员提交写明 `source=self` 与忽略自填身份；记录上一代 `/memberships` 权限接口已删除（404），「规划中」段改为「规划中与后续」。


### Changed

- 2026-12-30：文档收尾对齐：根 README/ROADMAP 与 provider ROADMAP 的“提交登记”改为“查看本人提交与补录”、操作留“操作人/时间”；用户指南学员分享进度动作标注入口与字段待定；端位功能分工表去掉现状细节改链 STATUS；docs README/TODO 描述与已发布批次、ROADMAP 发布措辞对齐，`docs/CONTRIBUTING.md` 补文档站发布闸门与 CHANGELOG 切条目规则，`docs/TODO.md` beta.1 判据改为待定项显式标注不阻塞发布、任务描述不逐词列举禁词，provider/tests TODO 的 alpha.2 点名提交评审、课时完成度、`Class.course` 与自助登记学籍四项退出。


## [0.1.0-alpha.2] - 2026-12-30

### Changed

- 2026-12-30：产品介绍按以学生为中心的教学平台重写，拆为 `intro/index.md`（定位与学员、班级、作业三篇索引）、`intro/learner.md`、`intro/class.md`、`intro/assignment.md`（`index.md` 补写为什么要学习云、与其他云的边界与四类使用者）；全库同步：班级是集体学习的载体、中心对象是学员在班级里的一次一次作业、学员可向本班分享学习进度（删除同班资源只读不可互改与唯一写入口的旧规则）、财务用语改教育用语（含「底账」「记账」，以及「对账」统一改为「核对」、「预算」改为「时限」）。
- 2026-12-30：`docs/index.md` 收成书的封面、目录与阅读路线，四区名称对齐 `docs/README.md`；`docs/dev-guide/index.md` 里重复的分区表改为链接。
- 2026-12-30：新增 `docs/CONTRIBUTING.md`，集中写 docs 的文档维护规则（分区与读者边界、同一事实上只写一处、产品介绍细节上限、叙事不堆要点、教育用语禁财务术语、口径以根 CONTRIBUTING 为准、链接与历史不改写、规划中接口、变动记 CHANGELOG）；`docs/README.md` 的 docs scope 登记该文件，根 `CONTRIBUTING.md`、仓库 `AGENTS.md` 与 `docs/README.md` 里“四件套”的固定说法改为按文件名列举、不再写死数量；该文件已列入站点目录 `docs/myst.yml`。
- 2026-12-30：四分区边界整理——产品介绍删去操作清单、表单字段与核对算法，改为定性并链到用户指南；用户指南去掉版本名括注、模型名与枚举值，各角色「验证」改为使用者回显，验收走法整节改为链接 tests scope，FAQ 只给结论并链理由；开发指南删去与根 CONTRIBUTING 及彼此重复的规则叙述（可见性表与 qtclass 归属表只留 `scope-boundaries.md`），`scope-boundaries.md` 第 1 节改为按实际功能列端位分工并标出现状差异；`portfolio-hosting.md` 的端点与字段清单改为链接 API 参考；`api-references/provider.md` 新增「现行遗留与 v0.2.0 口径差异」标注评审、课时完成度、`Class.course` 与自助登记学籍为待退出契约。`docs/ROADMAP.md` 与 `docs/TODO.md` 同步本轮定位、正式版验收与任务清单，并把文档站版本线（`docs/v0.1.0` 首个正式版，已发 alpha.1）与随应用 `v0.2.0` 交付的文档批次分开写，本轮收口任务归入 `docs/v0.1.0-alpha.2`。
- 2026-12-30：发布 `docs/v0.1.0-alpha.2`（commit `9505c54`），Deploy Docs run `52721892255` success，线上回读 <https://docs.learn.cloud.quanttide.com> 首页、`/contributing/` 与四分区 200，新文案命中、旧验收表与版本名括注消失。
- 2026-12-30：docs 四分区按班级组织版重建。产品介绍改为班级工作空间定位；用户指南覆盖平台管理员、班级管理员、学员与访客；开发指南补目标架构与现行实现界线；班级工作空间、四端边界与作品托管三篇设计重写；API 参考清理旧权限措辞、补作业/提交/对账/例外索引，并把 `ClassAdminGrant` 与管理员补录列为规划中；删除旧学习档案与旧班级承接文档。
- 2026-12-30：`docs` 作为独立 scope 配齐 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`，根 README 与规划索引登记入口。

## [0.1.0-alpha.1] - 2026-12-30

### Added

- 文档站上线：`docs/` 按 qtclass 体例成站（介绍、用户指南、开发者指南、API 参考），配 `docs/myst.yml` 站点目录与 `docs/index.md` 入口页；推 `docs/*` tag 触发 `.github/workflows/deploy-docs.yml` 用 MyST 构建并发布到 <https://docs.learn.cloud.quanttide.com>（OSS 桶 `qtcloud-learn-docs`，IaC 见 `manifests/terraform/docs.tf`）
- 站内文档中指向仓根的相对链接改为绝对地址（仓库页 `https://github.com/quanttide/qtcloud-learn/blob/main/...`），站点内可点
