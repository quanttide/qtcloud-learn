# 作品托管与公开档案

本文描述学习云公开作品地址、作品内容读取与托管巡检的实现机制。当前部署与线上事实见 [STATUS.md](https://github.com/quanttide/qtcloud-learn/blob/main/STATUS.md)；接口字段与状态码见 [API 参考](../api-references/provider.md)。

## 1. 目标与约束

作品是在课堂中产出的网站、图片或视频。公开页要在国内无门槛打开，同时不把作品源码复制成第二份与源工程分叉的静态副本。采用的方式是：

- lite 提供稳定公开地址与展示壳；
- provider 按请求从课堂社区 Gitea 的对应仓库读取作品文件并返回；
- 公开页直接渲染可交互内容；没有内容或原链接失效时如实说明状态，不伪造可运行版本。

## 2. 公开地址

```text
/learners/<learner-slug>/                             学员主页
/learners/<learner-slug>/portfolios/<work-slug>/      单件作品档案
```

- `learner-slug` 是稳定公开短名，不等于内部 id；内部 id 不作为 URL slug。
- `work-slug` 为 kebab-case（小写字母、数字、连字符），在同一学员下唯一；已公开发布后不复用。
- slug 属于公开投影字段，由 provider 管理；存量数据的映射与校验见 API 参考与迁移命令。

## 3. 作品内容交付

- 作品在 `LearnArtifact` 上用 `proposal_ref` 关联 Gitea 仓库（`quanttide-class/<repo>`）；Gitea 只读接入用只读机器账号，token 只在服务端。
- 公开内容入口为 `GET /learners/{learnerSlug}/portfolios/{workSlug}/content/{path...}`。provider 解析学员 → 作品 → 仓库，读取指定文件并返回正确 `Content-Type`；默认入口取 `entry_path`（缺省 `index.html`）。
- 内容**不复制**到 `lite/public/works/`、OSS 或 CDN；每次按请求读取（允许短 TTL 缓存）。`README.md`、`SOURCE.txt` 等元文件不对内容端点暴露，并拒绝路径穿越。
- 内容类型 `content_kind` 取 `html` / `image` / `video` / `link`（空值按 `link`）；lite 对 HTML 用 `fetch` 取内容后以 `iframe srcdoc` 渲染，图片/视频用 blob URL。原因之一是 FC 默认域名的响应带 attachment 语义；需要自定义域名时另行处理，不改变内容端点。
- 没有合法 Gitea 内容、文件缺失或仍只有第三方外链的作品，公开页回退到外链并标注来源状态；链接已死时提示「原托管已失效，存档待补」。

## 4. 公开投影与字段边界

公开作品投影可包含作品自身展示字段与托管安全子集（`slug`、`hosted_url`、`content_kind`、`entry_path`、`snapshot_at`、`version`、`link_status`、`last_checked_at` 等），由 provider 按身份裁剪。`artifact_refs`、`source_url`、`check_detail`、`proposal_ref`、`publish_ref` 等内部字段不对匿名公开。

`state` 是作品的管理状态文案（自由文案，不枚举），与 `link_status` 的系统巡检状态正交，也不要互相推导。

## 5. 托管管理与巡检

| 端点族 | 动作 |
| :-- | :-- |
| `POST /admin/artifacts/{id}/archive` | 登记 `hosted_url` / `version` / `snapshot_at`；不抓取、不改变 `link_status` |
| `POST /admin/artifacts/check-links` | 批量对 `source_url`（空则回退 `url`）做 HTTP 外壳探测，回写 `link_status / last_checked_at / check_detail`；相对地址跳过；进程内防重入 |
| `POST /admin/artifacts/check-content` | 对仓内作品文件树做入口与依赖完整性巡检，回写 `content_check`；不执行脚本 |
| `GET /admin/artifacts/health` | 返回 `dead / unfixed / no_proposal` 台账与计数 |
| `GET /admin/artifacts/gitea/health`、`POST /admin/artifacts/align-gitea` | 核对只读 Gitea 接入，按显式对照表补 `proposal_ref` |

约束：

- HTTP 探测只说明外壳可达，不等同于浏览器可玩；「可玩」需真实浏览器逐件验收。
- 外链探测加超时、并发与进程内防重入，并对回环/链路本地/内网地址做 SSRF 防护，重定向后也检查。
- `content_check`、`check_detail`、`proposal_ref` 等不进入匿名公开投影。
- 学员作品与班级作业的关联由作品字段 `assignment_id` 表达；公开作品集清单可按 `class_id`、`learner_slug` 与 `limit` 过滤。

## 6. 部署与验证

- lite 的发布走 `.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 静态站 + CDN）；两级路由的深链回退由 lite 的部署配置负责，发布时同时验证刷新与直接分享。
- provider 发布走 `.github/workflows/deploy-provider.yml`；Gitea 只读接入、内容端点与巡检所需环境变量见 [API 参考](../api-references/provider.md) 的运行与配置。
- 验收以真实浏览器打开、核心交互可点为准，不以 `curl 200` 代替可玩性；文档只把已上线端点写入正式契约。

## 相关文档

- [四端边界与数据访问](scope-boundaries.md) · [班级工作空间与领域模型](class-workspace.md)
- [API 参考：作品与托管接口](../api-references/provider.md)
