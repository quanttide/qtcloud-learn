/// 学生作品（对齐学习云 LearnArtifact）。
///
/// state 为状态文案，自由文本，不是状态机，也不用于判定公开。
class LearnArtifact {
  final String id;
  final String learnerId;
  final String classId;
  final String assignmentId;
  final String className;
  final String title;
  final String note;
  final String state;
  final String url;
  final String? action;

  const LearnArtifact({
    required this.id,
    required this.learnerId,
    required this.classId,
    required this.className,
    required this.title,
    required this.note,
    required this.state,
    required this.url,
    this.assignmentId = '',
    this.action,
  });

  factory LearnArtifact.fromJson(Map<String, dynamic> json) => LearnArtifact(
    id: json['id'] as String? ?? '',
    learnerId: json['learner_id'] as String? ?? '',
    classId: json['class_id'] as String? ?? '',
    assignmentId: json['assignment_id'] as String? ?? '',
    className: json['class_name'] as String? ?? '',
    title: json['title'] as String? ?? '',
    note: json['note'] as String? ?? '',
    state: json['state'] as String? ?? '',
    url: json['url'] as String? ?? '',
    action: json['action'] as String?,
  );

  String get actionLabel => action ?? '打开作品 →';
}
