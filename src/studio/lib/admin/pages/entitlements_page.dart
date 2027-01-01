// 资格名单页：按课程列已发资格（GET /entitlements?course=）与未通过者，
// 只读；可查看某学员该课程的资格事件历史（GET /learners/{slug}/entitlements/history）。

import 'package:flutter/material.dart';

import '../../models/exam.dart';
import '../../models/learner.dart';
import '../admin_api.dart';
import '../exam_api.dart';

class _FailedRow {
  const _FailedRow({
    required this.courseId,
    required this.learnerId,
    required this.examId,
    this.gradedAt = '',
  });
  final String courseId;
  final String learnerId;
  final String examId;
  final String gradedAt;
}

class EntitlementsPage extends StatefulWidget {
  const EntitlementsPage({
    super.key,
    required this.api,
    required this.adminApi,
    this.initialCourse = '',
  });

  final ExamApi api;
  final AdminApi adminApi;
  final String initialCourse;

  @override
  State<EntitlementsPage> createState() => _EntitlementsPageState();
}

class _EntitlementsPageState extends State<EntitlementsPage> {
  final _courseCtrl = TextEditingController();
  List<Entitlement> _entitlements = const [];
  List<_FailedRow> _failed = const [];
  Map<String, Learner> _learners = const {};
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _courseCtrl.text = widget.initialCourse;
    _load(widget.initialCourse);
  }

  @override
  void dispose() {
    _courseCtrl.dispose();
    super.dispose();
  }

  Future<void> _load(String course) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final entitlements = await widget.api.listEntitlements(course: course);
      List<Learner> learners = const [];
      try {
        learners = await widget.adminApi.fetchLearners();
      } catch (_) {
        learners = const [];
      }
      final failed = await _loadFailed(course);
      if (!mounted) return;
      setState(() {
        _entitlements = entitlements;
        _failed = failed;
        _learners = {for (final l in learners) l.id: l};
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '加载资格名单失败：$e';
      });
    }
  }

  Future<List<_FailedRow>> _loadFailed(String courseFilter) async {
    final rows = <_FailedRow>[];
    List<Exam> exams = const [];
    try {
      exams = await widget.api.listExams();
    } catch (_) {
      return rows;
    }
    for (final exam in exams) {
      if (courseFilter.isNotEmpty && exam.courseId != courseFilter) continue;
      List<ExamGrade> grades = const [];
      try {
        grades = await widget.api.listGrades(exam.id);
      } catch (_) {
        grades = const [];
      }
      for (final g in grades) {
        if (g.conclusion != 'failed') continue;
        rows.add(
          _FailedRow(
            courseId: exam.courseId,
            learnerId: g.learnerId,
            examId: exam.id,
            gradedAt: g.gradedAt,
          ),
        );
      }
    }
    return rows;
  }

  String _learnerLabel(String id) {
    final learner = _learners[id];
    if (learner == null) return id;
    return learner.displayName;
  }

  String _learnerSlug(String id) {
    final learner = _learners[id];
    if (learner != null && learner.slug.isNotEmpty) return learner.slug;
    return id;
  }

  Future<void> _showHistory(Entitlement ent) async {
    try {
      final events = await widget.api.listEntitlementHistory(
        _learnerSlug(ent.learnerId),
        course: ent.courseId,
      );
      if (!mounted) return;
      await showDialog<void>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text('${_learnerLabel(ent.learnerId)} · 资格历史'),
          content: SizedBox(
            width: 520,
            child: events.isEmpty
                ? const Text('暂无资格事件')
                : SingleChildScrollView(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final e in events)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 8),
                            child: Text(
                              '${e.kind} · ${e.at} · ${e.by}${e.reason.isNotEmpty ? ' · ${e.reason}' : ''} · 考试 ${e.examId} · 版本 ${e.courseVersion}',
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
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('加载资格历史失败：$e')));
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
            FilledButton(
              key: const Key('entitlements-retry'),
              onPressed: () => _load(_courseCtrl.text.trim()),
              child: const Text('重试'),
            ),
          ],
        ),
      );
    }
    final courseIds = <String>{
      for (final e in _entitlements) e.courseId,
      for (final f in _failed) f.courseId,
    }.toList()..sort();
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text('资格名单', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '对外只读：按课程列已发资格与未通过者；资格历史按时间升序。',
          style: TextStyle(color: Colors.grey[600]),
        ),
        const SizedBox(height: 12),
        Row(
          children: [
            Expanded(
              child: TextField(
                key: const Key('entitlements-course-filter'),
                controller: _courseCtrl,
                decoration: const InputDecoration(
                  labelText: '按课程筛选（留空看全部）',
                  isDense: true,
                ),
              ),
            ),
            const SizedBox(width: 8),
            FilledButton(
              key: const Key('entitlements-load'),
              onPressed: _loading ? null : () => _load(_courseCtrl.text.trim()),
              child: const Text('查询'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        if (_loading) const LinearProgressIndicator(),
        if (!_loading && courseIds.isEmpty)
          const Card(
            child: Padding(padding: EdgeInsets.all(20), child: Text('暂无资格记录')),
          ),
        for (final courseId in courseIds)
          Card(
            key: Key('entitlement-course-$courseId'),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '课程：$courseId',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                  const SizedBox(height: 8),
                  Text('已发资格（当前有效）'),
                  if (_entitlements
                      .where((e) => e.courseId == courseId)
                      .isEmpty)
                    const Text('暂无已发资格')
                  else
                    for (final ent in _entitlements.where(
                      (e) => e.courseId == courseId,
                    ))
                      ListTile(
                        key: Key('entitlement-row-${ent.learnerId}'),
                        dense: true,
                        contentPadding: EdgeInsets.zero,
                        title: Text(_learnerLabel(ent.learnerId)),
                        subtitle: Text(
                          '考试：${ent.examId}　版本：${ent.courseVersion}　签发：${ent.grantedAt}',
                        ),
                        trailing: TextButton(
                          key: Key('entitlement-history-${ent.learnerId}'),
                          onPressed: () => _showHistory(ent),
                          child: const Text('查看历史'),
                        ),
                      ),
                  const SizedBox(height: 8),
                  Text('未通过者'),
                  if (_failed.where((f) => f.courseId == courseId).isEmpty)
                    const Text('暂无未通过记录')
                  else
                    for (final f in _failed.where(
                      (f) => f.courseId == courseId,
                    ))
                      Padding(
                        padding: const EdgeInsets.symmetric(vertical: 2),
                        child: Text(
                          '未通过：${_learnerLabel(f.learnerId)}（考试 ${f.examId}${f.gradedAt.isNotEmpty ? ' · ${f.gradedAt}' : ''}）',
                        ),
                      ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}
