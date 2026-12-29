/// 班级学籍名单条目（对应 provider GET /classes/{id}/enrollments）。
class ClassEnrollment {
  const ClassEnrollment({
    required this.id,
    required this.learnerId,
    this.name = '',
    this.username = '',
    this.createdAt = '',
  });

  final String id;
  final String learnerId;
  final String name;
  final String username;
  final String createdAt;

  String get displayName => name.isNotEmpty ? name : learnerId;

  factory ClassEnrollment.fromJson(Map<String, dynamic> json) =>
      ClassEnrollment(
        id: (json['id'] ?? '').toString(),
        learnerId: (json['learner_id'] ?? '').toString(),
        name: (json['name'] ?? '').toString(),
        username: (json['username'] ?? '').toString(),
        createdAt: (json['created_at'] ?? '').toString(),
      );
}
