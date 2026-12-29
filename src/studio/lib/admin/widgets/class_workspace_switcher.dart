// 班级工作空间切换器：顶部选择当前班级，驱动学员/作业/概览的上下文。
// 不使用 DataSpace 命名；这是普通 Flutter widget。

import 'package:flutter/material.dart';

import '../../models/admin_class.dart';

class ClassWorkspaceSwitcher extends StatelessWidget {
  const ClassWorkspaceSwitcher({
    super.key,
    required this.classes,
    required this.selectedClassId,
    required this.onChanged,
    this.loading = false,
    this.error,
    this.onRetry,
    this.compact = false,
  });

  final List<AdminClass> classes;
  final String? selectedClassId;
  final ValueChanged<String> onChanged;
  final bool loading;
  final String? error;
  final VoidCallback? onRetry;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    if (error != null) {
      return Row(
        children: [
          const Icon(Icons.error_outline, size: 18, color: Colors.orange),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              error!,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
          if (onRetry != null)
            TextButton(onPressed: onRetry, child: const Text('重试')),
        ],
      );
    }
    if (loading) {
      return const Row(
        children: [
          SizedBox(
            width: 16,
            height: 16,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
          SizedBox(width: 10),
          Text('加载班级工作空间…'),
        ],
      );
    }
    if (classes.isEmpty) {
      return const Text('暂无可用班级');
    }

    final selected = classes.any((c) => c.id == selectedClassId)
        ? selectedClassId
        : classes.first.id;
    final selectedClass = classes.firstWhere(
      (c) => c.id == selected,
      orElse: () => classes.first,
    );

    return Row(
      children: [
        Icon(
          Icons.workspaces_outline,
          size: compact ? 18 : 20,
          color: Theme.of(context).colorScheme.primary,
        ),
        SizedBox(width: compact ? 6 : 8),
        Expanded(
          child: DropdownButtonHideUnderline(
            child: DropdownButton<String>(
              key: const Key('class-workspace-switcher'),
              isExpanded: true,
              value: selected,
              icon: const Icon(Icons.arrow_drop_down),
              style:
                  (compact
                          ? Theme.of(context).textTheme.bodyMedium
                          : Theme.of(context).textTheme.titleMedium)
                      ?.copyWith(fontWeight: FontWeight.w600),
              items: [
                for (final c in classes)
                  DropdownMenuItem(
                    key: Key('class-option-${c.id}'),
                    value: c.id,
                    child: Text(
                      c.displayName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
              ],
              onChanged: (id) {
                if (id != null && id != selected) onChanged(id);
              },
            ),
          ),
        ),
        if (selectedClass.status.isNotEmpty && !compact) ...[
          const SizedBox(width: 8),
          Chip(
            label: Text(selectedClass.status),
            visualDensity: VisualDensity.compact,
          ),
        ],
      ],
    );
  }
}
