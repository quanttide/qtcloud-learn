// 作业循环工作台：选班级 → 布置作业 → 粘贴名单与提交记录 → 名单核对四分类结果。
// beta.1 聚焦「收齐并核对一次作业」；提交评审/公示的更细操作随后续 beta 接入。

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../models/assignment.dart';
import '../assignment_api.dart';
import '../roster_parse.dart';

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
  late String _classId = widget.initialClassId ??
      (widget.classIds.isNotEmpty ? widget.classIds.first : '');

  final _rosterCtrl = TextEditingController();
  final _submissionCtrl = TextEditingController();
  final _titleCtrl = TextEditingController();

  bool _busy = false;
  String? _error;
  ReconcileSummary? _summary;
  List<Assignment> _assignments = const [];
  bool _loadingAssignments = false;

  @override
  void initState() {
    super.initState();
    if (_classId.isNotEmpty) _loadAssignments();
  }

  @override
  void dispose() {
    _rosterCtrl.dispose();
    _submissionCtrl.dispose();
    _titleCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadAssignments() async {
    setState(() => _loadingAssignments = true);
    try {
      final rows = await widget.api.listByClass(_classId);
      if (mounted) setState(() => _assignments = rows);
    } catch (_) {
      // 列表失败不阻断核对主流程。
    } finally {
      if (mounted) setState(() => _loadingAssignments = false);
    }
  }

  void _switchClass(String? id) {
    if (id == null || id == _classId) return;
    setState(() {
      _classId = id;
      _summary = null;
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

  Future<void> _reconcile() async {
    final roster = parseRoster(_rosterCtrl.text);
    final submissions = parseSubmissions(_submissionCtrl.text);
    if (roster.isEmpty) {
      _snack('请先粘贴班级名单（每行一个名字）');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final s = await widget.api.reconcile(
        classId: _classId,
        roster: roster,
        submissions: submissions,
      );
      if (mounted) setState(() => _summary = s);
    } catch (e) {
      setState(() => _error = '$e');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _snack(String msg) {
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
            '2. 在「班级名单」框粘贴名单（每行一个名字，可直接粘飞书整列）。\n'
            '3. 在「提交记录」框粘贴姓名+链接（可含时间）；同一人交多次只按最新计。\n'
            '4. 点「开始核对」，查看已交 / 未交 / 名单外 / 重复。\n'
            '5. 按「未交」催交，人工确认「名单外」和异常姓名（昵称、错别字不会自动匹配）。\n\n'
            '数据只在点核对时发送做一次性计算，不会公开整段名单。\n\n'
            '完整图文指南见仓内：\n'
            'src/studio/doc/guide/committee-assignment.md\n\n'
            '线上入口：https://studio.learn.cloud.quanttide.com',
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.of(ctx).pop(), child: const Text('知道了')),
        ],
      ),
    );
  }

  Future<void> _pasteInto(TextEditingController c) async {
    final data = await Clipboard.getData(Clipboard.kTextPlain);
    if (data?.text != null) {
      c.text = data!.text!;
      setState(() {});
    }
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
          _buildPasteCard(
            title: '① 班级名单',
            hint: '每行一个名字；可直接从飞书表格复制整列',
            controller: _rosterCtrl,
          ),
          const SizedBox(height: 12),
          _buildPasteCard(
            title: '② 提交记录',
            hint: '每行一条，可含姓名、链接、时间；重复提交自动只算最新',
            controller: _submissionCtrl,
          ),
          const SizedBox(height: 16),
          FilledButton.icon(
            onPressed: _busy ? null : _reconcile,
            icon: const Icon(Icons.fact_check_outlined),
            label: Text(_busy ? '核对中…' : '开始核对'),
          ),
          if (_error != null) ...[
            const SizedBox(height: 12),
            Text(_error!, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          ],
          if (_summary != null) ...[
            const SizedBox(height: 20),
            _SummaryView(summary: _summary!),
          ],
          const SizedBox(height: 24),
          _buildAssignmentList(),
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

  Widget _buildPasteCard({
    required String title,
    required String hint,
    required TextEditingController controller,
  }) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(child: Text(title, style: Theme.of(context).textTheme.titleSmall)),
                TextButton.icon(
                  onPressed: () => _pasteInto(controller),
                  icon: const Icon(Icons.content_paste, size: 18),
                  label: const Text('粘贴'),
                ),
                if (controller.text.isNotEmpty)
                  IconButton(
                    tooltip: '清空',
                    icon: const Icon(Icons.clear, size: 18),
                    onPressed: () => setState(() => controller.clear()),
                  ),
              ],
            ),
            const SizedBox(height: 8),
            TextField(
              controller: controller,
              maxLines: 6,
              style: const TextStyle(fontFamily: 'monospace', fontSize: 13),
              decoration: InputDecoration(hintText: hint, border: const OutlineInputBorder()),
            ),
          ],
        ),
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
              const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(strokeWidth: 2)),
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
              subtitle: Text([
                if (a.dueAt.isNotEmpty) '截止 ${a.dueAt}',
                a.status,
              ].join('　')),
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
        Text('核对结果', style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 12),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            _StatChip('名单 ${s.totalRoster}', Colors.blueGrey),
            _StatChip('已交 ${s.submitted}', Colors.green),
            _StatChip('未交 ${s.missing}', Colors.redAccent),
            _StatChip('名单外 ${s.outsideRoster}', Colors.orange),
            if (s.duplicateNames > 0) _StatChip('重复 ${s.duplicateNames}', Colors.purple),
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
      label: Text(text, style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w600)),
      backgroundColor: color,
      visualDensity: VisualDensity.compact,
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
      'outside_roster' => (Icons.person_add_alt_1_outlined, Colors.orange, '名单外'),
      _ => (Icons.radio_button_unchecked, Colors.redAccent, '未交'),
    };
    return ListTile(
      dense: true,
      leading: Icon(icon, color: color),
      title: Text(row.name.isEmpty ? '(未命名)' : row.name),
      subtitle: Text([
        label,
        if (row.duplicate) '重复 ${row.count} 次（算最新）',
        if (row.latestUrl.isNotEmpty) row.latestUrl,
      ].where((e) => e.isNotEmpty).join('　')),
    );
  }
}
