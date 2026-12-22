// 后台概览：学员数 / 在读与已完成 / 作品数统计卡。

import 'package:flutter/material.dart';

import '../admin_api.dart';
import '../../models/artifact.dart';
import '../../models/learner.dart';

class DashboardPage extends StatefulWidget {
  const DashboardPage({super.key, required this.api});

  final AdminApi api;

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  List<Learner>? _learners;
  List<LearnArtifact>? _artifacts;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final results = await Future.wait([
        widget.api.fetchLearners(),
        widget.api.fetchArtifacts(),
      ]);
      if (mounted) {
        setState(() {
          _learners = results[0] as List<Learner>;
          _artifacts = results[1] as List<LearnArtifact>;
          _error = null;
        });
      }
    } catch (_) {
      if (mounted) {
        setState(() => _error = '加载概览失败，请稍后重试');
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
    final artifacts = _artifacts;
    if (learners == null || artifacts == null) {
      return const Center(child: CircularProgressIndicator());
    }
    final owners = artifacts
        .map((a) => a.learnerId)
        .where((id) => id.isNotEmpty)
        .toSet()
        .length;
    return ListView(
      padding: const EdgeInsets.all(24),
      children: [
        Text('概览', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 16),
        Row(
          children: [
            Expanded(
              child: _StatCard(
                icon: Icons.person_outline,
                label: '学员数',
                value: '${learners.length}',
              ),
            ),
            const SizedBox(width: 16),
            Expanded(
              child: _StatCard(
                icon: Icons.inventory_2_outlined,
                label: '作品数',
                value: '${artifacts.length}',
              ),
            ),
            const SizedBox(width: 16),
            Expanded(
              child: _StatCard(
                icon: Icons.workspace_premium_outlined,
                label: '有作品学员',
                value: '$owners',
              ),
            ),
          ],
        ),
      ],
    );
  }
}

class _StatCard extends StatelessWidget {
  const _StatCard({
    required this.icon,
    required this.label,
    required this.value,
  });

  final IconData icon;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(icon, size: 18, color: Colors.grey[600]),
                const SizedBox(width: 6),
                Expanded(
                  child: Text(
                    label,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: Colors.grey[600]),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              value,
              style: Theme.of(
                context,
              ).textTheme.headlineMedium?.copyWith(fontWeight: FontWeight.bold),
            ),
          ],
        ),
      ),
    );
  }
}
