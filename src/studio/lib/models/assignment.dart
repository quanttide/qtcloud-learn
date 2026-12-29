// 作业循环模型（对应 provider Assignment / Submission / ReconcileSummary）。

class Assignment {
  const Assignment({
    required this.id,
    required this.classId,
    required this.title,
    this.brief = '',
    this.dueAt = '',
    this.status = 'published',
  });

  final String id;
  final String classId;
  final String title;
  final String brief;
  final String dueAt;
  final String status;

  factory Assignment.fromJson(Map<String, dynamic> j) => Assignment(
    id: (j['id'] ?? '').toString(),
    classId: (j['class_id'] ?? '').toString(),
    title: (j['title'] ?? '').toString(),
    brief: (j['brief'] ?? '').toString(),
    dueAt: (j['due_at'] ?? '').toString(),
    status: (j['status'] ?? 'published').toString(),
  );
}

/// 学员本人提交记录（provider Submission 的最小前端视图）。
class SubmissionRecord {
  const SubmissionRecord({
    required this.id,
    required this.assignmentId,
    required this.classId,
    required this.learnerId,
    this.learnerName = '',
    this.url = '',
    this.note = '',
    this.reviewState = 'pending',
    this.submittedAt = '',
  });

  final String id;
  final String assignmentId;
  final String classId;
  final String learnerId;
  final String learnerName;
  final String url;
  final String note;
  final String reviewState;
  final String submittedAt;

  factory SubmissionRecord.fromJson(Map<String, dynamic> j) => SubmissionRecord(
    id: (j['id'] ?? '').toString(),
    assignmentId: (j['assignment_id'] ?? '').toString(),
    classId: (j['class_id'] ?? '').toString(),
    learnerId: (j['learner_id'] ?? '').toString(),
    learnerName: (j['learner_name'] ?? '').toString(),
    url: (j['url'] ?? '').toString(),
    note: (j['note'] ?? '').toString(),
    reviewState: (j['review_state'] ?? 'pending').toString(),
    submittedAt: (j['submitted_at'] ?? '').toString(),
  );
}

class ReconcileRow {
  const ReconcileRow({
    required this.name,
    required this.status,
    this.learnerId = '',
    this.count = 0,
    this.duplicate = false,
    this.latestUrl = '',
  });

  final String learnerId;
  final String name;
  final String status; // submitted / missing / outside_roster
  final int count;
  final bool duplicate;
  final String latestUrl;

  factory ReconcileRow.fromJson(Map<String, dynamic> j) => ReconcileRow(
    learnerId: (j['learner_id'] ?? '').toString(),
    name: (j['name'] ?? '').toString(),
    status: (j['status'] ?? '').toString(),
    count: (j['count'] ?? 0) as int? ?? 0,
    duplicate: j['duplicate'] == true,
    latestUrl: (j['latest_url'] ?? '').toString(),
  );
}

class ReconcileSummary {
  const ReconcileSummary({
    required this.totalRoster,
    required this.submitted,
    required this.missing,
    required this.outsideRoster,
    required this.duplicateNames,
    required this.rows,
  });

  final int totalRoster;
  final int submitted;
  final int missing;
  final int outsideRoster;
  final int duplicateNames;
  final List<ReconcileRow> rows;

  factory ReconcileSummary.fromJson(Map<String, dynamic> j) => ReconcileSummary(
    totalRoster: (j['total_roster'] ?? 0) as int? ?? 0,
    submitted: (j['submitted'] ?? 0) as int? ?? 0,
    missing: (j['missing'] ?? 0) as int? ?? 0,
    outsideRoster: (j['outside_roster'] ?? 0) as int? ?? 0,
    duplicateNames: (j['duplicate_names'] ?? 0) as int? ?? 0,
    rows: ((j['rows'] as List?) ?? const [])
        .whereType<Map<String, dynamic>>()
        .map(ReconcileRow.fromJson)
        .toList(),
  );
}
