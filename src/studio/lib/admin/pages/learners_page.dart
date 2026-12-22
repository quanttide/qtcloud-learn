// 后台学员管理（对齐学习云 Learner 字段）：
// 学员 / 标识 / 计数 / 备注。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/learner.dart';

class LearnersPage extends StatefulWidget {
  const LearnersPage({super.key, required this.api});

  final AdminApi api;

  @override
  State<LearnersPage> createState() => _LearnersPageState();
}

class _LearnersPageState extends State<LearnersPage> {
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
        DataTable(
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
        if (learners.isEmpty)
          const Padding(
            padding: EdgeInsets.all(16),
            child: Center(child: Text('暂无学员')),
          ),
      ],
    );
  }
}
