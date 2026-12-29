// 学员本人学籍（对应 provider GET /enrollments 的 enrollmentView）。
class StudentEnrollment {
  const StudentEnrollment({
    required this.id,
    required this.classId,
    required this.learnerId,
    this.username = '',
    this.createdAt = '',
  });

  final String id;
  final String classId;
  final String learnerId;
  final String username;
  final String createdAt;

  factory StudentEnrollment.fromJson(Map<String, dynamic> j) =>
      StudentEnrollment(
        id: (j['id'] ?? '').toString(),
        classId: (j['class_id'] ?? '').toString(),
        learnerId: (j['learner_id'] ?? '').toString(),
        username: (j['username'] ?? '').toString(),
        createdAt: (j['created_at'] ?? '').toString(),
      );
}

// 班级简要信息（对应 provider GET /classes）。
class StudentClass {
  const StudentClass({required this.id, required this.name, this.status = ''});

  final String id;
  final String name;
  final String status;

  factory StudentClass.fromJson(Map<String, dynamic> j) => StudentClass(
    id: (j['id'] ?? '').toString(),
    name: (j['name'] ?? '').toString(),
    status: (j['status'] ?? '').toString(),
  );
}
