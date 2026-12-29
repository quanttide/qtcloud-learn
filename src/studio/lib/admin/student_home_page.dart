// 学员视图：登录后看本人班级作业，用当前登录账号提交。
// 页面不出现学号/learner_id 输入；身份由 provider 按登录令牌判定。

import 'package:flutter/material.dart';

import '../models/assignment.dart';
import '../models/student_enrollment.dart';
import 'auth_store.dart';
import 'student_api.dart';

class StudentHomePage extends StatefulWidget {
  const StudentHomePage({
    super.key,
    required this.api,
    required this.auth,
    required this.enrollments,
  });

  final StudentApi api;
  final AuthStore auth;
  final List<StudentEnrollment> enrollments;

  @override
  State<StudentHomePage> createState() => _StudentHomePageState();
}

class _StudentHomePageState extends State<StudentHomePage> {
  late String _classId = widget.enrollments.isNotEmpty
      ? widget.enrollments.first.classId
      : '';
  final Map<String, String> _classNames = {};
  final Map<String, TextEditingController> _urlCtrls = {};
  final Map<String, TextEditingController> _noteCtrls = {};
  List<Assignment> _assignments = const [];
  List<SubmissionRecord> _submissions = const [];
  bool _loading = true;
  String? _error;
  String? _busyAssignmentId;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in _urlCtrls.values) {
      c.dispose();
    }
    for (final c in _noteCtrls.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    if (_classId.isEmpty) {
      setState(() => _loading = false);
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      try {
        final classes = await widget.api.fetchClasses();
        for (final c in classes) {
          _classNames[c.id] = c.name;
        }
      } catch (_) {
        // 班级名称只用于展示，失败不阻断本班作业。
      }
      final assignments = await widget.api.fetchAssignments(_classId);
      final submissions = await widget.api.fetchMySubmissions(
        classId: _classId,
      );
      if (!mounted) return;
      setState(() {
        _assignments = assignments;
        _submissions = submissions;
        for (final a in assignments) {
          _urlCtrls.putIfAbsent(a.id, TextEditingController.new);
          _noteCtrls.putIfAbsent(a.id, TextEditingController.new);
        }
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '$e';
      });
    }
  }

  Future<void> _switchClass(String? id) async {
    if (id == null || id == _classId) return;
    setState(() {
      _classId = id;
      _assignments = const [];
      _submissions = const [];
    });
    await _load();
  }

  Future<void> _submit(Assignment assignment) async {
    final url = _urlCtrls[assignment.id]!.text.trim();
    if (url.isEmpty) {
      _snack('请填写提交链接');
      return;
    }
    setState(() => _busyAssignmentId = assignment.id);
    try {
      await widget.api.submit(
        assignmentId: assignment.id,
        url: url,
        note: _noteCtrls[assignment.id]!.text.trim(),
      );
      _urlCtrls[assignment.id]!.clear();
      _noteCtrls[assignment.id]!.clear();
      final submissions = await widget.api.fetchMySubmissions(
        classId: _classId,
      );
      if (!mounted) return;
      setState(() => _submissions = submissions);
      _snack('已提交：${assignment.title}');
    } catch (e) {
      if (mounted) _snack('提交失败：$e');
    } finally {
      if (mounted) setState(() => _busyAssignmentId = null);
    }
  }

  SubmissionRecord? _latestFor(String assignmentId) {
    SubmissionRecord? latest;
    for (final s in _submissions) {
      if (s.assignmentId != assignmentId) continue;
      if (latest == null || s.submittedAt.compareTo(latest.submittedAt) >= 0) {
        latest = s;
      }
    }
    return latest;
  }

  String _className(String classId) {
    final name = _classNames[classId];
    return (name == null || name.isEmpty) ? classId : name;
  }

  void _snack(String msg) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('我的作业'),
        actions: [
          TextButton(onPressed: widget.auth.logout, child: const Text('退出')),
        ],
      ),
      body: Column(
        children: [
          if (widget.enrollments.length == 1)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
              child: Align(
                alignment: Alignment.centerLeft,
                child: Text(
                  _className(_classId),
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
            ),
          if (widget.enrollments.length > 1)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
              child: DropdownButtonFormField<String>(
                initialValue: _classId,
                decoration: const InputDecoration(labelText: '班级'),
                items: widget.enrollments
                    .map(
                      (e) => DropdownMenuItem(
                        value: e.classId,
                        child: Text(_className(e.classId)),
                      ),
                    )
                    .toList(),
                onChanged: _switchClass,
              ),
            ),
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Text(
                '以当前登录账号提交，无需填写学号。',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
          ),
          Expanded(child: _body()),
        ],
      ),
    );
  }

  Widget _body() {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('加载我的作业失败：$_error', textAlign: TextAlign.center),
            const SizedBox(height: 12),
            FilledButton(onPressed: _load, child: const Text('重试')),
          ],
        ),
      );
    }
    if (_assignments.isEmpty) {
      return const Center(child: Text('当前班级还没有布置作业'));
    }
    return ListView.builder(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 24),
      itemCount: _assignments.length,
      itemBuilder: (context, index) => _assignmentCard(_assignments[index]),
    );
  }

  Widget _assignmentCard(Assignment assignment) {
    final latest = _latestFor(assignment.id);
    final busy = _busyAssignmentId == assignment.id;
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    assignment.title,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                Chip(
                  label: Text(latest == null ? '未提交' : '已提交'),
                  visualDensity: VisualDensity.compact,
                ),
              ],
            ),
            if (assignment.brief.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(assignment.brief),
            ],
            if (assignment.dueAt.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                '截止：${assignment.dueAt}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
            if (latest != null && latest.url.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                '最近提交：${latest.url}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
            const SizedBox(height: 10),
            TextField(
              key: Key('student-url-${assignment.id}'),
              controller: _urlCtrls[assignment.id],
              decoration: const InputDecoration(
                labelText: '提交链接',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 8),
            TextField(
              key: Key('student-note-${assignment.id}'),
              controller: _noteCtrls[assignment.id],
              decoration: const InputDecoration(
                labelText: '备注（可选）',
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 10),
            FilledButton(
              key: Key('student-submit-${assignment.id}'),
              onPressed: busy ? null : () => _submit(assignment),
              child: Text(busy ? '提交中…' : '提交作业'),
            ),
          ],
        ),
      ),
    );
  }
}
