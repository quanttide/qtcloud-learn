# qtcloud-learn-lite

量潮学习云的学习者公开档案展示端。一个地址只对应一位学习者，无需登录、只读，承载学习档案的四区信息架构：产出、考核记录、学习轨迹、能力画像。

管理动作（成果仓库、学员管理、归档与状态）在 Studio 进行，Lite 只做公开展示。当前只有产出区接入真实作品，其余三区保留空态，不填假数据。

部署走 `.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 `qtcloud-learn-lite` + CDN `lite.learn.cloud.quanttide.com`）。

## 开发

```bash
npm install
npm test        # vitest
npm run lint    # eslint
npm run build   # tsc -b && vite build
```

## 结构

```
src/
├── profile.ts   # 公开档案类型 + 学习云取数与组装
├── learners.seed.json # 首批导入/测试用的静态快照（页面运行不读）
├── App.tsx      # 单页：页眉 → 学习者卡 → 四区骨架 → 页脚
├── App.css      # 档案页样式（学习者卡、四区、作品网格、状态色）
├── App.test.tsx # 单学习者、四区空态、作品外链与内部备注不可见断言
└── public/works/ # 没有外链的作品图（文件名用学员 id）
```

## 数据面

公开读接口为 `GET /learners/{id}` 与 `GET /artifacts?learner_id={id}`。地址参数 `?learner=<id>` 指定学习者，缺省取 `GET /learners` 返回列表的第一位。`VITE_QTCLOUD_LEARN_API_BASE_URL` 可覆盖基址，缺省走 `https://api.quanttide.com/qtcloud-learn`。

公开学员卡只展示 `id`、`name`、`badge`、`bio`，不展示内部备注 `note`。作品采用学习管理标准的状态文案，只是展示文案，不参与公开判定；是否公开由后续的档案发布授权模型决定。`src/learners.seed.json` 仅用于首批导入与测试夹具，页面运行不读。

## 许可

随仓库 [Apache-2.0](../../LICENSE)。
