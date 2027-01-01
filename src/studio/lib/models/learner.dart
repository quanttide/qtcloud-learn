/// 学习者（对齐学习云 Learner）。
///
/// 展示字段 `name` / `badge` 服务学员侧投影；`note` 为内部备注，仅管理端可见；
/// 账号资料不在此复制，以 `user_id` 关联身份云。
class Learner {
  final String id;
  final String? userId;
  final String name;
  final String badge;
  final String note;
  final String slug;

  const Learner({
    required this.id,
    this.userId,
    this.name = '',
    this.badge = '',
    this.note = '',
    this.slug = '',
  });

  factory Learner.fromJson(Map<String, dynamic> json) => Learner(
    id: json['id'] as String? ?? '',
    userId: json['user_id'] as String?,
    name: json['name'] as String? ?? '',
    badge: json['badge'] as String? ?? '',
    note: json['note'] as String? ?? '',
    slug: json['slug'] as String? ?? '',
  );

  String get displayName => name.isEmpty ? id : name;
}
