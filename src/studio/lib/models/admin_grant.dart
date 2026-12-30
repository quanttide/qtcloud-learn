// 班级管理员授权（对应 provider ClassAdminGrant）。

class ClassAdminGrant {
  const ClassAdminGrant({
    required this.id,
    required this.classId,
    required this.learnerId,
    this.grantedBy = '',
    this.grantedAt = '',
    this.revokedBy = '',
    this.revokedAt = '',
    this.status = 'active',
  });

  final String id;
  final String classId;
  final String learnerId;
  final String grantedBy;
  final String grantedAt;
  final String revokedBy;
  final String revokedAt;
  final String status;

  bool get isActive => status == 'active';

  String get statusLabel => isActive ? '有效' : '已收回';

  factory ClassAdminGrant.fromJson(Map<String, dynamic> j) => ClassAdminGrant(
    id: (j['id'] ?? '').toString(),
    classId: (j['class_id'] ?? '').toString(),
    learnerId: (j['learner_id'] ?? '').toString(),
    grantedBy: (j['granted_by'] ?? '').toString(),
    grantedAt: (j['granted_at'] ?? '').toString(),
    revokedBy: (j['revoked_by'] ?? '').toString(),
    revokedAt: (j['revoked_at'] ?? '').toString(),
    status: (j['status'] ?? 'active').toString(),
  );
}
