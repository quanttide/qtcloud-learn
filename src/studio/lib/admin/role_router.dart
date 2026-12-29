// 登录后的首页分流（纯函数，便于单测）：
// 平台 admin → 现有管理后台；有在任班级角色的学员 → 班委工作台；
// 无班委角色但有学籍 → 学员提交视图；其余 → 无权限。

import '../models/membership.dart';
import '../models/student_enrollment.dart';

enum HomeKind { adminShell, committeeBoard, studentHome, noAccess }

class HomeDecision {
  const HomeDecision(
    this.kind, {
    this.memberships = const [],
    this.enrollments = const [],
  });
  final HomeKind kind;
  final List<ClassMembership> memberships;
  final List<StudentEnrollment> enrollments;
}

HomeDecision decideHome({
  required bool platformAdmin,
  required List<ClassMembership> memberships,
  List<StudentEnrollment> enrollments = const [],
}) {
  if (platformAdmin) {
    return const HomeDecision(HomeKind.adminShell);
  }
  final current = memberships.where((m) => m.isCurrent).toList();
  if (current.isNotEmpty) {
    return HomeDecision(HomeKind.committeeBoard, memberships: current);
  }
  if (enrollments.isNotEmpty) {
    return HomeDecision(HomeKind.studentHome, enrollments: enrollments);
  }
  return const HomeDecision(HomeKind.noAccess);
}
