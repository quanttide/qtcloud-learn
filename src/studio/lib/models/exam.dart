// 考试与资格模型（对应 provider /exams 与 /entitlements）。

class ExamWindow {
  const ExamWindow({this.open = '', this.close = ''});
  final String open;
  final String close;

  factory ExamWindow.fromJson(Map<String, dynamic> json) => ExamWindow(
    open: (json['open'] ?? '').toString(),
    close: (json['close'] ?? '').toString(),
  );

  String get label =>
      (open.isEmpty && close.isEmpty) ? '未设窗口' : '$open ~ $close';
}

class Exam {
  const Exam({
    required this.id,
    required this.classId,
    this.courseId = '',
    this.courseVersion = '',
    this.criteriaSource = '',
    this.lessonIds = const [],
    this.attemptsLimit = 1,
    this.window = const ExamWindow(),
    this.status = '',
  });

  final String id;
  final String classId;
  final String courseId;
  final String courseVersion;
  final String criteriaSource;
  final List<String> lessonIds;
  final int attemptsLimit;
  final ExamWindow window;
  final String status;

  factory Exam.fromJson(Map<String, dynamic> json) => Exam(
    id: (json['id'] ?? '').toString(),
    classId: (json['class_id'] ?? '').toString(),
    courseId: (json['course_id'] ?? '').toString(),
    courseVersion: (json['course_version'] ?? '').toString(),
    criteriaSource: (json['criteria_source'] ?? '').toString(),
    lessonIds: (json['lesson_ids'] as List<dynamic>? ?? const [])
        .map((e) => e.toString())
        .toList(),
    attemptsLimit: (json['attempts_limit'] as num?)?.toInt() ?? 1,
    window: json['window'] is Map<String, dynamic>
        ? ExamWindow.fromJson(json['window'] as Map<String, dynamic>)
        : const ExamWindow(),
    status: (json['status'] ?? '').toString(),
  );
}

class ExamSubmission {
  const ExamSubmission({
    required this.id,
    required this.examId,
    required this.learnerId,
    this.step = '',
    this.round = 0,
    this.url = '',
    this.note = '',
    this.submittedAt = '',
  });

  final String id;
  final String examId;
  final String learnerId;
  final String step;
  final int round;
  final String url;
  final String note;
  final String submittedAt;

  factory ExamSubmission.fromJson(Map<String, dynamic> json) {
    final payload = json['payload'] is Map<String, dynamic>
        ? json['payload'] as Map<String, dynamic>
        : const <String, dynamic>{};
    return ExamSubmission(
      id: (json['id'] ?? '').toString(),
      examId: (json['exam_id'] ?? '').toString(),
      learnerId: (json['learner_id'] ?? '').toString(),
      step: (json['step'] ?? '').toString(),
      round: (json['round'] as num?)?.toInt() ?? 0,
      url: (payload['url'] ?? json['url'] ?? '').toString(),
      note: (payload['note'] ?? json['note'] ?? '').toString(),
      submittedAt: (json['submitted_at'] ?? '').toString(),
    );
  }
}

class ExamCheck {
  const ExamCheck({
    required this.criterionId,
    required this.passed,
    this.note = '',
  });

  final String criterionId;
  final bool passed;
  final String note;

  Map<String, dynamic> toJson() => {
    'criterion_id': criterionId,
    'passed': passed,
    if (note.isNotEmpty) 'note': note,
  };

  factory ExamCheck.fromJson(Map<String, dynamic> json) => ExamCheck(
    criterionId: (json['criterion_id'] ?? '').toString(),
    passed: json['passed'] == true,
    note: (json['note'] ?? '').toString(),
  );
}

class ExamGradeHistory {
  const ExamGradeHistory({
    this.checks = const [],
    this.conclusion = '',
    this.grader = '',
    this.gradedAt = '',
  });

  final List<ExamCheck> checks;
  final String conclusion;
  final String grader;
  final String gradedAt;

  factory ExamGradeHistory.fromJson(Map<String, dynamic> json) =>
      ExamGradeHistory(
        checks: (json['checks'] as List<dynamic>? ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(ExamCheck.fromJson)
            .toList(),
        conclusion: (json['conclusion'] ?? '').toString(),
        grader: (json['grader'] ?? '').toString(),
        gradedAt: (json['graded_at'] ?? '').toString(),
      );
}

class ExamGrade {
  const ExamGrade({
    required this.id,
    required this.examId,
    required this.learnerId,
    this.checks = const [],
    this.conclusion = '',
    this.grader = '',
    this.gradedAt = '',
    this.history = const [],
  });

  final String id;
  final String examId;
  final String learnerId;
  final List<ExamCheck> checks;
  final String conclusion;
  final String grader;
  final String gradedAt;
  final List<ExamGradeHistory> history;

  factory ExamGrade.fromJson(Map<String, dynamic> json) => ExamGrade(
    id: (json['id'] ?? '').toString(),
    examId: (json['exam_id'] ?? '').toString(),
    learnerId: (json['learner_id'] ?? '').toString(),
    checks: (json['checks'] as List<dynamic>? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(ExamCheck.fromJson)
        .toList(),
    conclusion: (json['conclusion'] ?? '').toString(),
    grader: (json['grader'] ?? '').toString(),
    gradedAt: (json['graded_at'] ?? '').toString(),
    history: (json['history'] as List<dynamic>? ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(ExamGradeHistory.fromJson)
        .toList(),
  );
}

class Entitlement {
  const Entitlement({
    required this.learnerId,
    required this.courseId,
    required this.examId,
    this.courseVersion = '',
    this.conclusion = '',
    this.grantedAt = '',
    this.expiresAt = '',
  });

  final String learnerId;
  final String courseId;
  final String examId;
  final String courseVersion;
  final String conclusion;
  final String grantedAt;
  final String expiresAt;

  factory Entitlement.fromJson(Map<String, dynamic> json) => Entitlement(
    learnerId: (json['learner_id'] ?? '').toString(),
    courseId: (json['course_id'] ?? '').toString(),
    examId: (json['exam_id'] ?? '').toString(),
    courseVersion: (json['course_version'] ?? '').toString(),
    conclusion: (json['conclusion'] ?? '').toString(),
    grantedAt: (json['granted_at'] ?? '').toString(),
    expiresAt: (json['expires_at'] ?? '').toString(),
  );
}

class EntitlementEvent {
  const EntitlementEvent({
    required this.id,
    required this.learnerId,
    required this.courseId,
    this.examId = '',
    this.courseVersion = '',
    this.kind = '',
    this.conclusion = '',
    this.at = '',
    this.by = '',
    this.reason = '',
  });

  final String id;
  final String learnerId;
  final String courseId;
  final String examId;
  final String courseVersion;
  final String kind;
  final String conclusion;
  final String at;
  final String by;
  final String reason;

  factory EntitlementEvent.fromJson(Map<String, dynamic> json) =>
      EntitlementEvent(
        id: (json['id'] ?? '').toString(),
        learnerId: (json['learner_id'] ?? '').toString(),
        courseId: (json['course_id'] ?? '').toString(),
        examId: (json['exam_id'] ?? '').toString(),
        courseVersion: (json['course_version'] ?? '').toString(),
        kind: (json['kind'] ?? '').toString(),
        conclusion: (json['conclusion'] ?? '').toString(),
        at: (json['at'] ?? '').toString(),
        by: (json['by'] ?? '').toString(),
        reason: (json['reason'] ?? '').toString(),
      );
}

class ExamCriterion {
  const ExamCriterion({
    required this.id,
    required this.title,
    this.gate = false,
  });

  final String id;
  final String title;
  final bool gate;
}

/// 生产实习期末考判据（课程云替身口径，闸门为客户验收 cri-294）。
const kDefaultExamCriteria = <ExamCriterion>[
  ExamCriterion(id: 'cri-294', title: '客户验收', gate: true),
  ExamCriterion(id: 'cri-295', title: '需求理解'),
  ExamCriterion(id: 'cri-296', title: '过程记录'),
  ExamCriterion(id: 'cri-297', title: '交付完整'),
  ExamCriterion(id: 'cri-298', title: '复盘质量'),
  ExamCriterion(id: 'cri-299', title: '可复现性'),
];
