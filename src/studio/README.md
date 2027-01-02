# 学习云 Studio（qtcloud_learn_studio）

量潮学习云的内部班级工作空间客户端，Flutter 编写。平台管理员与班级管理员使用同一个班级工作空间；普通学员访问在 Lite，不在 Studio。

业务规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)，当前版本、部署与线上事实见 [STATUS.md](../../STATUS.md)；固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。

## 业务范围

- 班级工作空间：顶部切换当前班级，空间内导航为 **概览 / 学员 / 练习 / 考试**（平台管理员另有 **设置**，内含管理员授权区块）。
- 班级管理员：在被授权班级内完成作业布置、接收学员在 Lite 提交的作业、补录离线提交、学籍核对、例外处理与作品关联。
- 平台管理员：查看全部班级、管理班级管理员授权（授予 / 收回）、处理跨班与规则外事项。
- 不承载普通学员入口，不做课程内容、研发治理或对外公开页。

## 开发

```bash
flutter pub get
flutter analyze
flutter test
flutter build web --release --target=lib/main_admin.dart --no-web-resources-cdn
flutter run -d chrome --target=lib/main_admin.dart
```

Flutter Web 默认从海外 CDN（www.gstatic.com / fonts.gstatic.com）取 CanvasKit 与字体，国内访问会卡死白屏；构建必须带 `--no-web-resources-cdn`，把资源本地化随产物一起发布，禁止外链资源。字体回退在 `web/flutter_bootstrap.js` 指向本地 `web/fonts/`（Roboto 与 Noto Sans SC 分片子集），不访问外站。

线上部署走 `.github/workflows/deploy-studio.yml`（`studio/*` tag）。操作说明见 [doc/guide/class-workspace.md](doc/guide/class-workspace.md)；现状见 [STATUS.md](../../STATUS.md)。

## 目录

```
lib/admin/          # 登录守卫、班级工作空间、页面与 API 客户端
lib/models/         # 领域模型
lib/main_admin.dart # Studio 生产入口与构建目标
doc/guide/          # 班级工作空间使用指南
test/               # widget 测试
```

