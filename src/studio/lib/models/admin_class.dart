/// 班级简要模型（对应 provider GET /classes 的管理壳视图）。
class AdminClass {
  const AdminClass({
    required this.id,
    required this.name,
    this.course = '',
    this.status = '',
    this.phase = '',
  });

  final String id;
  final String name;
  final String course;
  final String status;
  final String phase;

  String get displayName => name.isEmpty ? id : name;

  String get phaseLabel {
    switch (phase) {
      case 'archived':
        return '已归档';
      case 'closed':
        return '已结业';
      case 'teaching':
        return '教学中';
      default:
        return '教学中';
    }
  }

  bool get isArchived => phase == 'archived';

  factory AdminClass.fromJson(Map<String, dynamic> json) => AdminClass(
    id: (json['id'] ?? '').toString(),
    name: (json['name'] ?? '').toString(),
    course: (json['course'] ?? '').toString(),
    status: (json['status'] ?? '').toString(),
    phase: (json['phase'] ?? '').toString(),
  );
}
