// 管理壳班级页：班级列表 + 进入该班作业核对。
// 班级是学员的容器；完整班级详情/学籍档案后置。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/admin_class.dart';

class ClassesPage extends StatefulWidget {
  const ClassesPage({
    super.key,
    required this.api,
    required this.onOpenAssignments,
  });

  final AdminApi api;
  final ValueChanged<String> onOpenAssignments;

  @override
  State<ClassesPage> createState() => _ClassesPageState();
}

class _ClassesPageState extends State<ClassesPage> {
  List<AdminClass>? _classes;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final classes = await widget.api.fetchClasses();
      if (mounted) {
        setState(() {
          _classes = classes;
          _error = null;
        });
      }
    } catch (_) {
      if (mounted) {
        setState(() => _error = '加载班级列表失败，请稍后重试');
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
    final classes = _classes;
    if (classes == null) {
      return const Center(child: CircularProgressIndicator());
    }
    final width = MediaQuery.sizeOf(context).width;
    final padding = width < 600 ? 16.0 : 24.0;
    return ListView(
      padding: EdgeInsets.all(padding),
      children: [
        Text('班级', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '班级是学员的容器；从这里进入该班作业核对与例外处理。',
          style: TextStyle(color: Colors.grey[600]),
        ),
        const SizedBox(height: 16),
        if (classes.isEmpty)
          const Card(
            child: Padding(padding: EdgeInsets.all(20), child: Text('暂无班级')),
          )
        else
          for (final c in classes)
            Card(
              margin: const EdgeInsets.only(bottom: 12),
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        const Icon(Icons.groups_outlined),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            c.displayName,
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                        ),
                        if (c.status.isNotEmpty)
                          Chip(
                            label: Text(c.status),
                            visualDensity: VisualDensity.compact,
                          ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      [
                        'ID：${c.id}',
                        if (c.course.isNotEmpty) '课程：${c.course}',
                      ].join('　'),
                      style: TextStyle(color: Colors.grey[600], fontSize: 12),
                    ),
                    const SizedBox(height: 12),
                    Align(
                      alignment: Alignment.centerRight,
                      child: FilledButton.icon(
                        key: Key('open-class-assignments-${c.id}'),
                        onPressed: () => widget.onOpenAssignments(c.id),
                        icon: const Icon(Icons.assignment_outlined, size: 18),
                        label: const Text('查看作业'),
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
