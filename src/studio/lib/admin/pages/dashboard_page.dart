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
        LayoutBuilder(
          builder: (context, constraints) {
            final wide = constraints.maxWidth >= 900;
            final medium = constraints.maxWidth >= 600;
            final cardWidth = wide
                ? (constraints.maxWidth - 32) / 3
                : medium
                ? (constraints.maxWidth - 16) / 2
                : constraints.maxWidth;
            final cards = [
              _StatCard(
                icon: Icons.person_outline,
                label: '学员数',
                value: '${learners.length}',
                width: cardWidth,
              ),
              _StatCard(
                icon: Icons.inventory_2_outlined,
                label: '作品数',
                value: '${artifacts.length}',
                width: cardWidth,
              ),
              _StatCard(
                icon: Icons.workspace_premium_outlined,
                label: '有作品学员',
                value: '$owners',
                width: cardWidth,
              ),
            ];
            if (wide) {
              return Row(
                children: [
                  for (var i = 0; i < cards.length; i++) ...[
                    if (i > 0) const SizedBox(width: 16),
                    cards[i],
                  ],
                ],
              );
            }
            return Wrap(spacing: 16, runSpacing: 16, children: cards);
          },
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
    required this.width,
  });

  final IconData icon;
  final String label;
  final String value;
  final double width;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: width,
      child: Card(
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
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(color: Colors.grey[600]),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(
                  value,
                  maxLines: 1,
                  softWrap: false,
                  style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
