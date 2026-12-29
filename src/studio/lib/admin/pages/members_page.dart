// 班级管理员管理：名单、任命班级管理员、结束/恢复任命。
// 班级内只有学生与班级管理员；学生名单以 Enrollment 为准，本页只管理管理角色。

import 'package:flutter/material.dart';

import '../../models/learner.dart';
import '../../models/membership.dart';
import '../learners_api.dart';
import '../membership_api.dart';

class MembersPage extends StatefulWidget {
  const MembersPage({
    super.key,
    required this.classId,
    required this.api,
    this.learnersApi,
  });

  final String classId;
  final MembershipApi api;
  final LearnersApi? learnersApi;

  @override
  State<MembersPage> createState() => _MembersPageState();
}

class _MembersPageState extends State<MembersPage> {
  late Future<List<ClassMembership>> _members;
  List<Learner> _learners = const [];
  bool _loadingLearners = false;

  @override
  void initState() {
    super.initState();
    _members = widget.api.fetchClassMemberships(widget.classId);
    _loadLearners();
  }

  Future<void> _loadLearners() async {
    final api =
        widget.learnersApi ??
        LearnersApi(auth: widget.api.auth, baseUrl: widget.api.baseUrl);
    setState(() => _loadingLearners = true);
    try {
      final rows = await api.fetchLearners();
      if (mounted) setState(() => _learners = rows);
    } catch (_) {
      // 学员目录失败不阻断名单查看；任命时可手动填 learner id。
    } finally {
      if (mounted) setState(() => _loadingLearners = false);
    }
  }

  Future<void> _refresh() async {
    setState(() {
      _members = widget.api.fetchClassMemberships(widget.classId);
    });
    await _members;
  }

  Future<void> _toggleStatus(ClassMembership m) async {
    final next = m.status == 'active' ? 'ended' : 'active';
    try {
      await widget.api.updateMembership(m.id, {'status': next});
      await _refresh();
    } catch (e) {
      if (mounted) _snack('操作失败：$e');
    }
  }

  void _snack(String msg) {
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  Future<void> _openAppoint() async {
    final created = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (_) => _AppointSheet(
        classId: widget.classId,
        learners: _learners,
        loadingLearners: _loadingLearners,
        onSubmit: (learnerId) => widget.api.appoint(
          classId: widget.classId,
          learnerId: learnerId,
          role: 'admin',
        ),
      ),
    );
    if (created == true) {
      _snack('已任命为班级管理员');
      await _refresh();
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('班级管理员 · ${widget.classId}')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: _openAppoint,
        icon: const Icon(Icons.admin_panel_settings_outlined),
        label: const Text('任命管理员'),
      ),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: FutureBuilder<List<ClassMembership>>(
          future: _members,
          builder: (context, snap) {
            if (snap.connectionState == ConnectionState.waiting) {
              return const Center(child: CircularProgressIndicator());
            }
            if (snap.hasError) {
              return ListView(
                children: [
                  const SizedBox(height: 80),
                  Center(child: Text('加载失败：${snap.error}')),
                  const SizedBox(height: 12),
                  Center(
                    child: OutlinedButton(
                      onPressed: _refresh,
                      child: const Text('重试'),
                    ),
                  ),
                ],
              );
            }
            final rows = snap.data ?? const [];
            if (rows.isEmpty) {
              return ListView(
                children: const [
                  SizedBox(height: 120),
                  Center(child: Text('还没有班级管理员，点右下角任命')),
                ],
              );
            }
            return ListView.separated(
              padding: const EdgeInsets.fromLTRB(12, 12, 12, 96),
              itemCount: rows.length,
              separatorBuilder: (_, _) => const Divider(height: 1),
              itemBuilder: (_, i) {
                final m = rows[i];
                final active = m.isCurrent;
                return ListTile(
                  leading: CircleAvatar(
                    child: Icon(
                      m.isManager
                          ? Icons.admin_panel_settings_outlined
                          : Icons.person_outline,
                    ),
                  ),
                  title: Text('${m.roleLabel} · ${m.learnerId}'),
                  subtitle: Text(
                    [
                      if (m.termStart.isNotEmpty || m.termEnd.isNotEmpty)
                        '任期 ${m.termStart.isEmpty ? '…' : m.termStart} ~ ${m.termEnd.isEmpty ? '…' : m.termEnd}',
                      m.status,
                    ].join('　'),
                  ),
                  trailing: TextButton(
                    onPressed: () => _toggleStatus(m),
                    child: Text(active ? '结束任命' : '恢复'),
                  ),
                );
              },
            );
          },
        ),
      ),
    );
  }
}

class _AppointSheet extends StatefulWidget {
  const _AppointSheet({
    required this.classId,
    required this.learners,
    required this.loadingLearners,
    required this.onSubmit,
  });

  final String classId;
  final List<Learner> learners;
  final bool loadingLearners;
  final Future<ClassMembership> Function(String learnerId) onSubmit;

  @override
  State<_AppointSheet> createState() => _AppointSheetState();
}

class _AppointSheetState extends State<_AppointSheet> {
  final _manualId = TextEditingController();
  String? _selectedLearnerId;
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _manualId.dispose();
    super.dispose();
  }

  String get _learnerId {
    if (_selectedLearnerId != null && _selectedLearnerId!.isNotEmpty) {
      return _selectedLearnerId!;
    }
    return _manualId.text.trim();
  }

  Future<void> _submit() async {
    final id = _learnerId;
    if (id.isEmpty) {
      setState(() => _error = '请选择或填写学员 ID');
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.onSubmit(id);
      if (mounted) Navigator.of(context).pop(true);
    } catch (e) {
      setState(() {
        _submitting = false;
        _error = '$e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final bottomInset = MediaQuery.of(context).viewInsets.bottom;
    return Padding(
      padding: EdgeInsets.fromLTRB(16, 16, 16, 16 + bottomInset),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '任命班级管理员 · ${widget.classId}',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          const Text('管理员拥有本班作业、学籍核对、提交与例外处理权限。'),
          const SizedBox(height: 16),
          if (widget.learners.isNotEmpty)
            DropdownButtonFormField<String>(
              initialValue: _selectedLearnerId,
              isExpanded: true,
              decoration: const InputDecoration(
                labelText: '选择学生',
                border: OutlineInputBorder(),
              ),
              items: [
                for (final l in widget.learners)
                  DropdownMenuItem(
                    value: l.id,
                    child: Text(
                      '${l.displayName}（${l.id}）',
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
              ],
              onChanged: (v) => setState(() {
                _selectedLearnerId = v;
                _manualId.clear();
              }),
            ),
          if (widget.loadingLearners)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 8),
              child: LinearProgressIndicator(),
            ),
          const SizedBox(height: 12),
          TextField(
            controller: _manualId,
            enabled: _selectedLearnerId == null,
            decoration: InputDecoration(
              labelText: widget.learners.isEmpty ? '学生 ID（必填）' : '或手动填写学生 ID',
              border: const OutlineInputBorder(),
            ),
          ),
          if (_error != null) ...[
            const SizedBox(height: 12),
            Text(
              _error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ],
          const SizedBox(height: 16),
          SizedBox(
            width: double.infinity,
            child: FilledButton.icon(
              onPressed: _submitting ? null : _submit,
              icon: const Icon(Icons.admin_panel_settings_outlined),
              label: _submitting
                  ? const SizedBox(
                      width: 18,
                      height: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Text('任命为管理员'),
            ),
          ),
        ],
      ),
    );
  }
}
