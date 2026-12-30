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
    this.source = '',
    this.recordedBy = '',
    this.recordedByName = '',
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

  /// 提交来源：`self` 学员本人提交，`admin` 管理员补录。
  final String source;
  final String recordedBy;
  final String recordedByName;

  String get sourceLabel => source == 'admin' ? '管理员补录' : '本人提交';

  String get operatorLabel =>
      recordedByName.isNotEmpty ? recordedByName : recordedBy;

  /// 来源与操作人一句话，如「管理员补录（操作人 zhangsan）」。
  String get sourceSummary {
    final operator = operatorLabel;
    if (source == 'admin' && operator.isNotEmpty) {
      return '$sourceLabel（操作人 $operator）';
    }
    if (source == 'admin') return '$sourceLabel（操作人未记录）';
    if (operator.isNotEmpty) return '$sourceLabel（账号 $operator）';
    return sourceLabel;
  }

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
    source: (j['source'] ?? '').toString(),
    recordedBy: (j['recorded_by'] ?? '').toString(),
    recordedByName: (j['recorded_by_name'] ?? '').toString(),
  );
}

/// 核对后需要处理的例外（未交/未绑定/名单外）及处理留痕。
class ReconcileException {
  const ReconcileException({
    required this.assignmentId,
    required this.classId,
    required this.learnerId,
    this.learnerName = '',
    this.kind = 'missing',
    this.status = 'open',
    this.resolution = '',
    this.note = '',
    this.handledBy = '',
    this.handledByName = '',
    this.handledAt = '',
    this.latestUrl = '',
  });

  final String assignmentId;
  final String classId;
  final String learnerId;
  final String learnerName;
  final String kind; // missing / unbound / outside_roster
  final String status; // open / handled
  final String resolution; // confirmed / waived / noted
  final String note;
  final String handledBy;
  final String handledByName;
  final String handledAt;
  final String latestUrl;

  bool get isHandled => status == 'handled';

  String get kindLabel => switch (kind) {
    'unbound' => '未绑定账号',
    'outside_roster' => '名单外',
    _ => '未交',
  };

  String get resolutionLabel => switch (resolution) {
    'confirmed' => '已确认',
    'waived' => '豁免',
    'noted' => '备注',
    _ => resolution,
  };

  String get handlerLabel =>
      handledByName.isNotEmpty ? handledByName : handledBy;

  factory ReconcileException.fromJson(Map<String, dynamic> j) =>
      ReconcileException(
        assignmentId: (j['assignment_id'] ?? '').toString(),
        classId: (j['class_id'] ?? '').toString(),
        learnerId: (j['learner_id'] ?? '').toString(),
        learnerName: (j['learner_name'] ?? '').toString(),
        kind: (j['kind'] ?? 'missing').toString(),
        status: (j['status'] ?? 'open').toString(),
        resolution: (j['resolution'] ?? '').toString(),
        note: (j['note'] ?? '').toString(),
        handledBy: (j['handled_by'] ?? '').toString(),
        handledByName: (j['handled_by_name'] ?? '').toString(),
        handledAt: (j['handled_at'] ?? '').toString(),
        latestUrl: (j['latest_url'] ?? '').toString(),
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
