// 期次视图：班级列表按 term 分组，phase 归档的班只读展示。

import 'package:flutter/material.dart';

import '../../models/admin_class.dart';
import '../admin_api.dart';

class TermsPage extends StatefulWidget {
  const TermsPage({super.key, required this.api});

  final AdminApi api;

  @override
  State<TermsPage> createState() => _TermsPageState();
}

class _TermsPageState extends State<TermsPage> {
  List<AdminClass>? _classes;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final rows = await widget.api.fetchClasses();
      if (mounted) setState(() => _classes = rows);
    } catch (e) {
      if (mounted) setState(() => _error = '加载班级期次失败：$e');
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
    final classes = _classes;
    if (classes == null) {
      return const Center(child: CircularProgressIndicator());
    }
    final grouped = <String, List<AdminClass>>{};
    for (final c in classes) {
      grouped.putIfAbsent(c.termLabel, () => []).add(c);
    }
    final terms = grouped.keys.toList()..sort();
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text('期次视图', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text('班级按期次分组；已归档班级只读展示。', style: TextStyle(color: Colors.grey[600])),
        const SizedBox(height: 12),
        if (classes.isEmpty)
          const Card(
            child: Padding(padding: EdgeInsets.all(20), child: Text('暂无班级')),
          ),
        for (final term in terms)
          Card(
            key: Key('term-group-$term'),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          '期次：$term',
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                      ),
                      Text('${grouped[term]!.length} 个班'),
                    ],
                  ),
                  const Divider(),
                  for (final c in grouped[term]!)
                    ListTile(
                      key: Key('term-class-${c.id}'),
                      dense: true,
                      contentPadding: EdgeInsets.zero,
                      title: Text(c.displayName),
                      subtitle: Text(
                        '${c.id}　状态：${c.status}　阶段：${c.phaseLabel}',
                      ),
                      trailing: c.isArchived
                          ? const Chip(label: Text('已归档 · 只读'))
                          : Text(c.phaseLabel),
                    ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}
