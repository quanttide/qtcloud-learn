# qtcloud-learn-lite

量潮学习云的**学员作品合集**——每位作者一个入口，卡内列出他的全部作品与学习记录，链接直接跳转试玩/阅读。页面结构参考作品研讨会的作品合集页，工程遵循同族 `qtcloud-course-lite` 先例（React + Vite + TypeScript + vitest + eslint）。

单页站：页眉（标题 + 使用说明）→ 标签栏（班级、学员两行）→ 学员卡（真名 + 作品计数 + 作品网格，带班级、状态与外链）→ 页脚汇总。班级与学员两个维度叠加生效，标签切的是筛子不是锚点。

部署走 `.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 `qtcloud-learn-lite` + CDN `lite.learn.cloud.quanttide.com`）。

## 署名

署名口径已定（2026-12-07）：学员用真名，不再用代号。作品按班级归类（`AI编程班` / `AI创意班`），班级标签从 `classNames` 取。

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
├── learners.ts  # 学员与作品数据（真名、班级、计数、状态、链接的唯一来源）
├── App.tsx      # 单页：页眉 → 标签栏（班级/学员）→ 学员卡 → 页脚
├── App.css      # 合集页样式（班级与学员标签、学员卡、作品网格、状态色）
├── App.test.tsx # 标签切换与叠加、作品外链、状态计数、页脚汇总断言
└── public/works/ # 没有外链的作品图（文件名用学员 id）
```

## 数据面

契约静态先行：页面只认 `src/learners.ts` 的 `Learner` 形状，数据源当前为仓内静态载荷；provider 的学习档案接通后换数据源，页面不动。没有外链的作品图放 `public/works/`（文件名用代号），原件留在档案仓。

## 许可

随仓库 [Apache-2.0](../../LICENSE)。
