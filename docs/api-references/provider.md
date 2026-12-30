# 学习云 Provider API

> 本文描述学习云服务端（`qtcloud-learn-provider`）对外提供的 HTTP 接口。接口无版本前缀，资源直挂根路径，核心模型为班级、学籍（Enrollment）、学习者、学员作品、作业与提交。
>
> 本文的接口与权限口径按 **v0.2.0「班级组织版」** 整理；已上线实现可能仍是上一版，以 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md) 为准；接口切换计划见 [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md)。尚未合入路由的端点只在文末「规划中」列出，不可调用。

## 通用约定

### 基址与传输

服务默认监听 `:8080`，`PORT` 环境变量可覆盖。响应统一为 `application/json; charset=utf-8`，健康检查除外。请求体按 JSON 解析并拒绝未定义字段；学习者与学员作品的局部更新例外，未定义字段被忽略；本人学籍接口不读取请求体。

局部更新同时提供 `PUT` 与 `PATCH`，两者语义相同：仅覆盖请求体出现的字段，未出现的字段保持原值。

### 鉴权

写接口在 provider 边界校验 Bearer token：请求带 `Authorization: Bearer <token>`；provider 以该 token 调身份云 `GET /userinfo` 核对身份。身份云基址取自 `QTCLOUD_LEARN_API_BASE_URL`，缺省 `https://api.quanttide.com`。

班级、学习者与学员作品的查询接口公开；学籍名单与课时完成度要求登录，其中课时完成度只对学籍本人开放（该组端点为遗留契约，见文末「现行遗留」）；管理员可在学籍名单中按班级查看名单与计数。

管理员操作要求身份云返回 `role=admin`，否则 403 `admin_required`。凭据缺失或无效返回 401，令牌过期与撤销分别返回 `token_expired` 与 `token_revoked`，身份云不可达返回 502 `auth_upstream_unavailable`；这类响应附 `WWW-Authenticate` 头。

学习者与学员作品的匿名公开读按公开投影裁剪，带管理员身份读取时返回全量模型；公开读遇到无效凭据按匿名处理，不返回 401。这两类响应带 `Vary: Authorization`，网关或 CDN 缓存需按该头区分。

### 错误响应

错误体统一为 `{"error":{"code","message"}}`。`code` 是稳定机器标识，不随文案变化；`message` 是供人阅读的信息。状态冲突信息写入 `message`，不再另附顶层字段。

状态码含义如下：400 请求体或字段非法，401 未登录或凭据无效，403 需要管理员或非学籍本人，404 资源不存在，409 状态或关联冲突，500 保存失败，502 身份云不可达，503 服务未就绪。

### 标识与时间

- 班级、学习者、学员作品的 `id` 由调用方提供，学习者在省略时由服务端生成 `lea-<n>`。
- 学习者对外 URL slug：优先使用 `slug` 字段；未显式设置时，存量 `learner-<序号>-<slug>` 派生为 `<slug>`（如 `learner-01-lijiehan` → `lijiehan`）。内部 id 不作为 URL slug。
- 学籍对外标识 `enrollmentId` 形如 `{class_id}:{learner_id}`，课时完成度接口按它寻址。
- 时间字段为 RFC3339 格式的 UTC 字符串。

## 接口索引

- 班级：`GET /classes`、`GET /classes/{id}` 公开只读；`POST /classes`、`PUT` 或 `PATCH /classes/{id}`、`DELETE /classes/{id}` 需管理员。
- 学籍：`POST /classes/{id}/enrollments` 由登录用户登记本人学籍；`GET /classes/{id}/enrollments` 本班班级管理员或平台管理员读学籍名单；`GET /enrollments` 学员看自己的、管理员看名单与计数；`POST /admin/enrollments` 由平台管理员导入既有学籍。
- 班级管理员授权：`GET /classes/{id}/admins` 平台管理员读本班授权记录（含已收回）；`POST /classes/{id}/admins` 平台管理员授予；`POST /admins/{id}/revoke` 平台管理员收回；`GET /me/admin-classes` 当前账号的有效班级管理员授权。
- 作业与提交：`GET /classes/{id}/assignments` 读本班作业、`POST /classes/{id}/assignments` 布置作业；`GET /assignments/{id}` 读单个作业；`GET /assignments/{id}/submissions` 读提交、`POST /assignments/{id}/submissions` 学员本人提交、`POST /admin/assignments/{id}/submissions` 管理员补录（限本班学籍）；`GET /assignments/{id}/reconcile` 学籍核对；`GET /assignments/{id}/exceptions` 读例外、`POST /assignments/{id}/exceptions/{learnerId}/handle` 处理例外；`GET /me/submissions` 读本人的提交。
- 遗留契约（v0.2.0 待退出，见文末）：`PATCH` 或 `POST /submissions/{id}/review` 写评审状态与备注；`POST /enrollments/{enrollmentId}/progress` 标记或撤销课时完成、`GET /enrollments/{enrollmentId}/progress` 读已完成课时，均限学籍本人。
- 学习者：`GET /learners`、`GET /learners/{id}` 公开只读；`POST /learners`、`PUT` 或 `PATCH /learners/{id}`、`DELETE /learners/{id}` 需管理员。
- 学员作品：`GET /portfolios` 匿名安全作品集清单（支持 `class_id`/`learner_slug`/`limit`，带管理员身份返回全量）、`GET /artifacts`、`GET /artifacts/{id}` 公开只读（`/artifacts` 为兼容投影，列表支持按学员、班级与作业 `assignment_id` 筛选）；`GET /learners/{learnerSlug}/portfolios/{workSlug}` 按两级公开 slug 读取作品档案；公开只读路由带 CORS 与 OPTIONS 预检；写接口需管理员。
- 作品托管管理：`POST /admin/artifacts/{id}/archive` 管理员登记快照坐标；`POST /admin/artifacts/check-links` 管理员触发外链巡检；`GET /admin/artifacts/health` 管理员读取托管健康台账。
- 作品托管管理：`POST /admin/artifacts/check-content` 管理员巡检仓内作品依赖完整性（入口 + HTML/JS/CSS 相对依赖），回写可选字段 `content_check`。
- Gitea 只读接入与作品对齐（管理员）：`GET /admin/artifacts/gitea/health` 核对只读接入；`POST /admin/artifacts/align-gitea` 把 `proposal_ref` 对齐为 `quanttide-class/<repo>`。
- 健康检查：`GET /healthz`。

## 班级

班级是组织教学与学籍工作的顶层实体。课程内容属于课程云，展示投影（`signup` / `note` / `sections`）随班级保存在学习云。下表中的 `course` 与展示投影属于现行遗留字段：v0.2.0 起班级不绑定课程，该字段随旧契约退出（见文末「现行遗留与 v0.2.0 口径差异」）。

| 字段 | 类型 | 必填 | 约束 |
| :-- | :-- | :-- | :-- |
| `id` | string | 是 | 班级标识，调用方提供，与迁移来源保持一致 |
| `course` | string | 是 | 课程标识 |
| `name` | string | 是 | 班级名称 |
| `status` | string | 是 | 生命周期状态，取 `recruiting`、`running`、`closed` |
| `start` | string | 否 | 开课时间，展示用 |
| `quota` | string | 否 | 名额，展示用 |
| `window` | string | 否 | 上课时段，展示用 |
| `apply` | string | 否 | 报名说明，展示用 |
| `signup` | object | 否 | 报名入口展示投影，含 `label` 与 `href` |
| `note` | string | 否 | 备注 |
| `sections` | array | 否 | 展示分块，每项含 `label` 与 `items` |
| `created_at` | string | 否 | 创建时间，缺省由服务端写入 |
| `updated_at` | string | 否 | 更新时间，服务端每次写入 |

### GET /classes

公开。返回班级数组，按 `id` 升序排列。

### GET /classes/{id}

公开。返回单个班级对象；班级不存在返回 404 与 `class_not_found`。

### POST /classes

管理员新建班级。请求体为完整班级对象。`id`、`course`、`name` 必填，`status` 必须是三值之一。`id` 重复返回 409 `class_already_exists`。

`created_at` 省略时由服务端写入当前时间，`updated_at` 始终由服务端写入。成功返回 201 与写入后的班级。

相关错误码：`invalid_body`、`id_required`、`course_required`、`name_required`、`invalid_status`、`class_already_exists`、`class_not_saved`。

```json
{
  "id": "bootcamp-2027-01",
  "course": "python-basics",
  "name": "Python 入门训练营",
  "status": "recruiting",
  "start": "2027-01-05",
  "quota": "30",
  "window": "每周二 19:00",
  "apply": "https://quanttide.com/apply",
  "signup": {"label": "立即报名", "href": "https://quanttide.com/apply"},
  "note": "面向零基础学员",
  "sections": [{"label": "日程", "items": ["第 1 周：环境搭建"]}]
}
```

### PUT 或 PATCH /classes/{id}

管理员局部更新班级，`PUT` 与 `PATCH` 同义。`created_at` 与 `updated_at` 不可写，随请求传入算未定义字段并返回 400 `invalid_body`。`course` 或 `name` 传空串返回 400 `invalid_body`。班级不存在返回 404 `class_not_found`。

状态迁移只进不退、逐级推进，顺序为 `recruiting` → `running` → `closed`；同状态重试视为幂等。回退或跳级返回 409 `invalid_status_transition`，当前状态写入 `message`：

```json
{"error": {"code": "invalid_status_transition", "message": "cannot transition from running to recruiting"}}
```

状态值非法返回 400 `invalid_status`。可选字段的清空语义为：`start`、`quota`、`window`、`apply` 传空串清空；`note` 传空串清空；`signup` 传空对象（`label` 与 `href` 均为空）清空；`sections` 传空数组清空。成功返回 200 与更新后的班级。

```json
{"status": "running", "note": ""}
```

### DELETE /classes/{id}

管理员删除班级。班级被学籍或学员作品引用时拒绝删除，返回 409 `resource_in_use`，`message` 给出引用数量；课时完成度随学籍存在，由学籍覆盖。无依赖的班级成功返回 204；班级不存在返回 404 `class_not_found`。

## 学籍（Enrollment）

学籍记录某位学习者属于某个班级，同时也是本班成员身份。同一班级与同一学员的组合唯一，仅 `recruiting` 状态的班级接受新学籍登记。学籍是不可随意删除的事实记录，不提供删除接口。

| 字段 | 类型 | 取值 |
| :-- | :-- | :-- |
| `id` | string | 对外标识，值为 `{class_id}:{learner_id}` |
| `class_id` | string | 班级标识 |
| `learner_id` | string | 学习者标识 |
| `username` | string | 学籍登记时身份云返回的用户名，可为空 |
| `created_at` | string | 学籍登记时间 |

### POST /classes/{id}/enrollments

登录用户登记本人学籍，不需要请求体，请求体内容不会被读取。服务端按 Bearer 的 `sub` 解析学习者，尚未建档时自动生成。

班级不存在返回 404 `class_not_found`；班级状态不是 `recruiting` 返回 409 `class_not_open_for_enrollment`，当前状态写入 `message`：

```json
{"error": {"code": "class_not_open_for_enrollment", "message": "class is running, not open for enrollment"}}
```

接口幂等：新学籍返回 201 且 `created` 为 `true`，重复登记返回 200 且 `created` 为 `false`，首次登记的 `username` 快照不再刷新。

```json
{
  "enrollment": {
    "id": "bootcamp-2027-01:lea-3",
    "class_id": "bootcamp-2027-01",
    "learner_id": "lea-3",
    "username": "zhangsan",
    "created_at": "2026-12-22T02:10:00Z"
  },
  "created": true
}
```

### GET /enrollments

需登录。管理员可按查询参数 `class_id` 过滤名单，响应同时返回 `counts`（班级 id 到学籍数的映射），无学籍时 `counts` 为空对象。普通用户只返回自己的学籍，未建档时为空数组。

名单按学籍登记时间排序，时间相同再按 `class_id`、`learner_id` 排序。

管理员响应示例：

```json
{
  "enrollments": [
    {"id": "bootcamp-2027-01:lea-3", "class_id": "bootcamp-2027-01", "learner_id": "lea-3", "username": "zhangsan", "created_at": "2026-12-22T02:10:00Z"}
  ],
  "counts": {"bootcamp-2027-01": 1}
}
```

### GET /classes/{id}/enrollments

需登录。本班班级管理员与平台管理员可读该班学籍名单（Enrollment 是名单唯一权威）。匿名 401，非本班/普通学员 403，班级不存在 404。

返回字段：`id`（`{class_id}:{learner_id}`）、`learner_id`、`name`（学习者姓名，可空）、`username`、`created_at`；不返回 `user_id` 等内部标识。响应形如：

```json
{
  "enrollments": [
    {"id": "bootcamp-2027-01:lea-3", "learner_id": "lea-3", "name": "张三", "username": "zhangsan", "created_at": "2026-12-22T02:10:00Z"}
  ]
}
```

### POST /admin/enrollments

管理员导入既有学籍，用于迁移。接口幂等，且不受班级招生状态限制。请求体字段为 `class_id`、`user_id` 或 `learner_id`（二者至少提供一个）、`username`（可选）。

给出 `learner_id` 时直接引用既有学习者（对应无身份账号的历史学员），给出 `user_id` 时按身份云 `sub` 解析或新建学习者。响应与学籍接口一致，新导入返回 201，已存在返回 200。

相关错误码：`invalid_body`、`class_id_required`、`learner_or_user_id_required`、`class_not_found`、`learner_not_found`、`enrollment_not_saved`。

## 班级管理员授权

班级管理员授权（`ClassAdminGrant`）是平台管理员对某位学习者某个班级的授权；同一班可有多名有效管理员；同一学习者同班已有有效授权时再授予返回 409 `grant_already_exists`；收回后再次授予生成新的授权记录。

| 字段 | 类型 | 必填 | 约束 |
| :-- | :-- | :-- | :-- |
| `id` | string | 否 | 服务端生成，形如 `grant-<n>` |
| `class_id` | string | 是 | 目标班级 |
| `learner_id` | string | 是 | 被授予的学习者；须已存在于学习者 |
| `granted_by` / `granted_at` | string | 否 | 授予操作人与时间（服务端写入） |
| `revoked_by` / `revoked_at` | string | 否 | 收回操作人与时间 |
| `status` | string | 否 | `active` 有效 / `revoked` 已收回 |

- **读本班授权**：`GET /classes/{id}/admins`，仅平台管理员；返回该班全部授权记录（含已收回），按授予时间排序；匿名 401，非平台管理员 403 `admin_required`，班级不存在 404。
- **授予**：`POST /classes/{id}/admins`，请求体 `{"learner_id":"l-1"}`；仅平台管理员可写；学习者不存在 404 `learner_not_found`；缺 `learner_id` 400；成功 201 返回授权记录。
- **收回**：`POST /admins/{id}/revoke`，仅平台管理员；成功 200 返回已收回记录；不存在 404 `grant_not_found`；已收回 409 `grant_already_revoked`。
- **我的被授权班级**：`GET /me/admin-classes`，返回当前账号对应的学习者全部有效授权，未绑定学习者或没有授权时返回 `[]`（不是 `null`）。
- 上一代 `/memberships`、`/me/memberships` 权限接口与班级成员角色模型已在 v0.2.0-alpha.1 删除，路径返回 404。

## 作业与提交

- **作业列表与创建**：`GET /classes/{id}/assignments`、`GET /assignments/{id}` 对平台管理员、本班班级管理员与在本班有学籍的学员开放；未入班/未绑定 403，匿名 401。`POST /classes/{id}/assignments` 由平台管理员或本班班级管理员创建，`title` 必填，可写 `brief`、`due_at`、`status`；成功返回 201 与作业对象。
- **提交列表**：`GET /assignments/{id}/submissions`，本班班级管理员或平台管理员可读，返回该作业下的提交数组。
- **学员本人提交**：`POST /assignments/{id}/submissions`，必须已登录且在本班学籍内；服务端按登录身份确定提交人，忽略请求体中的 `learner_id` 与自填姓名；返回 `source=self` 与操作人；可多次提交（保留历史，核对取最新）。未绑定学习者或未入班 403，匿名 401。
- **管理员补录提交**：`POST /admin/assignments/{id}/submissions`，平台管理员或本班有效班级管理员可写；请求体 `learner_id` 必填，目标须在本班学籍内（不在学籍 403）；返回 `source=admin`，记录 `recorded_by` / `recorded_by_name` 与时间；匿名 401，非本班管理员 403，学习者不存在 404。
- **提交评审**：`PATCH` 或 `POST /submissions/{id}/review`，请求体 `review_state`（`pending` / `approved` / `changes_requested`）与可选 `review_note`；本班班级管理员或平台管理员可写。
- **我的提交**：`GET /me/submissions`，登录学员读自己的提交，可按 `class_id` 过滤。
- **学籍核对**：`GET /assignments/{id}/reconcile` 按本班学籍（`Enrollment`）与全部提交记录计算，返回 `total_roster / submitted / missing / outside_roster / duplicate_names / rows`，以学籍为名单唯一权威、不接收请求体的 `roster` / `submissions`（定义见 [班级工作空间与领域模型](../dev-guide/class-workspace.md)）；只读；匿名 401，非本班班级管理员 403，作业不存在 404；同一学员多次提交按最新计并标 `duplicate`。旧粘贴核对端点 `POST /classes/{id}/assignments/reconcile` 已下线（404）。
- **例外列表**：`GET /assignments/{id}/exceptions` 返回该作业非已交行（`kind`: `missing` 未交 / `unbound` 未绑定账号 / `outside_roster` 名单外）及处理状态（`status`: `open` / `handled`）、`resolution`、`note`、`handled_by`、`handled_by_name`、`handled_at`、`latest_url`；匿名 401，非本班班级管理员 403。
- **例外处理**：`POST /assignments/{id}/exceptions/{learnerId}/handle`，请求体 `resolution`（`confirmed` 已确认 / `waived` 豁免 / `noted` 仅备注）与可选 `note`；服务端写入操作者身份与时间并追加留痕记录（同一例外可重复处理，列表取最新）；非法结论 400，未知例外 404。

## 课时完成度（现行遗留，v0.2.0 待退出）

本组端点在现行实现中，但学习云不保存课程结构、课时归课程云，按 v0.2.0 口径随旧契约退出（见文末「现行遗留与 v0.2.0 口径差异」）。课时完成度以学籍为单位记录，只对学籍本人开放读写；一条记录对应一个已完成课时，撤销完成即删除该记录。

### POST /enrollments/{enrollmentId}/progress

学籍本人标记或撤销课时完成。`enrollmentId` 为 `{class_id}:{learner_id}`。请求体 `lesson_slug` 必填，`status` 取 `done`（缺省）或 `undo`。

`status=done` 标记完成，幂等：新写入返回 201 与 `created` 为 `true`，重复标记返回 200 与 `created` 为 `false`。

```json
{"lesson_slug": "lesson-01", "status": "done"}
```

```json
{"enrollment_id": "bootcamp-2027-01:lea-3", "lesson_slug": "lesson-01", "status": "done", "created": true}
```

`status=undo` 撤销完成并删除记录，返回 200，`removed` 表示是否确有记录被删除；原本未完成时返回 `removed` 为 `false`。

```json
{"lesson_slug": "lesson-01", "status": "undo"}
```

```json
{"enrollment_id": "bootcamp-2027-01:lea-3", "lesson_slug": "lesson-01", "status": "undo", "removed": true}
```

相关错误码：`authorization_required`、`enrollment_not_found`、`not_enrollment_owner`、`invalid_body`、`lesson_slug_required`、`invalid_progress_status`、`progress_not_saved`。旧字段名 `lessonSlug` 按未定义字段拒绝。

### GET /enrollments/{enrollmentId}/progress

学籍本人读取已完成课时，按写入先后排序。鉴权与寻址规则同上。

```json
{"enrollment_id": "bootcamp-2027-01:lea-3", "lessons": ["lesson-01", "lesson-02"]}
```

## 学习者

学习者承载学习域的身份与展示信息，账号资料仍归身份云；账号与学员的绑定/换绑/解绑是量潮课堂（qtclass）的主数据职责，学习云不新增绑定入口或界面。现有 `user_id` 非空时与学习者一一对应，仅作历史兼容与当前登录身份读取。

| 字段 | 类型 | 必填 | 约束 |
| :-- | :-- | :-- | :-- |
| `id` | string | 否 | 学习者标识，省略时服务端生成 `lea-<n>` |
| `user_id` | string | 否 | 身份云 `sub`；非空时唯一，冲突返回 409 |
| `name` | string | 视情况 | 展示名称，提供 `id` 时必填 |
| `badge` | string | 否 | 称号或徽章，展示用 |
| `bio` | string | 否 | 学员卡导语，公开展示 |
| `note` | string | 否 | 内部管理备注，匿名公开读不下发 |
| `slug` | string | 否 | 公开 URL slug；只允许小写字母、数字与连字符（不以连字符开头或结尾），格式非法返回 400 `invalid_slug`；省略时为存量 `learner-<序号>-<slug>` 派生值；非空时唯一，冲突 409 `learner_slug_conflict` |

### GET /learners

公开。返回学习者数组，按 `id` 升序排列。匿名请求返回公开投影（`id`、`name`、`badge`、`bio`、`slug`；`slug` 为空时不输出）；带管理员身份返回全量模型（增加 `user_id`、`note` 与 `slug`）。响应带 `Vary: Authorization`。

### GET /learners/{id}

公开。匿名按公开投影返回；带管理员身份返回全量模型。不存在返回 404 `learner_not_found`。

### POST /learners

管理员新建学习者。省略 `id` 时由服务端生成，此时不强制 `name`；提供 `id` 时 `name` 必填，缺失返回 400 `name_required`。`id` 重复返回 409 `learner_already_exists`；`user_id`（非空）已被其他学习者占用返回 409 `learner_user_id_conflict`；`slug`（含存量派生值）已被其他学习者占用返回 409 `learner_slug_conflict`。成功返回 201 与写入后的学习者。

相关错误码：`invalid_body`、`name_required`、`invalid_slug`、`learner_already_exists`、`learner_user_id_conflict`、`learner_slug_conflict`、`learner_not_saved`。

```json
{"id": "lea-3", "user_id": "u-123", "name": "张三", "badge": "首批学员", "bio": "2026 秋季班", "slug": "zhangsan", "note": "内部备注"}
```

### PUT 或 PATCH /learners/{id}

管理员局部更新，按合并语义仅覆盖请求体出现的字段，未出现的字段保持原值，未定义字段被忽略。`id` 以路径为准，请求体中的 `id` 不生效。合并结果仍带 `id`，因此 `name` 不能改为空串；清空 `badge`、`bio` 或 `note` 传空串即可。

现有 `user_id` 字段可经管理员档案更新接口写入或清空，仅保留历史兼容，不作为产品账号绑定入口（绑定/换绑/解绑归 qtclass）；被占用的 `user_id` 返回 409 `learner_user_id_conflict`；`slug` 格式非法返回 400 `invalid_slug`，与既有学习者（含存量派生 slug）冲突返回 409 `learner_slug_conflict`。学习者不存在返回 404 `learner_not_found`；成功返回 200 与更新后的学习者。

### DELETE /learners/{id}

管理员删除学习者。学习者被学籍或学员作品引用时拒绝删除，返回 409 `resource_in_use`，`message` 给出引用数量。无依赖时成功返回 204；不存在返回 404 `learner_not_found`。

## 学员作品

学员作品记录学员在班级中产出的作品，通过 `artifact_refs` 引用办公云的作品实体而不复制该实体；可用 `assignment_id` 关联到班级作业。

| 字段 | 类型 | 必填 | 约束 |
| :-- | :-- | :-- | :-- |
| `id` | string | 是 | 作品标识，调用方提供 |
| `learner_id` | string | 是 | 作者学习者标识，必须指向存在的学习者 |
| `class_id` | string | 是 | 所属班级标识，必须指向存在的班级 |
| `assignment_id` | string | 否 | 关联的作业标识；可按作业筛选公开作品集 |
| `class_name` | string | 否 | 班级展示名，作品合集在隐藏班级 id 时使用 |
| `title` | string | 是 | 作品标题 |
| `note` | string | 是 | 作品说明 |
| `state` | string | 是 | 作品状态文案，自由文本，不做枚举校验 |
| `url` | string | 是 | 作品地址 |
| `action` | string | 否 | 入口动作文案 |
| `artifact_refs` | array | 否 | 办公云作品实体 id 列表，可关联多个；仅管理员可见 |
| `slug` | string | 否 | 作品公开 URL slug；由 `portfolio-slugs` 迁移写入，供两级作品档案端点寻址；只允许小写字母、数字与连字符（不以连字符开头或结尾），格式非法返回 400 `invalid_slug`；同一 `learner_id` 下唯一，冲突 409 `artifact_slug_conflict` |
| `hosted_url` | string | 否 | 量潮作品内容入口（provider 内容端点 URL，请求时从 Gitea 读取；不是静态快照） |
| `content_kind` | string | 否 | 作品内容类型：`html` / `image` / `video` / `link`，空值按 `link` 兜底；非法返回 400 `invalid_content_kind` |
| `entry_path` | string | 否 | 作品入口在仓库内的相对路径（如 `index.html` 或图片文件名）；不得以 `/` 开头或含 `..` |
| `source_url` | string | 否 | 原始来源地址；写入时为空则复制 `url` 的值，读/迁移缺省回退 `url`；仅管理员可见 |
| `snapshot_at` | string | 否 | 最近一次快照固化时间（RFC3339），空表示未固化 |
| `version` | string | 否 | 快照存档版本标签，如 `v1` |
| `link_status` | string | 否 | 外链健康状态，约定取值 `alive`/`dead`/`archived`/`unknown`，与自由文案 `state` 正交 |
| `last_checked_at` | string | 否 | 最近一次外链巡检时间（RFC3339） |
| `check_detail` | string | 否 | 巡检结果摘要/HTTP 码；仅管理员可见 |
| `proposal_ref` | string | 否 | 提案坐标（Gitea）；`0.1.1` 仅管理员可见 |
| `publish_ref` | string | 否 | 发布坐标（GitHub）；`0.1.1` 仅管理员可见 |

### GET /artifacts

公开。返回作品数组，按 `id` 升序排列。查询参数 `learner_id`、`class_id`、`class_name`、`assignment_id` 做精确匹配筛选，可组合使用，缺省不过滤。

匿名请求返回公开投影：保留原有公开字段（`id`、`learner_id`、`class_id`、`class_name`、`title`、`note`、`state`、`url`、`action`），并增加 `slug`、`hosted_url`、`content_kind`、`entry_path`、`snapshot_at`、`version`、`link_status`、`last_checked_at`（空值省略）；不含 `artifact_refs`、`source_url`、`check_detail`、`proposal_ref`、`publish_ref`。带管理员身份返回全量模型。响应带 `Vary: Authorization`。

### GET /artifacts/{id}

公开。匿名按公开投影返回（字段同 `GET /artifacts` 匿名投影）；带管理员身份返回全量模型。不存在返回 404 `artifact_not_found`。

### POST /artifacts

管理员新建作品。`id`、`learner_id`、`class_id`、`title`、`note`、`state`、`url` 必填。服务端校验学习者与班级存在，否则返回 400 `artifact_learner_not_found` 或 `artifact_class_not_found`。`artifact_refs` 写入时去空白、去重并保留给定顺序，空元素返回 400 `invalid_artifact_ref`。`slug` 非空时格式非法返回 400 `invalid_slug`，同一 `learner_id` 下重复返回 409 `artifact_slug_conflict`；`source_url` 为空时写入 `url` 的值。`id` 重复返回 409 `artifact_already_exists`。成功返回 201 与写入后的作品。

相关错误码：`invalid_body`、`id_required`、`learner_id_required`、`class_id_required`、`title_required`、`note_required`、`state_required`、`url_required`、`invalid_slug`、`artifact_learner_not_found`、`artifact_class_not_found`、`invalid_artifact_ref`、`artifact_already_exists`、`artifact_slug_conflict`、`artifact_not_saved`。

```json
{
  "id": "art-001",
  "learner_id": "lea-3",
  "class_id": "bootcamp-2027-01",
  "class_name": "Python 入门训练营",
  "title": "命令行待办工具",
  "note": "用标准库实现的待办清单",
  "state": "已完成",
  "url": "https://quanttide.com/works/art-001",
  "action": "查看作品",
  "artifact_refs": ["office-art-88", "office-art-89"]
}
```

### PUT 或 PATCH /artifacts/{id}

管理员局部更新，合并语义同学习者：仅覆盖出现字段，未定义字段被忽略，`id` 以路径为准。合并结果仍须满足全部必填字段非空，学习者与班级引用仍须存在，`artifact_refs` 仍按去重规则处理；托管字段（`slug`、`hosted_url`、`source_url`、`snapshot_at`、`version`、`link_status`、`last_checked_at`、`check_detail`、`proposal_ref`、`publish_ref`）同样可选读写。`slug` 格式非法返回 400 `invalid_slug`；`slug` 与同一 `learner_id` 下其他作品冲突（含 PATCH 修改 `learner_id` 后冲突）返回 409 `artifact_slug_conflict`；`source_url` 为空时写入 `url` 的值。作品不存在返回 404 `artifact_not_found`；成功返回 200 与更新后的作品。

### DELETE /artifacts/{id}

管理员删除作品。成功返回 204；不存在返回 404 `artifact_not_found`。

### POST /admin/artifacts/{id}/archive

管理员登记一次快照坐标。未登录 401 `authorization_required`；非管理员 403 `admin_required`。请求体只接受 `hosted_url`（必填）与 `version`（可选），未知字段按 `invalid_body` 拒绝：

```json
{"hosted_url": "/works/lijiehan/lianliankan-onet/", "version": "v1"}
```

`hosted_url` 为空或缺省返回 400 `hosted_url_required`；`version` 省略时保留原值；`snapshot_at` 由服务端写入当前 UTC RFC3339 时间。本期不抓取或托管快照内容，也不改变 `link_status`。作品不存在返回 404 `artifact_not_found`；成功返回 200 与更新后的作品全量模型。

相关错误码：`authorization_required`、`admin_required`、`invalid_body`、`hosted_url_required`、`artifact_not_found`、`artifact_not_saved`。

### GET /admin/artifacts/health

管理员读取托管健康台账。未登录 401 `authorization_required`；非管理员 403 `admin_required`。按作品 `id` 升序分组返回全量作品模型与计数：`dead`（`link_status` 为 `dead`，不区分大小写）、`unfixed`（`hosted_url` 为空）、`no_proposal`（`proposal_ref` 为空）；同一作品可同时出现在多个分组。

```json
{
  "total": 17,
  "dead": {"count": 1, "items": []},
  "unfixed": {"count": 10, "items": []},
  "no_proposal": {"count": 17, "items": []}
}
```

### GET /portfolios

公开。返回匿名安全的作品集清单（数组），供作品集 Gallery 与下游只读聚合（如 qtclass provider）使用；**不要求鉴权**。

查询参数：

| 参数 | 说明 |
| :-- | :-- |
| `class_id` | 按班级内部 id 过滤（精确匹配） |
| `learner_slug` | 按学员公开 slug 过滤；slug 不存在时返回 `200 []`（空清单，不返回 404） |
| `limit` | 正整数，默认 `100`、上限 `500`；非法值（非数字/≤0）返回 400 `invalid_query`，超过上限截断为 `500` |

每件作品的投影**不含** `note`（内部备注）与 `source_url/check_detail/proposal_ref/publish_ref/artifact_refs`，并在作品字段外补充学员身份 `learner_slug`（学员公开 slug）与 `learner_name`（学员姓名），调用方无需再请求 `/learners` join。响应带 `Vary: Authorization`；携带有效管理员身份时返回全量模型（含内部字段）。

```json
[
  {
    "id": "learner-01-lijiehan-06",
    "learner_id": "learner-01-lijiehan",
    "learner_slug": "lijiehan",
    "learner_name": "学员 learner-01-lijiehan",
    "class_id": "ai-programming-1",
    "class_name": "AI编程班",
    "title": "连连看 ONET · 量潮 2.0",
    "state": "已完成",
    "url": "https://example.com/lianliankan",
    "slug": "lianliankan-onet",
    "hosted_url": "/learners/lijiehan/portfolios/lianliankan-onet/content/index.html",
    "content_kind": "html",
    "entry_path": "index.html",
    "link_status": "alive"
  }
]
```

跨域：所有公开只读路由（含本端点、两级档案、`/learners`、`/classes` 与内容端点）均返回 `Access-Control-Allow-Origin: *`，并对 `OPTIONS` 预检返回 `204` 与 `Access-Control-Allow-Methods: GET, OPTIONS`、`Access-Control-Allow-Headers: Content-Type, Authorization`。CORS 只放宽浏览器跨域读取，不替代鉴权；`/admin/*` 与写路由仍需管理员令牌。

相关错误码：`invalid_query`。

### GET /learners/{learnerSlug}/portfolios/{workSlug}

公开。按学员公开 slug（`Learner.slug` 或存量 `learner-<序号>-<slug>` 派生值）与作品公开 slug 读取单件作品档案。学员 slug 未知或传入内部 id 返回 404 `learner_not_found`；作品 slug 不存在或不属于该学员返回 404 `portfolio_not_found`。

匿名返回与 `GET /portfolios` 相同的作品集投影（**不含 `note` 等内部字段**，并带 `learner_slug`/`learner_name`）；带管理员身份返回全量模型；响应带 `Vary: Authorization` 与公开读 CORS 头。

```json
{
  "id": "learner-01-lijiehan-06",
  "learner_id": "learner-01-lijiehan",
  "learner_slug": "lijiehan",
  "learner_name": "学员 learner-01-lijiehan",
  "class_id": "ai-programming-1",
  "class_name": "AI编程班",
  "title": "连连看 ONET · 量潮 2.0",
  "state": "已完成",
  "url": "https://example.com/lianliankan",
  "action": "打开作品 →",
  "slug": "lianliankan-onet",
  "hosted_url": "/learners/lijiehan/portfolios/lianliankan-onet/content/index.html",
  "content_kind": "html",
  "entry_path": "index.html",
  "snapshot_at": "2026-12-28T00:00:00Z",
  "version": "v1",
  "link_status": "alive",
  "last_checked_at": "2026-12-28T01:00:00Z"
}
```

相关错误码：`learner_not_found`、`portfolio_not_found`。

### GET /admin/artifacts/gitea/health

管理员核对只读 Gitea 接入。未登录 401 `authorization_required`；非管理员 403 `admin_required`。provider 用环境变量 `GITEA_API_BASE` / `GITEA_TOKEN` / `GITEA_ORG`（默认 `quanttide-class`）访问课堂社区 Gitea 的只读接口（`GET /api/v1/user` 与 `GET /api/v1/orgs/{org}/repos`）；不创建或修改远端仓库。

未配置凭据返回 503 `gitea_not_configured`；Gitea 不可达或 token 无效返回 502 `gitea_unavailable`。成功返回 200：

```json
{
  "configured": true,
  "org": "quanttide-class",
  "login": "qtcloud-learn-bot",
  "is_admin": false,
  "repo_count": 16
}
```

### POST /admin/artifacts/align-gitea

管理员对齐作品与课堂社区 Gitea 仓库。未登录 401 `authorization_required`；非管理员 403 `admin_required`。provider 读取组织仓库列表，按显式对照表（`src/provider/internal/gitea/legacy.go`：作品 id → 仓库名）把空 `proposal_ref` 写为 `quanttide-class/<repo>`；已有非空值一律保留，不改远端。显式对照表未覆盖的作品列入 `unmapped`，仓库不存在的列入 `repo_missing`，已有不同 `proposal_ref` 的列入 `preserved`。幂等可重复调用；未配置凭据 503 `gitea_not_configured`，Gitea 不可访问 502 `gitea_unavailable`。

```json
{
  "org": "quanttide-class",
  "repos": 16,
  "updated": 16,
  "already_linked": 0,
  "unmapped": ["learner-04-mengjinman-02"]
}
```

### POST /admin/artifacts/check-links

管理员触发一轮外链 HTTP 外壳探测。未登录 401 `authorization_required`；非管理员 403 `admin_required`。请求体可选：`{"ids":["a-1"]}` 只探测指定作品，空对象/空体探测全部作品。响应 `{total, alive, dead, unknown}` 为本轮计数；探测结果回写 `link_status`、`last_checked_at`、`check_detail`（不改变 `state`）。

`source_url` 为空时回退 `url`；相对 URL（`/works/...`）跳过并记 `unknown`；单请求 3–5 秒、并发 4–6、整体时限 ≤45 秒；SSRF 防护拒绝回环/链路本地/RFC1918 与重定向内网地址；只记录 HTTP 外壳可达性，不保证浏览器可玩。进程内防重入，重复触发返回 409 `check_links_in_progress`。请求体非法 400 `invalid_body`，指定作品不存在 404 `artifact_not_found`，空 id 400 `id_required`。

### POST /admin/artifacts/check-content

管理员触发一轮仓内作品依赖完整性巡检（对外可读面未变；缺陷由管理员修复仓后重跑）。未登录 401 `authorization_required`；非管理员 403 `admin_required`；Gitea 未配置 503 `gitea_not_configured`。请求体与 `check-links` 同形：`{"ids":["a-1"]}` 只巡检指定作品，空对象/空体巡检全部作品。进程内防重入，重复触发 409 `check_content_in_progress`。

对每个作品：`proposal_ref` 为空记 `skipped`；`missing_entry` 表示文件树里缺 `entry_path`（缺省 `index.html`）；`missing_dependency` 表示入口或它引用的 HTML/JS/CSS 有相对路径不在文件树里（`missing` 列出缺的路径，最多 5 条）；`unreadable` 表示坐标非法、文件树不可读或超时。判断基于静态文本匹配，不执行脚本。

依赖提取：`<script src>` / `<link href>` / `<img src>`（含 iframe/source/audio/video）、JS `import ... from '…'`、`export … from '…'`、动态 `import('…')`、`fetch('…')`、CSS `url(...)` 与 `@import`；剥离 `?query` / `#hash`，跳过 `http(s):` / `data:` / `mailto:` / 锚点 / 协议相对地址，`./` 与 `../` 按当前文件目录解析，越界路径丢弃；`JS/HTML/CSS` 依赖继续向下检查（单作品最多 40 个文件）。

响应 `{total, ok, missing_entry, missing_dependency, unreadable, skipped, items?}`；`items` 仅列出非 `ok` / 非 `skipped` 的作品（含 `status`、`missing`、`detail`）。巡检结论回写可选字段 `content_check`（字符串：`ok`、`skipped`、`missing_entry: index.html (n=1)`、`missing_dependency: engine.mjs, decor.mjs (n=2)`、`unreadable: <原因>` 之类），零值兼容，**不进入匿名公开投影**；不改变 `link_status/check_detail/state`。55 秒时限（网关/FC 60 秒内留余量）、并发 4。

### GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}

公开作品内容入口：按请求从 Gitea 的 `proposal_ref` 仓库读取 raw 文件并返回。解析流程：workspace `learnerSlug` → 学员 → `workSlug` → 作品 → `proposal_ref`（`quanttide-class/<repo>`）→ Gitea raw `path`。`path` 为空时取 `entry_path`（缺省 `index.html`）。响应带按扩展名确定的 `Content-Type`、`Cache-Control: public, max-age=30` 与 `X-Content-Type-Options: nosniff`；不落 OSS/CDN/函数盘，不暴露 `README.md`/`SOURCE.txt`，拒绝 `..` 路径。

学员/作品不存在 404 `learner_not_found` / `portfolio_not_found`；作品无合法 Gitea 坐标、文件不存在或为禁止路径 404 `content_not_found`；Gitea 未配置 503 `gitea_not_configured`；Gitea 不可用 502 `gitea_unavailable`。

## 健康检查

### GET /healthz

无需鉴权。返回 200 与纯文本 `ok`，响应不是 JSON。

## 运行与配置

服务端通过环境变量选择持久化后端与身份云基址：

- `PORT`：监听端口，缺省 `8080`。
- `QTCLOUD_LEARN_API_BASE_URL`：API 网关基址，用于派生身份云基址，缺省 `https://api.quanttide.com`。
- `OSS_BUCKET`：非空时使用 OSS 持久化，适配不持久化实例盘的生产环境。
- `OSS_ENDPOINT`、`OSS_KEY_PREFIX`、`ALIYUN_ACCESS_KEY_ID`、`ALIYUN_ACCESS_KEY_SECRET`：OSS 后端使用的端点、键前缀与凭证。
- `DATA_DIR`：`OSS_BUCKET` 为空且此项非空时使用本地 JSON 文件持久化，适用于开发与测试。
- `GITEA_API_BASE`、`GITEA_TOKEN`、`GITEA_ORG`：课堂社区 Gitea 只读接入；前两者同时非空才启用，`GITEA_ORG` 缺省 `quanttide-class`。只读机器账号为 `qtcloud-learn-bot`（组织只读团队 `readers`），PAT 仅含 `read:repository`、`read:organization`、`read:user`；凭据由部署环境变量注入，不进仓库。适配层 `qtcloud-gitea` 网关落地前，这是显式的临时直连缺口。

`OSS_BUCKET` 与 `DATA_DIR` 都为空时使用纯内存存储，进程重启后数据丢失。持久化按单实例部署设计：快照表是进程内缓存、整表覆盖写，多实例之间不共享实时状态，不要以多实例同时读写同一批数据。

存量快照迁移与数据体检由 `cmd/migrate` 完成，读写后端与 provider 同源：`artifact-refs` 把单值 `artifact_ref` 迁为一元 `artifact_refs` 列表（缺省演练，`-apply` 写回），`portfolio-slugs` 为作品补 `slug`（17 件显式对照表）、初始 `link_status=unknown` 与 `source_url=url` 镜像（已有非空值不覆盖；字段为空或旧快照安全兼容），`gitea-refs` 读取 `GITEA_API_BASE` / `GITEA_TOKEN` 所列组织仓库并把作品 `proposal_ref` 对齐为 `quanttide-class/<repo>`（缺省演练，`-apply` 写回；已有非空值保留；仓库缺失/未映射在报告中计数），`content-refs` 读取 Gitea 仓库树并回填 `content_kind`/`entry_path`/`hosted_url`（需 `CONTENT_BASE_URL`，缺省演练），`user-ids` 体检 `user_id` 重复映射并在存在重复时以退出码 1 结束。`-apply` 可写在子命令前后（如 `migrate portfolio-slugs -apply`）。

## 作品内容合同

`LearnArtifact.content_kind`（`html`/`image`/`video`/`link`）与 `entry_path`；`hosted_url` 指向 provider 内容端点，`GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}` 按请求从 Gitea 读取文件返回，不复制、不落 OSS/CDN。字段与投影约束以本节字段定义为准，读取、渲染与巡检机制见 [作品托管与公开档案](../dev-guide/portfolio-hosting.md)。

## 现行遗留与 v0.2.0 口径差异

以下契约仍在现行实现中，但与 v0.2.0 的口径不一致，按 [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md) 随旧契约退出；现状见 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md)。它们不得被写成 v0.2.0 目标能力，何时下线由发布闸门与用户发令决定。

- 提交评审：`PATCH` 或 `POST /submissions/{id}/review` 的 `review_state` / `review_note`；学习云不做评审，评审与发布治理归 devops 领域。
- 课时完成度：`POST/GET /enrollments/{enrollmentId}/progress`；学习云不保存课程结构，课时与课堂活动归课程云。
- `Class.course` 与班级展示投影 `signup` / `note` / `sections`：v0.2.0 起班级不绑定课程，不存课时外键。
- `POST /classes/{id}/enrollments` 由登录用户登记本人学籍：学籍由班级管理员与平台管理员以名单方式维护，口径见根 `CONTRIBUTING.md` 与 [班级工作空间与领域模型](../dev-guide/class-workspace.md)。

## 规划中与后续

以下条目按 [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md) 跟踪，尚未合入路由的端点不可调用；实现并合入路由后再移入正式章节。

- 旧权限接口 `/memberships`、`/me/memberships` 及上一代班级成员字段已在 v0.2.0-alpha.1 删除，旧路径返回 404。
- 巡检调度器、离线批量巡检与聚合统计不属于 v0.2.0 正式版必需项，另见后续版本规划。

## 相关文档

- [产品介绍](../intro/index.md) · [用户指南](../user-guide/index.md) · [开发指南](../dev-guide/index.md)
- [班级工作空间与领域模型](../dev-guide/class-workspace.md) · [四端边界与数据访问](../dev-guide/scope-boundaries.md) · [作品托管与公开档案](../dev-guide/portfolio-hosting.md)
- [provider README](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/README.md) · [provider TODO](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/TODO.md) · [CHANGELOG](https://github.com/quanttide/qtcloud-learn/blob/main/src/provider/CHANGELOG.md)
