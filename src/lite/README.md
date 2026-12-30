# qtcloud-learn-lite

量潮学习云的**公开成果橱窗与本班资源访问端**，React + Vite 编写。

业务规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，当前版本、部署与线上事实见 [STATUS.md](../../STATUS.md)；固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。

## 业务范围

- 导航三格：班级 / 作业 / 我的，作业放中间且为默认入口；公开班级与作品清单在班级页，作品不再单独占 Tab。
- 公开成果橱窗：访客浏览公开班级与学员作品，通过稳定链接直接试玩。
- 班级成员访问：用学习云账号登录，且在本班有学籍的学员可读本班共享资源（同学的作品、学员公开档案与班级进度）和本人记录；不能改同学内容，也没有班级管理入口。
- 本人作业提交：学员登录后可为本人在本班的作业填写提交表单（提交链接与可选备注），可再次提交。
- 班级进度：本班共享资源里的每件作业谁交了（由作业与提交事实推出，不含提交链接与来源）；同班内容互相可见、不可互改；提交记录与内部字段只本人、班级管理员与平台管理员可见；不承载班级管理写操作，管理在 Studio / CLI。

## 开发

```bash
npm install
npm run dev      # 本地开发
npm run lint     # eslint
npm test         # vitest
npm run build    # tsc -b && vite build
```

部署走 `.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS + CDN）。当前部署地址、页面现状与已知缺口见 [STATUS.md](../../STATUS.md)。

## 结构

```
src/
├── App.tsx / BottomNav.tsx    # 底部 Tab（班级 / 作业 / 我的）与页面外壳
├── AssignmentPage.tsx         # 作业 tab：本人作业、班级进度与提交表单（默认入口）
├── CatalogPages.tsx           # 班级 tab：公开班级、公开作品清单与班级页
├── MemberPages.tsx            # 我的 tab 与本班共享资源区
├── LoginForm.tsx              # 学习云账号登录
├── auth.ts / memberApi.ts     # 登录态与班级成员访问取数
├── PortfolioPage.tsx          # 作品档案页
├── ProfileViews.tsx           # 档案展示组件
├── contentFetch.ts / profile.ts / router.ts # 公开取数与路由
└── *.test.tsx                 # 导航、公开读、成员访问、本人提交与权限边界测试
```

数据来自 `qtcloud-learn-provider` 的公开与班级成员访问契约；接口基址与取数细节见 `contentFetch.ts` 与 provider API 参考。
