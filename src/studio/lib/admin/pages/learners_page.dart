// 班级工作空间 · 学生页：以当前班级 Enrollment 学籍名单为权威。
// 作品/成果不在这里入口，统一在「作业」详情中查看。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/class_enrollment.dart';
import '../../models/learner.dart';

class LearnersPage extends StatefulWidget {
  const LearnersPage({super.key, required this.api, required this.classId});

  final AdminApi api;
  final String classId;

  @override
  State<LearnersPage> createState() => _LearnersPageState();
}

class _LearnersPageState extends State<LearnersPage> {
  List<ClassEnrollment>? _enrollments;
  Map<String, Learner> _learners = const {};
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
      if (!mounted) return;
      setState(() {
        _enrollments = enrollments;
        _learners = {for (final l in learners) l.id: l};
        _error = null;
      });
    } catch (e) {
      if (mounted) {
        setState(() => _error = '加载班级学籍失败：$e');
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
          '以本班学籍名单为准；共 ${enrollments.length} 人。作品请进入「作业」查看。',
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
