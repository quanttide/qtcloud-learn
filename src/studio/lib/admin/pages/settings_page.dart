// 设置页（仅平台管理员可见）：承载管理员授权区块——按当前班级查看授权记录（有效 / 已收回）、
// 从学习者名单中授予本班班级管理员、逐条收回。班级管理员看不到本页。

import 'package:flutter/material.dart';

import '../../models/admin_class.dart';
import '../../models/admin_grant.dart';
import '../../models/learner.dart';
import '../admin_api.dart';
import '../grant_api.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({
    super.key,
    required this.api,
    required this.grantApi,
    required this.classId,
    this.classes = const [],
  });

  final AdminApi api;
  final GrantApi grantApi;
  final String classId;
  final List<AdminClass> classes;

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  List<ClassAdminGrant> _grants = const [];
  List<Learner> _learners = const [];
  bool _loading = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant SettingsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.classId != widget.classId) {
      setState(() {
        _grants = const [];
        _error = null;
      });
      _load();
    }
  }

  Future<void> _load() async {
    if (widget.classId.isEmpty) return;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final grants = await widget.grantApi.listByClass(widget.classId);
      final learners = await widget.api.fetchLearners();
      if (!mounted) return;
      setState(() {
        _grants = grants;
        _learners = learners;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '$e';
      });
    }
  }

  String _learnerLabel(String learnerId) {
    for (final l in _learners) {
      if (l.id == learnerId) return l.name.isEmpty ? l.id : l.name;
    }
    return learnerId;
  }

  String _className() {
    for (final c in widget.classes) {
      if (c.id == widget.classId) return c.name;
    }
    return widget.classId;
  }

  Future<void> _openGrantDialog() async {
    final learnerId = await showDialog<String>(
      context: context,
      builder: (_) => _GrantDialog(learners: _learners),
    );
    if (learnerId == null || !mounted) return;
    try {
      await widget.grantApi.grant(
        classId: widget.classId,
        learnerId: learnerId,
      );
      await _load();
      if (mounted) _snack('已授予：${_learnerLabel(learnerId)}');
    } catch (e) {
      if (mounted) _snack('授予失败：$e');
    }
  }

  Future<void> _revoke(ClassAdminGrant grant) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('收回班级管理员权限'),
        content: Text('收回后，${_learnerLabel(grant.learnerId)} 将不能再进入本班工作空间。'),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('取消'),
          ),
          FilledButton(
            key: const Key('grant-revoke-confirm'),
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('收回'),
          ),
        ],
      ),
    );
    if (ok != true || !mounted) return;
    try {
      await widget.grantApi.revoke(grant.id);
      await _load();
      if (mounted) _snack('已收回：${_learnerLabel(grant.learnerId)}');
    } catch (e) {
      if (mounted) _snack('收回失败：$e');
    }
  }

  void _snack(String msg) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  @override
  Widget build(BuildContext context) {
    final active = _grants.where((g) => g.isActive).length;
    return ListView(
      key: const Key('settings-page'),
      padding: const EdgeInsets.all(16),
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                '设置',
                style: Theme.of(context).textTheme.headlineSmall,
              ),
            ),
            IconButton(
              key: const Key('grant-refresh'),
              tooltip: '刷新',
              icon: const Icon(Icons.refresh),
              onPressed: _loading ? null : _load,
            ),
          ],
        ),
        const SizedBox(height: 12),
        Card(
          key: const Key('settings-grants-section'),
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        '管理员授权',
                        style: Theme.of(context).textTheme.titleLarge,
                      ),
                    ),
                    FilledButton.icon(
                      key: const Key('grant-open-button'),
                      onPressed: widget.classId.isEmpty
                          ? null
                          : _openGrantDialog,
                      icon: const Icon(Icons.add),
                      label: const Text('授予'),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Text(
                  '本班：${_className()}（有效 $active 人，记录 ${_grants.length} 条）',
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 4),
                const Text('班级管理员可在本班布置作业、补录提交、处理例外与关联作品；同一班可有多个管理员。'),
                const SizedBox(height: 12),
                if (_loading) const LinearProgressIndicator(),
                if (_error != null)
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: Text(
                      _error!,
                      style: TextStyle(
                        color: Theme.of(context).colorScheme.error,
                      ),
                    ),
                  ),
                if (!_loading && _error == null && _grants.isEmpty)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 16),
                    child: Text('本班还没有班级管理员授权'),
                  ),
                for (final g in _grants) _grantTile(g),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Widget _grantTile(ClassAdminGrant g) {
    final details = [
      g.statusLabel,
      if (g.grantedBy.isNotEmpty) '授予人：${g.grantedBy}',
      if (g.grantedAt.isNotEmpty) '授予时间：${g.grantedAt}',
      if (g.revokedBy.isNotEmpty) '收回人：${g.revokedBy}',
      if (g.revokedAt.isNotEmpty) '收回时间：${g.revokedAt}',
    ];
    return ListTile(
      key: Key('grant-row-${g.id}'),
      dense: true,
      leading: Icon(
        g.isActive ? Icons.verified_user : Icons.person_off_outlined,
        color: g.isActive ? Colors.green : Colors.grey,
      ),
      title: Text(_learnerLabel(g.learnerId)),
      subtitle: Text(details.join('　')),
      trailing: g.isActive
          ? OutlinedButton(
              key: Key('grant-revoke-${g.id}'),
              onPressed: () => _revoke(g),
              child: const Text('收回'),
            )
          : null,
    );
  }
}

class _GrantDialog extends StatefulWidget {
  const _GrantDialog({required this.learners});
  final List<Learner> learners;

  @override
  State<_GrantDialog> createState() => _GrantDialogState();
}

class _GrantDialogState extends State<_GrantDialog> {
  String? _learnerId;

  @override
  Widget build(BuildContext context) {
    final learners = widget.learners;
    return AlertDialog(
      title: const Text('授予班级管理员'),
      content: SizedBox(
        width: 360,
        child: learners.isEmpty
            ? const Text('还没有学习者档案，请先在平台侧创建学习者。')
            : ListView(
                shrinkWrap: true,
                children: [
                  for (final l in learners)
                    ListTile(
                      key: Key('grant-learner-${l.id}'),
                      dense: true,
                      selected: _learnerId == l.id,
                      title: Text(l.name.isEmpty ? l.id : l.name),
                      subtitle: (l.userId ?? '').isEmpty
                          ? null
                          : Text('账号：${l.userId}'),
                      onTap: () => setState(() => _learnerId = l.id),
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
          key: const Key('grant-submit'),
          onPressed: _learnerId == null
              ? null
              : () => Navigator.of(context).pop(_learnerId),
          child: const Text('授予'),
        ),
      ],
    );
  }
}
