// 考试队列页：按考试聚（GET /exams + GET /exams/{id}/submissions + grades），
// 与练习队列分开；每条显示班、课程、窗口、已交轮次、待判条数，以及通过者与资格状态。

import 'package:flutter/material.dart';

import '../../models/admin_class.dart';
import '../../models/exam.dart';
import '../../models/learner.dart';
import '../admin_api.dart';
import '../exam_api.dart';
import 'exam_grade_page.dart';

class _ExamQueueItem {
  _ExamQueueItem({
    required this.exam,
    required this.className,
    required this.submissions,
    required this.grades,
    required this.entitlements,
    required this.learnerNames,
    required this.pendingCount,
  });
  final Exam exam;
  final String className;
  final List<ExamSubmission> submissions;
  final List<ExamGrade> grades;
  final List<Entitlement> entitlements;
  final Map<String, String> learnerNames;
  final int pendingCount;

  List<String> get passedLearnerIds {
    final ids = grades
        .where((g) => g.conclusion == 'passed')
        .map((g) => g.learnerId)
        .where((id) => id.isNotEmpty)
        .toSet()
        .toList();
    ids.sort();
    return ids;
  }
}

class ExamQueuePage extends StatefulWidget {
  const ExamQueuePage({
    super.key,
    required this.api,
    this.adminApi,
    this.classId,
  });

  final ExamApi api;
  final AdminApi? adminApi;
  final String? classId;

  @override
  State<ExamQueuePage> createState() => _ExamQueuePageState();
}

class _ExamQueuePageState extends State<ExamQueuePage> {
  List<_ExamQueueItem> _items = const [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant ExamQueuePage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.classId != widget.classId) {
      setState(() {
        _items = const [];
        _error = null;
      });
      _load();
    }
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      List<AdminClass> classes = const [];
      List<Learner> learners = const [];
      if (widget.adminApi != null) {
        try {
          classes = await widget.adminApi!.fetchClasses();
        } catch (_) {
          classes = const [];
        }
        try {
          learners = await widget.adminApi!.fetchLearners();
        } catch (_) {
          learners = const [];
        }
      }
      final classNames = {for (final c in classes) c.id: c.displayName};
      final learnerNames = {for (final l in learners) l.id: l.displayName};
      final exams = await widget.api.listExams(classId: widget.classId);
      final items = <_ExamQueueItem>[];
      final entitlementsByCourse = <String, List<Entitlement>>{};
      for (final exam in exams) {
        final submissions = await widget.api.listSubmissions(exam.id);
        List<ExamGrade> grades = const [];
        try {
          grades = await widget.api.listGrades(exam.id);
        } catch (_) {
          grades = const [];
        }
        var entitlements = const <Entitlement>[];
        if (exam.courseId.isNotEmpty) {
          if (entitlementsByCourse.containsKey(exam.courseId)) {
            entitlements = entitlementsByCourse[exam.courseId]!;
          } else {
            try {
              entitlements = await widget.api.listEntitlements(
                course: exam.courseId,
              );
            } catch (_) {
              entitlements = const [];
            }
            entitlementsByCourse[exam.courseId] = entitlements;
          }
        }
        final learnerIds = submissions
            .map((s) => s.learnerId)
            .where((id) => id.isNotEmpty)
            .toSet();
        final gradedIds = grades
            .map((g) => g.learnerId)
            .where((id) => id.isNotEmpty)
            .toSet();
        final pending = learnerIds.difference(gradedIds).length;
        items.add(
          _ExamQueueItem(
            exam: exam,
            className: classNames[exam.classId] ?? exam.classId,
            submissions: submissions,
            grades: grades,
            entitlements: entitlements,
            learnerNames: learnerNames,
            pendingCount: pending,
          ),
        );
      }
      if (!mounted) return;
      setState(() {
        _items = items;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '加载考试队列失败：$e';
      });
    }
  }

  String _learnerLabel(_ExamQueueItem item, String id) {
    final name = item.learnerNames[id];
    return name == null || name.isEmpty ? id : name;
  }

  String _entitlementStatus(_ExamQueueItem item, String learnerId) {
    for (final ent in item.entitlements) {
      if (ent.learnerId == learnerId && ent.courseId == item.exam.courseId) {
        return '已发资格（考试 ${ent.examId} · 版本 ${ent.courseVersion} · 签发 ${ent.grantedAt}）';
      }
    }
    return '无有效资格';
  }

  Future<void> _openGrade(_ExamQueueItem item) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ExamGradePage(
          api: widget.api,
          exam: item.exam,
          submissions: item.submissions,
        ),
      ),
    );
    await _load();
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
              key: const Key('exam-queue-retry'),
              onPressed: _load,
              child: const Text('重试'),
            ),
          ],
        ),
      );
    }
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text('考试队列', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '按考试聚合，与练习队列分开；只列考试提交与判定，并给出通过者与资格状态。',
          style: TextStyle(color: Colors.grey[600]),
        ),
        const SizedBox(height: 16),
        if (_items.isEmpty)
          const Card(
            child: Padding(padding: EdgeInsets.all(20), child: Text('暂无考试')),
          )
        else
          for (final item in _items)
            Card(
              key: Key('exam-row-${item.exam.id}'),
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            '课程：${item.exam.courseId}',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                        ),
                        Chip(label: Text(item.exam.status)),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text('班级：${item.className}'),
                    Text('窗口：${item.exam.window.label}'),
                    const SizedBox(height: 4),
                    Wrap(
                      spacing: 12,
                      children: [
                        Text('已交 ${item.submissions.length} 轮次'),
                        Text('待判 ${item.pendingCount} 条'),
                        if (item.exam.courseVersion.isNotEmpty)
                          Text('课程版本：${item.exam.courseVersion}'),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '通过者与资格状态',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    const SizedBox(height: 4),
                    if (item.passedLearnerIds.isEmpty)
                      const Text('暂无通过者')
                    else
                      for (final learnerId in item.passedLearnerIds)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 2),
                          child: Text(
                            '${_learnerLabel(item, learnerId)}：${_entitlementStatus(item, learnerId)}',
                            key: Key('exam-passed-${item.exam.id}-$learnerId'),
                          ),
                        ),
                    const SizedBox(height: 8),
                    Align(
                      alignment: Alignment.centerRight,
                      child: OutlinedButton(
                        key: Key('exam-open-grade-${item.exam.id}'),
                        onPressed: () => _openGrade(item),
                        child: const Text('进入评分'),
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
