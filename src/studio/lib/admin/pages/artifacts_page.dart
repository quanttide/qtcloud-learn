// 后台成果仓库：学生作品只读列表，按班级与学员筛选。
// 对齐 studio 文档 archive.md 的成果仓库定位；状态只是管理口径的状态文案。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/artifact.dart';

const String _all = '全部';

class ArtifactsPage extends StatefulWidget {
  const ArtifactsPage({super.key, required this.api, this.classId});

  final AdminApi api;

  /// 班级工作空间传入后，作品列表固定按该班过滤。
  final String? classId;

  @override
  State<ArtifactsPage> createState() => _ArtifactsPageState();
}

class _ArtifactsPageState extends State<ArtifactsPage> {
  List<LearnArtifact>? _artifacts;
  String? _error;
  String _classFilter = _all;
  String _learnerFilter = _all;

  @override
  void initState() {
    super.initState();
    _classFilter = widget.classId ?? _all;
    _load();
  }

  @override
  void didUpdateWidget(covariant ArtifactsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.classId != widget.classId) {
      _classFilter = widget.classId ?? _all;
      _load();
    }
  }

  Future<void> _load() async {
    try {
      final artifacts = await widget.api.fetchArtifacts(
        classId: widget.classId,
      );
      if (mounted) {
        setState(() {
          _artifacts = artifacts;
          _error = null;
        });
      }
    } catch (_) {
      if (mounted) {
        setState(() => _error = '加载成果列表失败，请稍后重试');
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
    final artifacts = _artifacts;
    if (artifacts == null) {
      return const Center(child: CircularProgressIndicator());
    }

    final classNames = {
      for (final a in artifacts)
        if (a.className.isNotEmpty) a.className,
    }.toList()..sort();
    final learnerIds = {for (final a in artifacts) a.learnerId}.toList()
      ..sort();

    final shown = artifacts
        .where((a) => _classFilter == _all || a.className == _classFilter)
        .where((a) => _learnerFilter == _all || a.learnerId == _learnerFilter)
        .toList();

    return ListView(
      padding: const EdgeInsets.all(24),
      children: [
        Text('成果仓库', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '只读展示学生作品；状态为管理口径的状态文案，不决定公开展示。',
          style: TextStyle(color: Colors.grey[600]),
        ),
        const SizedBox(height: 16),
        Wrap(
          spacing: 16,
          runSpacing: 8,
          children: [
            _FilterDropdown(
              label: '班级',
              value: _classFilter,
              options: {_all, ...classNames}.toList(),
              onChanged: (v) => setState(() => _classFilter = v),
            ),
            _FilterDropdown(
              label: '学员',
              value: _learnerFilter,
              options: {_all, ...learnerIds}.toList(),
              onChanged: (v) => setState(() => _learnerFilter = v),
            ),
          ],
        ),
        const SizedBox(height: 16),
        if (shown.isEmpty)
          const Padding(
            padding: EdgeInsets.all(16),
            child: Center(child: Text('暂无作品')),
          )
        else
          for (final a in shown) _ArtifactCard(artifact: a),
      ],
    );
  }
}

class _FilterDropdown extends StatelessWidget {
  const _FilterDropdown({
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
  });

  final String label;
  final String value;
  final List<String> options;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text('$label：'),
        const SizedBox(width: 8),
        DropdownButton<String>(
          value: value,
          items: [
            for (final option in options)
              DropdownMenuItem(value: option, child: Text(option)),
          ],
          onChanged: (v) {
            if (v != null) onChanged(v);
          },
        ),
      ],
    );
  }
}

class _ArtifactCard extends StatelessWidget {
  const _ArtifactCard({required this.artifact});

  final LearnArtifact artifact;

  @override
  Widget build(BuildContext context) {
    final className = artifact.className.isEmpty
        ? artifact.classId
        : artifact.className;
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    artifact.title,
                    style: const TextStyle(
                      fontWeight: FontWeight.bold,
                      fontSize: 16,
                    ),
                  ),
                ),
                Chip(label: Text(artifact.state)),
              ],
            ),
            const SizedBox(height: 6),
            Text(artifact.note),
            const SizedBox(height: 8),
            Text(
              '学员：${artifact.learnerId} · 班级：$className',
              style: TextStyle(color: Colors.grey[600], fontSize: 12),
            ),
            const SizedBox(height: 4),
            Text(
              artifact.url,
              style: TextStyle(color: Colors.grey[600], fontSize: 12),
            ),
          ],
        ),
      ),
    );
  }
}
