/// 班级简要模型（对应 provider GET /classes 的管理壳视图）。
class AdminClass {
  const AdminClass({
    required this.id,
    required this.name,
    this.course = '',
    this.status = '',
  });

  final String id;
  final String name;
  final String course;
  final String status;

  String get displayName => name.isEmpty ? id : name;

  factory AdminClass.fromJson(Map<String, dynamic> json) => AdminClass(
    id: (json['id'] ?? '').toString(),
    name: (json['name'] ?? '').toString(),
    course: (json['course'] ?? '').toString(),
    status: (json['status'] ?? '').toString(),
  );
}
