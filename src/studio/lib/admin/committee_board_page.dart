// 班委工作台（alpha.1 骨架）：展示当前班级角色与下一迭代入口占位。
// 作业循环/周会/班务工具/交接在后续 alpha/beta 接入，这里明确标「待接入」，不放假数据。

import 'package:flutter/material.dart';

import '../models/membership.dart';
import 'auth_store.dart';
import 'assignment_api.dart';
import 'membership_api.dart';
import 'pages/assignment_board_page.dart';
import 'pages/members_page.dart';

class CommitteeBoardPage extends StatelessWidget {
  const CommitteeBoardPage({
    super.key,
    required this.memberships,
    required this.auth,
    required this.membershipApi,
    this.assignmentApi,
  });

  final List<ClassMembership> memberships;
  final AuthStore auth;
  final MembershipApi membershipApi;
  final AssignmentApi? assignmentApi;

  static const _upcoming = <_UpcomingEntry>[
    _UpcomingEntry(Icons.event_note_outlined, '周会纪要', 'v0.1.3 接入：纪要模板、待办与导出'),
    _UpcomingEntry(Icons.swap_horiz, '换届交接', 'v0.1.4 接入：交接清单与权限回收'),
  ];

  @override
  Widget build(BuildContext context) {
    final classes = <String, List<ClassMembership>>{};
    for (final m in memberships) {
      classes.putIfAbsent(m.classId, () => []).add(m);
    }
    return Scaffold(
      appBar: AppBar(
        title: const Text('班委工作台'),
        actions: [
          IconButton(
            tooltip: '退出登录',
            icon: const Icon(Icons.logout),
            onPressed: auth.logout,
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(
            '你好，${auth.username ?? '班委'}',
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: 4),
          Text(
            '你在 ${classes.length} 个班级担任角色',
            style: Theme.of(context).textTheme.bodyMedium,
          ),
          const SizedBox(height: 16),
          for (final entry in classes.entries) ...[
            _ClassRoleCard(
              classId: entry.key,
              memberships: entry.value,
              onManage: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) =>
                      MembersPage(classId: entry.key, api: membershipApi),
                ),
              ),
            ),
            const SizedBox(height: 8),
            Align(
              alignment: Alignment.centerLeft,
              child: FilledButton.icon(
                icon: const Icon(Icons.fact_check_outlined, size: 18),
                label: const Text('作业核对'),
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => AssignmentBoardPage(
                      classId: entry.key,
                      api:
                          assignmentApi ??
                          AssignmentApi(
                            auth: auth,
                            baseUrl: membershipApi.baseUrl,
                          ),
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(height: 12),
          ],
          const Divider(height: 32),
          Text('即将接入', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          for (final e in _upcoming) _UpcomingTile(entry: e),
        ],
      ),
    );
  }
}

class _ClassRoleCard extends StatelessWidget {
  const _ClassRoleCard({
    required this.classId,
    required this.memberships,
    required this.onManage,
  });

  final String classId;
  final List<ClassMembership> memberships;
  final VoidCallback onManage;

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
                const Icon(Icons.class_outlined),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    classId,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                TextButton.icon(
                  onPressed: onManage,
                  icon: const Icon(Icons.groups_outlined, size: 18),
                  label: const Text('成员'),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final m in memberships)
                  Chip(
                    label: Text(m.roleLabel),
                    visualDensity: VisualDensity.compact,
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _UpcomingEntry {
  const _UpcomingEntry(this.icon, this.title, this.subtitle);
  final IconData icon;
  final String title;
  final String subtitle;
}

class _UpcomingTile extends StatelessWidget {
  const _UpcomingTile({required this.entry});
  final _UpcomingEntry entry;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      leading: Icon(entry.icon, color: Theme.of(context).colorScheme.outline),
      title: Text(entry.title),
      subtitle: Text(entry.subtitle),
      trailing: const Chip(
        label: Text('待接入'),
        visualDensity: VisualDensity.compact,
      ),
    );
  }
}
