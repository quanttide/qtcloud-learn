// 作业循环工作台：选班级 → 布置作业 → 选一份作业查看原生学籍对账结果。
// 对账由 provider 按本班学籍名单（Enrollment）与提交记录计算，不粘贴名单/提交。

import 'package:flutter/material.dart';

import '../../models/assignment.dart';
import '../assignment_api.dart';

class AssignmentBoardPage extends StatefulWidget {
  const AssignmentBoardPage({
    super.key,
    required this.api,
    required this.classIds,
    this.initialClassId,
  });

  final AssignmentApi api;
  final List<String> classIds;
  final String? initialClassId;

  @override
  State<AssignmentBoardPage> createState() => _AssignmentBoardPageState();
}

class _AssignmentBoardPageState extends State<AssignmentBoardPage> {
  late String _classId =
      widget.initialClassId ??
      (widget.classIds.isNotEmpty ? widget.classIds.first : '');

  final _titleCtrl = TextEditingController();

  bool _busy = false;
  String? _error;
  ReconcileSummary? _summary;
  String? _summaryTitle;
  List<ReconcileException> _exceptions = const [];
  String? _reconcilingId;
  List<Assignment> _assignments = const [];
  bool _loadingAssignments = false;

  @override
  void initState() {
    super.initState();
    if (_classId.isNotEmpty) _loadAssignments();
  }

  @override
  void dispose() {
    _titleCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadAssignments() async {
    setState(() => _loadingAssignments = true);
    try {
      final rows = await widget.api.listByClass(_classId);
      if (mounted) setState(() => _assignments = rows);
    } catch (_) {
      // 列表失败不阻断布置；核对按钮只对已加载作业可用。
    } finally {
      if (mounted) setState(() => _loadingAssignments = false);
    }
  }

  void _switchClass(String? id) {
    if (id == null || id == _classId) return;
    setState(() {
      _classId = id;
      _summary = null;
      _summaryTitle = null;
      _exceptions = const [];
      _error = null;
    });
    _loadAssignments();
  }

  Future<void> _createAssignment() async {
    final title = _titleCtrl.text.trim();
    if (title.isEmpty) {
      _snack('请填写作业标题');
      return;
    }
    setState(() => _busy = true);
    try {
      await widget.api.create(classId: _classId, title: title);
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
      if (mounted) {
        setState(() {
          _summary = s;
          _summaryTitle = assignment.title;
          _exceptions = exceptions;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _summary = null;
          _summaryTitle = null;
          _exceptions = const [];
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
            '2. 在本班作业列表里点要核对的作业「查看核对」。\n'
            '3. 系统按本班学籍名单与本人账号提交记录算出已交 / 未交 / 名单外，不需要粘贴名单或提交记录。\n'
            '4. 同一人多次提交只按最新计；在「例外处理」区逐条选择结论、填备注并保存（会留操作者与时间）。\n'
            '5. 按未交催交，人工确认名单外。\n\n'
            '完整图文指南见仓内：\n'
            'src/studio/doc/guide/committee-assignment.md\n\n'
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
          Row(
            children: [
              const Text('班级：'),
              const SizedBox(width: 8),
              Expanded(
                child: DropdownButton<String>(
                  isExpanded: true,
                  value: widget.classIds.contains(_classId) ? _classId : null,
                  hint: const Text('选择班级'),
                  items: [
                    for (final c in widget.classIds)
                      DropdownMenuItem(value: c, child: Text(c)),
                  ],
                  onChanged: _busy ? null : _switchClass,
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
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
                [if (a.dueAt.isNotEmpty) '截止 ${a.dueAt}', a.status].join('　'),
              ),
              trailing: OutlinedButton(
                key: Key('reconcile-${a.id}'),
                onPressed: _reconcilingId == null ? () => _reconcile(a) : null,
                child: Text(_reconcilingId == a.id ? '核对中…' : '查看核对'),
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
