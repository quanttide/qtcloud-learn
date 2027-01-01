// 评分页：进一场考试的一位学员，按判据逐条判定（通过/不通过 + 备注），
// 落 POST /exams/{id}/grades；闸门项未过不得给通过；改判可再提交并显示 history 留痕。

import 'package:flutter/material.dart';

import '../../models/exam.dart';
import '../exam_api.dart';

class ExamGradePage extends StatefulWidget {
  const ExamGradePage({
    super.key,
    required this.api,
    required this.exam,
    required this.submissions,
    this.criteria = kDefaultExamCriteria,
    this.initialLearnerId,
  });

  final ExamApi api;
  final Exam exam;
  final List<ExamSubmission> submissions;
  final List<ExamCriterion> criteria;
  final String? initialLearnerId;

  @override
  State<ExamGradePage> createState() => _ExamGradePageState();
}

class _ExamGradePageState extends State<ExamGradePage> {
  final Map<String, bool> _passed = {};
  final Map<String, TextEditingController> _notes = {};
  String _learnerId = '';
  String _conclusion = 'failed';
  bool _busy = false;
  String? _error;
  ExamGrade? _result;

  List<String> get _learnerIds {
    final ids = widget.submissions
        .map((s) => s.learnerId)
        .where((id) => id.isNotEmpty)
        .toSet()
        .toList();
    ids.sort();
    return ids;
  }

  @override
  void initState() {
    super.initState();
    for (final c in widget.criteria) {
      _passed[c.id] = false;
      _notes[c.id] = TextEditingController();
    }
    final ids = _learnerIds;
    if (widget.initialLearnerId != null &&
        widget.initialLearnerId!.isNotEmpty) {
      _learnerId = widget.initialLearnerId!;
    } else if (ids.isNotEmpty) {
      _learnerId = ids.first;
    }
  }

  @override
  void dispose() {
    for (final ctrl in _notes.values) {
      ctrl.dispose();
    }
    super.dispose();
  }

  void _setAllPassed(bool value) {
    setState(() {
      for (final c in widget.criteria) {
        _passed[c.id] = value;
      }
    });
  }

  Future<void> _submit() async {
    final checks = widget.criteria
        .map(
          (c) => ExamCheck(
            criterionId: c.id,
            passed: _passed[c.id] ?? false,
            note: _notes[c.id]?.text.trim() ?? '',
          ),
        )
        .toList();
    if (_conclusion == 'passed') {
      final gateFailed = widget.criteria.any(
        (c) => c.gate && !(_passed[c.id] ?? false),
      );
      if (gateFailed) {
        setState(() => _error = '闸门项未通过，不得给通过');
        return;
      }
      if (checks.any((c) => !c.passed)) {
        setState(() => _error = '存在未通过项，不得给通过');
        return;
      }
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final grade = await widget.api.submitGrade(
        examId: widget.exam.id,
        learnerId: _learnerId,
        checks: checks,
        conclusion: _conclusion,
      );
      if (!mounted) return;
      setState(() => _result = grade);
    } catch (e) {
      if (mounted) setState(() => _error = '提交失败：$e');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final ids = _learnerIds;
    return Scaffold(
      appBar: AppBar(title: Text('评分 · ${widget.exam.courseId}')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(
            '考试 ${widget.exam.id} · 班级 ${widget.exam.classId} · 窗口 ${widget.exam.window.label}',
            style: TextStyle(color: Colors.grey[700]),
          ),
          const SizedBox(height: 12),
          if (ids.isEmpty)
            const Card(
              child: Padding(
                padding: EdgeInsets.all(16),
                child: Text('这场考试还没有学员提交'),
              ),
            )
          else
            DropdownButtonFormField<String>(
              key: const Key('grade-learner-picker'),
              initialValue: ids.contains(_learnerId) ? _learnerId : ids.first,
              decoration: const InputDecoration(labelText: '评分学员'),
              items: [
                for (final id in ids)
                  DropdownMenuItem(value: id, child: Text(id)),
              ],
              onChanged: (value) {
                if (value == null) return;
                setState(() => _learnerId = value);
              },
            ),
          const SizedBox(height: 8),
          Row(
            children: [
              OutlinedButton(
                key: const Key('grade-all-passed'),
                onPressed: () => _setAllPassed(true),
                child: const Text('全部通过'),
              ),
              const SizedBox(width: 8),
              OutlinedButton(
                key: const Key('grade-all-failed'),
                onPressed: () => _setAllPassed(false),
                child: const Text('全部不通过'),
              ),
            ],
          ),
          const SizedBox(height: 12),
          for (final c in widget.criteria)
            Card(
              key: Key('criterion-card-${c.id}'),
              child: Column(
                children: [
                  SwitchListTile(
                    key: Key('criterion-switch-${c.id}'),
                    value: _passed[c.id] ?? false,
                    onChanged: (value) => setState(() => _passed[c.id] = value),
                    title: Text('${c.title}（${c.id}）${c.gate ? ' · 闸门项' : ''}'),
                    subtitle: Text((_passed[c.id] ?? false) ? '通过' : '不通过'),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                    child: TextField(
                      key: Key('criterion-note-${c.id}'),
                      controller: _notes[c.id],
                      decoration: const InputDecoration(
                        labelText: '备注（可选）',
                        isDense: true,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            children: [
              ChoiceChip(
                key: const Key('conclusion-passed'),
                label: const Text('结论：通过'),
                selected: _conclusion == 'passed',
                onSelected: (_) => setState(() => _conclusion = 'passed'),
              ),
              ChoiceChip(
                key: const Key('conclusion-failed'),
                label: const Text('结论：不通过'),
                selected: _conclusion == 'failed',
                onSelected: (_) => setState(() => _conclusion = 'failed'),
              ),
            ],
          ),
          const SizedBox(height: 8),
          FilledButton(
            key: const Key('grade-submit'),
            onPressed: _busy ? null : _submit,
            child: Text(_busy ? '提交中…' : '提交判定'),
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(
                _error!,
                key: const Key('grade-error'),
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          if (_result != null) ...[
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      '判定结论：${_result!.conclusion == 'passed' ? '通过' : '不通过'}',
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                    const SizedBox(height: 4),
                    Text('评分人：${_result!.grader}'),
                    Text('评分时间：${_result!.gradedAt}'),
                    Text('改判留痕：${_result!.history.length} 条'),
                    for (var i = 0; i < _result!.history.length; i++)
                      Padding(
                        padding: const EdgeInsets.only(top: 4),
                        child: Text(
                          '历史 ${i + 1}：${_result!.history[i].conclusion == 'passed' ? '通过' : '不通过'} · ${_result!.history[i].grader} · ${_result!.history[i].gradedAt}',
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
