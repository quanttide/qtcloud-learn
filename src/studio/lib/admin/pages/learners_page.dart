// 后台学员管理（对齐学习云 Learner 字段）：
// 一级是学员列表；原作品/成果只读仓库降级为学员模块内二级视图。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/learner.dart';
import 'artifacts_page.dart';

class LearnersPage extends StatefulWidget {
  const LearnersPage({super.key, required this.api});

  final AdminApi api;

  @override
  State<LearnersPage> createState() => _LearnersPageState();
}

class _LearnersPageState extends State<LearnersPage> {
  int _subTab = 0;
  List<Learner>? _learners;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final learners = await widget.api.fetchLearners();
      if (mounted) {
        setState(() {
          _learners = learners;
          _error = null;
        });
      }
    } catch (_) {
      if (mounted) {
        setState(() => _error = '加载学员列表失败，请稍后重试');
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(24, 16, 24, 0),
          child: Align(
            alignment: Alignment.centerLeft,
            child: SegmentedButton<int>(
              segments: const [
                ButtonSegment(
                  value: 0,
                  icon: Icon(Icons.people_outline),
                  label: Text('学员'),
                ),
                ButtonSegment(
                  value: 1,
                  icon: Icon(Icons.inventory_2_outlined),
                  label: Text('作品/成果'),
                ),
              ],
              selected: {_subTab},
              onSelectionChanged: (s) => setState(() => _subTab = s.first),
            ),
          ),
        ),
        Expanded(
          child: _subTab == 0
              ? _buildLearners()
              : ArtifactsPage(api: widget.api),
        ),
      ],
    );
  }

  Widget _buildLearners() {
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!),
            const SizedBox(height: 12),
            FilledButton(onPressed: _load, child: const Text('重试')),
          ],
        ),
      );
    }
    final learners = _learners;
    if (learners == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(24),
      children: [
        Text('学员管理', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 16),
        Card(
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: DataTable(
              columns: const [
                DataColumn(label: Text('学员')),
                DataColumn(label: Text('标识')),
                DataColumn(label: Text('计数')),
                DataColumn(label: Text('备注')),
              ],
              rows: [
                for (final l in learners)
                  DataRow(
                    cells: [
                      DataCell(Text(l.displayName)),
                      DataCell(Text(l.id)),
                      DataCell(Text(l.badge.isEmpty ? '—' : l.badge)),
                      DataCell(Text(l.note.isEmpty ? '—' : l.note)),
                    ],
                  ),
              ],
            ),
          ),
        ),
        if (learners.isEmpty)
          const Padding(
            padding: EdgeInsets.all(16),
            child: Center(child: Text('暂无学员')),
          ),
      ],
    );
  }
}
