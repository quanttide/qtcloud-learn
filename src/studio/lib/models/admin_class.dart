/// 班级简要模型（对应 provider GET /classes 的管理壳视图）。
class AdminClass {
  const AdminClass({
    required this.id,
    required this.name,
    this.course = '',
    this.status = '',
    this.term = '',
    this.phase = '',
  });

  final String id;
  final String name;
  final String course;
  final String status;
  final String term;
  final String phase;

  String get displayName => name.isEmpty ? id : name;

  /// 期次视图分组标题：空期次归入「未分期」。
  String get termLabel => term.isEmpty ? '未分期' : term;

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
    term: (json['term'] ?? '').toString(),
    phase: (json['phase'] ?? '').toString(),
  );
}
