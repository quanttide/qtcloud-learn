// 班级成员角色/任期模型（对应 provider ClassMembership）。
// 简化模型：班级内只有学生与班级管理员；历史细角色仅用于兼容展示和鉴权。

/// 班级角色中文展示名。
const Map<String, String> kClassRoleLabels = {
  'admin': '班级管理员',
  'monitor': '班级管理员',
  'vice_monitor': '班级管理员',
  'study_committee': '班级管理员',
  'committee': '班级管理员',
  'assistant': '班级管理员',
  'representative': '学生',
  'member': '学生',
};

String classRoleLabel(String role) => kClassRoleLabels[role] ?? role;

class ClassMembership {
  const ClassMembership({
    required this.id,
    required this.classId,
    required this.learnerId,
    required this.role,
    this.duty = const [],
    this.termStart = '',
    this.termEnd = '',
    this.status = 'active',
    this.appointedBy = '',
  });

  final String id;
  final String classId;
  final String learnerId;
  final String role;
  final List<String> duty;
  final String termStart;
  final String termEnd;
  final String status;
  final String appointedBy;

  String get roleLabel => classRoleLabel(role);
  bool get isCurrent => status == 'active' || status == 'appointed';

  /// 历史班委角色与新 admin 统一视为班级管理员。
  bool get isManager => const {
    'admin',
    'monitor',
    'vice_monitor',
    'study_committee',
    'committee',
    'assistant',
  }.contains(role);

  // 兼容旧调用名。
  bool get isCommittee => isManager;

  factory ClassMembership.fromJson(Map<String, dynamic> json) {
    return ClassMembership(
      id: (json['id'] ?? '').toString(),
      classId: (json['class_id'] ?? '').toString(),
      learnerId: (json['learner_id'] ?? '').toString(),
      role: (json['role'] ?? 'member').toString(),
      duty: (json['duty'] is List)
          ? (json['duty'] as List).map((e) => e.toString()).toList()
          : const [],
      termStart: (json['term_start'] ?? '').toString(),
      termEnd: (json['term_end'] ?? '').toString(),
      status: (json['status'] ?? 'active').toString(),
      appointedBy: (json['appointed_by'] ?? '').toString(),
    );
  }
}
