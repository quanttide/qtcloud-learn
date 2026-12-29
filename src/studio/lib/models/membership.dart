// 班级成员角色/任期模型（对应 provider ClassMembership）。
// 手写容错 fromJson：未知字段与缺字段不抛异常，便于前后端分期上线。

/// 班级内角色的中文展示名。
const Map<String, String> kClassRoleLabels = {
  'monitor': '班长',
  'vice_monitor': '副班长',
  'study_committee': '学习委员',
  'committee': '委员',
  'assistant': '班助',
  'representative': '班级代表',
  'member': '学员',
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
  bool get isCommittee =>
      role == 'monitor' ||
      role == 'vice_monitor' ||
      role == 'study_committee' ||
      role == 'committee';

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
