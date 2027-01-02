// 班级工作空间 · 学生页：以当前班级 Enrollment 学籍名单为权威。
// 作品/成果不在这里入口，统一在「练习」详情中查看；每位学员可看资格与历史。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../exam_api.dart';
import '../../models/class_enrollment.dart';
import '../../models/exam.dart';
import '../../models/learner.dart';

class LearnersPage extends StatefulWidget {
  const LearnersPage({
    super.key,
    required this.api,
    required this.classId,
    this.examApi,
  });

  final AdminApi api;
  final String classId;
  final ExamApi? examApi;

  @override
  State<LearnersPage> createState() => _LearnersPageState();
}

class _LearnersPageState extends State<LearnersPage> {
  List<ClassEnrollment>? _enrollments;
  Map<String, Learner> _learners = const {};
  Map<String, List<Entitlement>> _entitlements = const {};
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant LearnersPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.classId != widget.classId) {
      setState(() {
        _enrollments = null;
        _learners = const {};
        _entitlements = const {};
        _error = null;
      });
      _load();
    }
  }

  Future<void> _load() async {
    if (widget.classId.isEmpty) {
      setState(() => _error = '尚未选择班级工作空间');
      return;
    }
    try {
      final results = await Future.wait<dynamic>([
        widget.api.fetchClassEnrollments(widget.classId),
        widget.api.fetchLearners().catchError((_) => <Learner>[]),
      ]);
      final enrollments = results[0] as List<ClassEnrollment>;
      final learners = results[1] as List<Learner>;
      final learnersById = {for (final l in learners) l.id: l};
      final entitlements = <String, List<Entitlement>>{};
      if (widget.examApi != null) {
        await Future.wait([
          for (final e in enrollments)
            () async {
              final slug = learnersById[e.learnerId]?.slug ?? '';
              if (slug.isEmpty) {
                entitlements[e.learnerId] = const [];
                return;
              }
              try {
                entitlements[e.learnerId] = await widget.examApi!
                    .listLearnerEntitlements(slug);
              } catch (_) {
                entitlements[e.learnerId] = const [];
              }
            }(),
        ]);
      }
      if (!mounted) return;
      setState(() {
        _enrollments = enrollments;
        _learners = learnersById;
        _entitlements = entitlements;
        _error = null;
      });
    } catch (e) {
      if (mounted) {
        setState(() => _error = '加载班级学籍失败：$e');
      }
    }
  }

  String _learnerLabel(String id) {
    final learner = _learners[id];
    if (learner == null) return id;
    return learner.displayName;
  }

  String _learnerSlug(String id) => _learners[id]?.slug ?? '';

  String _entitlementSummary(String learnerId) {
    final rows = _entitlements[learnerId] ?? const <Entitlement>[];
    if (rows.isEmpty) return '暂无有效资格';
    return rows
        .map(
          (e) =>
              '${e.courseId} · 版本 ${e.courseVersion.isEmpty ? '—' : e.courseVersion} · 通过',
        )
        .join('；');
  }

  Future<void> _showEntitlementHistory(ClassEnrollment e) async {
    final slug = _learnerSlug(e.learnerId);
    if (slug.isEmpty || widget.examApi == null) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(const SnackBar(content: Text('该学员未设公开 slug，无法查询资格')));
      }
      return;
    }
    try {
      final results = await Future.wait<dynamic>([
        widget.examApi!.listLearnerEntitlements(slug),
        widget.examApi!.listEntitlementHistory(slug),
      ]);
      if (!mounted) return;
      final current = results[0] as List<Entitlement>;
      final events = results[1] as List<EntitlementEvent>;
      await showDialog<void>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text('${_learnerLabel(e.learnerId)} · 资格与历史'),
          content: SizedBox(
            width: 560,
            child: SingleChildScrollView(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text('当前有效资格', style: Theme.of(ctx).textTheme.titleMedium),
                  const SizedBox(height: 4),
                  if (current.isEmpty)
                    const Text('暂无有效资格')
                  else
                    for (final ent in current)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 4),
                        child: Text(
                          '课程：${ent.courseId}　考试：${ent.examId}　版本：${ent.courseVersion}　签发：${ent.grantedAt}',
                        ),
                      ),
                  const SizedBox(height: 12),
                  Text('资格历史', style: Theme.of(ctx).textTheme.titleMedium),
                  const SizedBox(height: 4),
                  if (events.isEmpty)
                    const Text('暂无资格事件')
                  else
                    for (final evt in events)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 6),
                        child: Text(
                          '${evt.kind} · ${evt.at} · ${evt.by}${evt.reason.isNotEmpty ? ' · ${evt.reason}' : ''} · 课程 ${evt.courseId} · 考试 ${evt.examId} · 版本 ${evt.courseVersion}',
                        ),
                      ),
                ],
              ),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(ctx).pop(),
              child: const Text('关闭'),
            ),
          ],
        ),
      );
    } catch (err) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('加载学员资格失败：$err')));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 24),
              child: Text(_error!, textAlign: TextAlign.center),
            ),
            const SizedBox(height: 12),
            FilledButton(onPressed: _load, child: const Text('重试')),
          ],
        ),
      );
    }
    final enrollments = _enrollments;
    if (enrollments == null) {
      return const Center(child: CircularProgressIndicator());
    }
    final width = MediaQuery.sizeOf(context).width;
    final padding = width < 600 ? 16.0 : 24.0;
    return ListView(
      padding: EdgeInsets.all(padding),
      children: [
        Text('班级学生', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '以本班学籍名单为准；共 ${enrollments.length} 人。作品请进入「练习」查看；资格与历史见每位学员。',
          style: TextStyle(color: Colors.grey[600]),
        ),
        const SizedBox(height: 16),
        if (enrollments.isEmpty)
          const Card(
            child: Padding(
              padding: EdgeInsets.all(20),
              child: Text('本班暂无学籍学生'),
            ),
          )
        else
          Card(
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: DataTable(
                columns: const [
                  DataColumn(label: Text('学生')),
                  DataColumn(label: Text('学籍标识')),
                  DataColumn(label: Text('备注')),
                  DataColumn(label: Text('资格')),
                ],
                rows: [
                  for (final e in enrollments)
                    DataRow(
                      cells: [
                        DataCell(Text(e.displayName)),
                        DataCell(Text(e.learnerId)),
                        DataCell(
                          Text(
                            _learners[e.learnerId]?.note.isNotEmpty == true
                                ? _learners[e.learnerId]!.note
                                : '—',
                          ),
                        ),
                        DataCell(
                          Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Text(_entitlementSummary(e.learnerId)),
                              const SizedBox(width: 8),
                              TextButton(
                                key: Key('learner-entitlements-${e.learnerId}'),
                                onPressed: () => _showEntitlementHistory(e),
                                child: const Text('资格与历史'),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}
