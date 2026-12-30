// 登录后的首页分流（纯函数，便于单测）：
// 平台管理员 → 班级工作空间（全部班级）；有有效班级管理员授权的学习者 → 班级工作空间（仅被授权班级）；
// 其余 → 无权限。

import '../models/admin_grant.dart';

enum HomeKind { adminShell, noAccess }

class HomeDecision {
  const HomeDecision(
    this.kind, {
    this.grants = const [],
    this.platformAdmin = false,
  });
  final HomeKind kind;
  final List<ClassAdminGrant> grants;
  final bool platformAdmin;
}

HomeDecision decideHome({
  required bool platformAdmin,
  required List<ClassAdminGrant> grants,
}) {
  if (platformAdmin) {
    return const HomeDecision(HomeKind.adminShell, platformAdmin: true);
  }
  final active = grants.where((g) => g.isActive).toList();
  if (active.isNotEmpty) {
    return HomeDecision(HomeKind.adminShell, grants: active);
  }
  return const HomeDecision(HomeKind.noAccess);
}
