// 作业循环工作台：选班级 → 布置作业 → 查看原生学籍核对结果 → 处理例外 → 补录离线提交。
// 核对由 provider 按本班学籍名单（Enrollment）与提交记录计算，不粘贴名单/提交。
// 提交记录标出来源（本人提交 / 管理员补录）；补录从本班学籍名单选学员，不提供自填身份。

import 'package:flutter/material.dart';

import '../../models/assignment.dart';
import '../../models/artifact.dart';
import '../../models/class_enrollment.dart';
import '../admin_api.dart';
import '../assignment_api.dart';

class AssignmentBoardPage extends StatefulWidget {
  const AssignmentBoardPage({
    super.key,
    required this.api,
    required this.classId,
    this.adminApi,
  });

  final AssignmentApi api;
  final AdminApi? adminApi;

  /// 当前班级工作空间 ID；由 AdminShell 顶部切换器统一控制。
  final String classId;

  @override
  State<AssignmentBoardPage> createState() => _AssignmentBoardPageState();
}

class _AssignmentBoardPageState extends State<AssignmentBoardPage> {
  final _titleCtrl = TextEditingController();

  bool _busy = false;
  String? _error;
  ReconcileSummary? _summary;
  String? _summaryTitle;
  String? _summaryAssignmentId;
  List<ReconcileException> _exceptions = const [];
  List<SubmissionRecord> _submissions = const [];
  String? _reconcilingId;
  List<Assignment> _assignments = const [];
  bool _loadingAssignments = false;
  final Map<String, List<LearnArtifact>> _artifactsByAssignment = {};

  @override
  void initState() {
    super.initState();
    if (widget.classId.isNotEmpty) _loadAssignments();
  }

  @override
  void didUpdateWidget(covariant AssignmentBoardPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.classId != widget.classId) {
      _resetClassState();
      if (widget.classId.isNotEmpty) _loadAssignments();
    }
  }

  void _resetClassState() {
    _summary = null;
    _summaryTitle = null;
    _summaryAssignmentId = null;
    _exceptions = const [];
    _submissions = const [];
    _error = null;
    _assignments = const [];
    _artifactsByAssignment.clear();
    _titleCtrl.clear();
  }

  @override
  void dispose() {
    _titleCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadAssignments() async {
    setState(() => _loadingAssignments = true);
    try {
      final rows = await widget.api.listByClass(widget.classId);
      if (mounted) {
        setState(() => _assignments = rows);
      }
      await _loadArtifactsForAssignments(rows);
    } catch (_) {
      // 列表失败不阻断布置；核对按钮只对已加载作业可用。
    } finally {
      if (mounted) setState(() => _loadingAssignments = false);
    }
  }

  Future<void> _loadArtifactsForAssignments(List<Assignment> rows) async {
    final adminApi = widget.adminApi;
    if (adminApi == null) return;
    final next = <String, List<LearnArtifact>>{};
    for (final a in rows) {
      try {
        next[a.id] = await adminApi.fetchArtifacts(
          classId: widget.classId,
          assignmentId: a.id,
        );
      } catch (_) {
        next[a.id] = const [];
      }
    }
    if (mounted) setState(() => _artifactsByAssignment.addAll(next));
  }

  Future<void> _manageArtifacts(Assignment assignment) async {
    final adminApi = widget.adminApi;
    if (adminApi == null) {
      _snack('未配置作品接口');
      return;
    }
    await showDialog<void>(
      context: context,
      builder: (_) => _ArtifactsDialog(
        assignment: assignment,
        classId: widget.classId,
        adminApi: adminApi,
      ),
    );
    await _loadArtifactsForAssignments(_assignments);
  }

  Future<void> _createAssignment() async {
    final title = _titleCtrl.text.trim();
    if (title.isEmpty) {
      _snack('请填写作业标题');
      return;
    }
    setState(() => _busy = true);
    try {
      await widget.api.create(classId: widget.classId, title: title);
      _titleCtrl.clear();
      _snack('已布置：$title');
      await _loadAssignments();
    } catch (e) {
      _snack('布置失败：$e');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _reconcile(Assignment assignment) async {
    setState(() {
      _reconcilingId = assignment.id;
      _error = null;
    });
    try {
      final s = await widget.api.reconcile(assignment.id);
      final exceptions = await widget.api.listExceptions(assignment.id);
      final submissions = await widget.api.listSubmissions(assignment.id);
      if (mounted) {
        setState(() {
          _summary = s;
          _summaryTitle = assignment.title;
          _summaryAssignmentId = assignment.id;
          _exceptions = exceptions;
          _submissions = submissions;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _summary = null;
          _summaryTitle = null;
          _summaryAssignmentId = null;
          _exceptions = const [];
          _submissions = const [];
          _error = '$e';
        });
      }
    } finally {
      if (mounted) setState(() => _reconcilingId = null);
    }
  }

  Future<void> _handleException(ReconcileException item) async {
    final action = await showDialog<_ExceptionAction>(
      context: context,
      builder: (_) => _ExceptionDialog(item: item),
    );
    if (action == null || !mounted) return;
    try {
      await widget.api.handleException(
        assignmentId: item.assignmentId,
        learnerId: item.learnerId,
        resolution: action.resolution,
        note: action.note,
      );
      final exceptions = await widget.api.listExceptions(item.assignmentId);
      if (!mounted) return;
      setState(() => _exceptions = exceptions);
      _snack(
        '已处理：${item.learnerName.isEmpty ? item.learnerId : item.learnerName}',
      );
    } catch (e) {
      if (mounted) _snack('处理失败：$e');
    }
  }

  /// 管理员补录：从本班学籍名单选学员，填链接与可选备注。
  Future<void> _backfill(Assignment assignment) async {
    final adminApi = widget.adminApi;
    if (adminApi == null) {
      _snack('未配置学籍接口');
      return;
    }
    List<ClassEnrollment> roster;
    try {
      roster = await adminApi.fetchClassEnrollments(widget.classId);
    } catch (e) {
      _snack('学籍名单加载失败：$e');
      return;
    }
    if (!mounted) return;
    final input = await showDialog<_BackfillInput>(
      context: context,
      builder: (_) => _BackfillDialog(assignment: assignment, roster: roster),
    );
    if (input == null || !mounted) return;
    try {
      await widget.api.adminCreateSubmission(
        assignmentId: assignment.id,
        learnerId: input.learnerId,
        url: input.url,
        note: input.note,
      );
      _snack('已补录：${input.learnerName}');
      if (_summaryAssignmentId == assignment.id) await _reconcile(assignment);
    } catch (e) {
      if (mounted) _snack('补录失败：$e');
    }
  }

  void _snack(String msg) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  void _showHelp(BuildContext context) {
    showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('作业核对怎么用'),
        content: const SingleChildScrollView(
          child: Text(
            '1. 确认顶部班级选对。\n'
            '2. 在本班作业列表里点要核对的作业「查看核对」；点「作品」查看/关联该作业作品。\n'
            '3. 系统按本班学籍名单与提交记录算出已交 / 未交 / 名单外，不需要粘贴名单或提交记录。\n'
            '4. 同一人多次提交只按最新计；在「例外处理」区逐条选择结论、填备注并保存（会留操作者与时间）。\n'
            '5. 离线交作业的学员用「补录提交」：从本班学籍名单选人，填提交链接与备注，来源记为管理员补录。\n'
            '6. 核对结果下方的「提交记录」会标出每条是本人提交还是管理员补录。\n\n'
            '完整指南见仓内：\n'
            'src/studio/doc/guide/class-workspace.md\n\n'
            '线上入口：https://studio.learn.cloud.quanttide.com',
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(),
            child: const Text('知道了'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('作业核对'),
        actions: [
          IconButton(
            tooltip: '使用帮助',
            icon: const Icon(Icons.help_outline),
            onPressed: () => _showHelp(context),
          ),
        ],
      ),
      body: ListView(
        key: const Key('assignment-board-list'),
        padding: const EdgeInsets.all(16),
        children: [
          _buildCreateCard(),
          const SizedBox(height: 16),
          _buildAssignmentList(),
          if (_error != null) ...[
            const SizedBox(height: 12),
            Text(
              _error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ],
          if (_summary != null) ...[
            const SizedBox(height: 20),
            Text(
              '核对结果 · ${_summaryTitle ?? ''}',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            _SummaryView(summary: _summary!),
            const SizedBox(height: 20),
            Text('例外处理', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            if (_exceptions.isEmpty)
              const Text('本作业没有需要处理的例外')
            else
              for (final item in _exceptions) _exceptionTile(item),
            const SizedBox(height: 20),
            Text('提交记录', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            if (_submissions.isEmpty)
              const Text('本作业还没有提交记录')
            else
              for (final sub in _submissions) _submissionTile(sub),
          ],
          const SizedBox(height: 24),
        ],
      ),
    );
  }

  Widget _buildCreateCard() {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('布置新作业', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: _titleCtrl,
                    decoration: const InputDecoration(
                      labelText: '作业标题（如：第1周 · Issue）',
                      border: OutlineInputBorder(),
                    ),
                    onSubmitted: (_) => _busy ? null : _createAssignment(),
                  ),
                ),
                const SizedBox(width: 12),
                FilledButton(
                  onPressed: _busy ? null : _createAssignment,
                  child: const Text('布置'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _exceptionTile(ReconcileException item) {
    final handled = item.isHandled;
    final details = [
      item.kindLabel,
      if (handled) '已处理：${item.resolutionLabel}' else '待处理',
      if (item.note.isNotEmpty) '备注：${item.note}',
      if (handled) '操作人：${item.handlerLabel}',
      if (handled) '时间：${item.handledAt}',
      if (item.latestUrl.isNotEmpty) '最近提交：${item.latestUrl}',
    ];
    return ListTile(
      key: Key('exception-${item.learnerId}'),
      dense: true,
      leading: Icon(
        handled ? Icons.task_alt : Icons.error_outline,
        color: handled ? Colors.green : Colors.orange,
      ),
      title: Text(item.learnerName.isEmpty ? item.learnerId : item.learnerName),
      subtitle: Text(details.join('　')),
      trailing: OutlinedButton(
        key: Key('exception-handle-${item.learnerId}'),
        onPressed: () => _handleException(item),
        child: Text(handled ? '再处理' : '处理'),
      ),
    );
  }

  Widget _submissionTile(SubmissionRecord sub) {
    final name = sub.learnerName.isEmpty ? sub.learnerId : sub.learnerName;
    final details = [
      sub.sourceSummary,
      if (sub.note.isNotEmpty) '备注：${sub.note}',
      if (sub.submittedAt.isNotEmpty) '时间：${sub.submittedAt}',
    ];
    return ListTile(
      key: Key('submission-${sub.id}'),
      dense: true,
      leading: Icon(
        sub.source == 'admin' ? Icons.edit_note : Icons.person_outline,
      ),
      title: Text(name),
      subtitle: Text(details.join('　')),
      trailing: sub.url.isEmpty
          ? null
          : Text(
              sub.url,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(context).textTheme.bodySmall,
            ),
    );
  }

  Widget _buildAssignmentList() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Text('本班作业', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(width: 8),
            if (_loadingAssignments)
              const SizedBox(
                width: 16,
                height: 16,
                child: CircularProgressIndicator(strokeWidth: 2),
              ),
          ],
        ),
        const SizedBox(height: 8),
        if (_assignments.isEmpty)
          const Text('暂无已布置作业（布置后显示在这里）')
        else
          for (final a in _assignments)
            ListTile(
              dense: true,
              leading: const Icon(Icons.assignment_outlined),
              title: Text(a.title),
              subtitle: Text(
                [
                  if (a.dueAt.isNotEmpty) '截止 ${a.dueAt}',
                  a.status,
                  '作品 ${_artifactsByAssignment[a.id]?.length ?? 0}',
                ].join('　'),
              ),
              trailing: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextButton(
                    key: Key('artifacts-${a.id}'),
                    onPressed: widget.adminApi == null
                        ? null
                        : () => _manageArtifacts(a),
                    child: const Text('作品'),
                  ),
                  const SizedBox(width: 4),
                  TextButton(
                    key: Key('backfill-${a.id}'),
                    onPressed: widget.adminApi == null
                        ? null
                        : () => _backfill(a),
                    child: const Text('补录提交'),
                  ),
                  const SizedBox(width: 4),
                  OutlinedButton(
                    key: Key('reconcile-${a.id}'),
                    onPressed: _reconcilingId == null
                        ? () => _reconcile(a)
                        : null,
                    child: Text(_reconcilingId == a.id ? '核对中…' : '查看核对'),
                  ),
                ],
              ),
            ),
      ],
    );
  }
}

class _SummaryView extends StatelessWidget {
  const _SummaryView({required this.summary});
  final ReconcileSummary summary;

  @override
  Widget build(BuildContext context) {
    final s = summary;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            _StatChip('名单 ${s.totalRoster}', Colors.blueGrey),
            _StatChip('已交 ${s.submitted}', Colors.green),
            _StatChip('未交 ${s.missing}', Colors.redAccent),
            _StatChip('名单外 ${s.outsideRoster}', Colors.orange),
            if (s.duplicateNames > 0)
              _StatChip('重复 ${s.duplicateNames}', Colors.purple),
          ],
        ),
        const SizedBox(height: 12),
        for (final row in s.rows) _ResultTile(row: row),
      ],
    );
  }
}

class _StatChip extends StatelessWidget {
  const _StatChip(this.text, this.color);
  final String text;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Chip(
      label: Text(
        text,
        style: const TextStyle(
          color: Colors.white,
          fontWeight: FontWeight.w600,
        ),
      ),
      backgroundColor: color,
      visualDensity: VisualDensity.compact,
    );
  }
}

class _ExceptionAction {
  const _ExceptionAction(this.resolution, this.note);
  final String resolution;
  final String note;
}

class _ExceptionDialog extends StatefulWidget {
  const _ExceptionDialog({required this.item});
  final ReconcileException item;

  @override
  State<_ExceptionDialog> createState() => _ExceptionDialogState();
}

class _ExceptionDialogState extends State<_ExceptionDialog> {
  String _resolution = 'confirmed';
  final _noteCtrl = TextEditingController();

  @override
  void dispose() {
    _noteCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final item = widget.item;
    final name = item.learnerName.isEmpty ? item.learnerId : item.learnerName;
    return AlertDialog(
      title: Text('处理例外 · $name'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('类型：${item.kindLabel}'),
            const SizedBox(height: 12),
            DropdownButtonFormField<String>(
              key: const Key('exception-resolution'),
              initialValue: _resolution,
              decoration: const InputDecoration(
                labelText: '处理结论',
                border: OutlineInputBorder(),
              ),
              items: const [
                DropdownMenuItem(value: 'confirmed', child: Text('已确认')),
                DropdownMenuItem(value: 'waived', child: Text('豁免')),
                DropdownMenuItem(value: 'noted', child: Text('仅备注')),
              ],
              onChanged: (v) {
                if (v != null) setState(() => _resolution = v);
              },
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('exception-note'),
              controller: _noteCtrl,
              decoration: const InputDecoration(
                labelText: '处理备注（可选）',
                border: OutlineInputBorder(),
              ),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          key: const Key('exception-save'),
          onPressed: () => Navigator.of(
            context,
          ).pop(_ExceptionAction(_resolution, _noteCtrl.text.trim())),
          child: const Text('保存处理'),
        ),
      ],
    );
  }
}

class _ResultTile extends StatelessWidget {
  const _ResultTile({required this.row});
  final ReconcileRow row;

  @override
  Widget build(BuildContext context) {
    final (icon, color, label) = switch (row.status) {
      'submitted' => (Icons.check_circle_outline, Colors.green, '已交'),
      'outside_roster' => (
        Icons.person_add_alt_1_outlined,
        Colors.orange,
        '名单外',
      ),
      _ => (Icons.radio_button_unchecked, Colors.redAccent, '未交'),
    };
    return ListTile(
      dense: true,
      leading: Icon(icon, color: color),
      title: Text(row.name.isEmpty ? '(未命名)' : row.name),
      subtitle: Text(
        [
          label,
          if (row.duplicate) '重复 ${row.count} 次（算最新）',
          if (row.latestUrl.isNotEmpty) row.latestUrl,
        ].where((e) => e.isNotEmpty).join('　'),
      ),
    );
  }
}

class _ArtifactsDialog extends StatefulWidget {
  const _ArtifactsDialog({
    required this.assignment,
    required this.classId,
    required this.adminApi,
  });

  final Assignment assignment;
  final String classId;
  final AdminApi adminApi;

  @override
  State<_ArtifactsDialog> createState() => _ArtifactsDialogState();
}

class _ArtifactsDialogState extends State<_ArtifactsDialog> {
  List<LearnArtifact> _linked = const [];
  List<LearnArtifact> _available = const [];
  String? _selectedId;
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final linked = await widget.adminApi.fetchArtifacts(
        classId: widget.classId,
        assignmentId: widget.assignment.id,
      );
      final all = await widget.adminApi.fetchArtifacts(classId: widget.classId);
      final linkedIds = linked.map((a) => a.id).toSet();
      final available = all
          .where((a) => !linkedIds.contains(a.id) && a.assignmentId.isEmpty)
          .toList();
      if (mounted) {
        setState(() {
          _linked = linked;
          _available = available;
          _selectedId = available.isEmpty ? null : available.first.id;
          _loading = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _loading = false;
          _error = '$e';
        });
      }
    }
  }

  Future<void> _assign(String artifactId) async {
    try {
      await widget.adminApi.setArtifactAssignment(
        artifactId,
        widget.assignment.id,
      );
      await _load();
    } catch (e) {
      if (mounted) {
        setState(() => _error = '$e');
      }
    }
  }

  /// 解除作品与本作业的关联：按作品 id 传空作业号，而不是把作品 id 传空。
  Future<void> _detach(String artifactId) async {
    try {
      await widget.adminApi.setArtifactAssignment(artifactId, '');
      await _load();
    } catch (e) {
      if (mounted) {
        setState(() => _error = '$e');
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('作业作品 · ${widget.assignment.title}'),
      content: SizedBox(
        width: 520,
        child: _loading
            ? const Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()),
              )
            : SingleChildScrollView(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (_error != null)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 8),
                        child: Text(
                          '操作失败：$_error',
                          style: TextStyle(
                            color: Theme.of(context).colorScheme.error,
                          ),
                        ),
                      ),
                    Text(
                      '已关联到本作业',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    const SizedBox(height: 8),
                    if (_linked.isEmpty)
                      const Text('本作业暂无作品')
                    else
                      for (final a in _linked)
                        ListTile(
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          title: Text(a.title),
                          subtitle: Text(
                            [
                              a.learnerId,
                              a.state,
                              a.url,
                            ].where((e) => e.isNotEmpty).join('　'),
                          ),
                          trailing: TextButton(
                            onPressed: () => _detach(a.id),
                            child: const Text('解除'),
                          ),
                        ),
                    const Divider(height: 24),
                    Text(
                      '关联本班作品',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    const SizedBox(height: 8),
                    if (_available.isEmpty)
                      const Text('没有可关联的本班未归属作品')
                    else ...[
                      DropdownButtonFormField<String>(
                        key: const Key('artifact-assign-select'),
                        initialValue: _selectedId,
                        isExpanded: true,
                        decoration: const InputDecoration(
                          labelText: '选择作品',
                          border: OutlineInputBorder(),
                        ),
                        items: [
                          for (final a in _available)
                            DropdownMenuItem(
                              value: a.id,
                              child: Text(
                                '${a.title}（${a.learnerId}）',
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                        ],
                        onChanged: (v) => setState(() => _selectedId = v),
                      ),
                      const SizedBox(height: 8),
                      FilledButton(
                        key: const Key('artifact-assign-button'),
                        onPressed: _selectedId == null
                            ? null
                            : () => _assign(_selectedId!),
                        child: const Text('关联到本作业'),
                      ),
                    ],
                  ],
                ),
              ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('关闭'),
        ),
      ],
    );
  }
}

class _BackfillInput {
  const _BackfillInput({
    required this.learnerId,
    required this.learnerName,
    required this.url,
    required this.note,
  });
  final String learnerId;
  final String learnerName;
  final String url;
  final String note;
}

/// 补录提交对话框：只能从本班学籍名单里选学员（不提供自填身份）。
class _BackfillDialog extends StatefulWidget {
  const _BackfillDialog({required this.assignment, required this.roster});
  final Assignment assignment;
  final List<ClassEnrollment> roster;

  @override
  State<_BackfillDialog> createState() => _BackfillDialogState();
}

class _BackfillDialogState extends State<_BackfillDialog> {
  final _urlCtrl = TextEditingController();
  final _noteCtrl = TextEditingController();
  String? _learnerId;
  String? _hint;

  @override
  void dispose() {
    _urlCtrl.dispose();
    _noteCtrl.dispose();
    super.dispose();
  }

  void _submit() {
    if (_learnerId == null) {
      setState(() => _hint = '请从本班学籍名单选择学员');
      return;
    }
    final url = _urlCtrl.text.trim();
    if (url.isEmpty) {
      setState(() => _hint = '请填写提交链接');
      return;
    }
    final chosen = widget.roster.firstWhere((e) => e.learnerId == _learnerId);
    final name = chosen.name.isEmpty ? chosen.learnerId : chosen.name;
    Navigator.of(context).pop(
      _BackfillInput(
        learnerId: chosen.learnerId,
        learnerName: name,
        url: url,
        note: _noteCtrl.text.trim(),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final roster = widget.roster;
    return AlertDialog(
      title: Text('补录提交 · ${widget.assignment.title}'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text('为离线交作业的本班学员补录提交记录，来源记为「管理员补录」。'),
              const SizedBox(height: 12),
              if (roster.isEmpty)
                const Text('本班还没有学籍名单，无法补录')
              else
                DropdownButtonFormField<String>(
                  key: const Key('backfill-learner-picker'),
                  initialValue: _learnerId,
                  decoration: const InputDecoration(
                    labelText: '学员（来自本班学籍名单）',
                    border: OutlineInputBorder(),
                  ),
                  items: [
                    for (final e in roster)
                      DropdownMenuItem(
                        value: e.learnerId,
                        child: Text(
                          e.name.isEmpty ? e.learnerId : e.name,
                          key: Key('backfill-learner-${e.learnerId}'),
                        ),
                      ),
                  ],
                  onChanged: (v) => setState(() {
                    _learnerId = v;
                    _hint = null;
                  }),
                ),
              const SizedBox(height: 12),
              TextField(
                key: const Key('backfill-url'),
                controller: _urlCtrl,
                decoration: const InputDecoration(
                  labelText: '提交链接',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const Key('backfill-note'),
                controller: _noteCtrl,
                decoration: const InputDecoration(
                  labelText: '备注（选填，如：纸质作业已收）',
                  border: OutlineInputBorder(),
                ),
              ),
              if (_hint != null) ...[
                const SizedBox(height: 8),
                Text(
                  _hint!,
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          key: const Key('backfill-submit'),
          onPressed: roster.isEmpty ? null : _submit,
          child: const Text('补录'),
        ),
      ],
    );
  }
}
