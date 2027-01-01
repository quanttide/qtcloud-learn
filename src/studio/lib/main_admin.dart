// LMS 管理后台入口（独立构建目标：flutter build web --target=lib/main_admin.dart）。
// 生产：AdminEntry（登录 → 权限分流：平台管理员与班级管理员进班级工作空间 AdminShell，其余无权限）。
// 测试可直接 pump AdminApp（跳过登录，保持既有后台测试稳定）。

import 'package:flutter/material.dart';

import 'admin/admin_api.dart';
import 'admin/assignment_api.dart';
import 'admin/admin_entry.dart';
import 'admin/exam_api.dart';
import 'admin/admin_shell.dart';
import 'admin/auth_store.dart';

void main() {
  runApp(const LearnStudioAdminApp());
}

/// 生产应用：挂载登录/角色守卫。
class LearnStudioAdminApp extends StatelessWidget {
  const LearnStudioAdminApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮学习云 · 班级管理端',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.teal),
        useMaterial3: true,
      ),
      home: AdminEntry(auth: AuthStore()),
    );
  }
}

/// 无登录外壳（测试/预览注入 api）。
class AdminApp extends StatelessWidget {
  const AdminApp({super.key, this.api, this.assignmentApi, this.examApi});

  /// 测试注入替身；生产按 QTCLOUD_LEARN_API_URL 创建。
  final AdminApi? api;
  final AssignmentApi? assignmentApi;
  final ExamApi? examApi;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮学习云 · LMS 后台',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.teal),
        useMaterial3: true,
      ),
      home: AdminShell(
        api: api ?? AdminApi(),
        assignmentApi: assignmentApi,
        examApi: examApi,
      ),
    );
  }
}
