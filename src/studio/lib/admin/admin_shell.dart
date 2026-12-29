// LMS 管理后台框架页：响应式同一侧边导航结构。
// 一级导航固定为：概览 / 学员 / 班级 / 作业（学员是主体，班级是学员容器）。
// 宽屏固定 NavigationRail；窄屏用 AppBar 汉堡打开 Drawer，不使用底部导航。

import 'package:flutter/material.dart';

import 'admin_api.dart';
import 'assignment_api.dart';
import 'pages/assignment_board_page.dart';
import 'pages/classes_page.dart';
import 'pages/dashboard_page.dart';
import 'pages/learners_page.dart';

class AdminShell extends StatefulWidget {
  const AdminShell({super.key, required this.api, this.assignmentApi});

  final AdminApi api;
  final AssignmentApi? assignmentApi;

  @override
  State<AdminShell> createState() => _AdminShellState();
}

class _AdminShellState extends State<AdminShell> {
  final _scaffoldKey = GlobalKey<ScaffoldState>();
  int _index = 0;
  String? _assignmentClassId;
  List<String> _classIds = const [];

  static const _destinations = <_AdminDestination>[
    _AdminDestination(
      label: '概览',
      icon: Icons.dashboard_outlined,
      selectedIcon: Icons.dashboard,
    ),
    _AdminDestination(
      label: '学员',
      icon: Icons.person_outline,
      selectedIcon: Icons.person,
    ),
    _AdminDestination(
      label: '班级',
      icon: Icons.groups_outlined,
      selectedIcon: Icons.groups,
    ),
    _AdminDestination(
      label: '作业',
      icon: Icons.assignment_outlined,
      selectedIcon: Icons.assignment,
    ),
  ];

  @override
  void initState() {
    super.initState();
    _loadClassIds();
  }

  Future<void> _loadClassIds() async {
    try {
      final classes = await widget.api.fetchClasses();
      if (!mounted) return;
      setState(() => _classIds = classes.map((c) => c.id).toList());
    } catch (_) {
      // 班级筛选失败不阻断概览/学员；班级页自身有重试。
    }
  }

  void _selectIndex(int i) {
    setState(() => _index = i);
    final scaffold = _scaffoldKey.currentState;
    if (scaffold?.isDrawerOpen ?? false) Navigator.of(context).pop();
  }

  void _openAssignments(String classId) {
    setState(() {
      _assignmentClassId = classId;
      _index = 3;
    });
  }

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    final fixedRail = width >= 600;
    final compactRail = width >= 600 && width < 900;

    final assignmentApi = widget.assignmentApi;
    final pages = <Widget>[
      DashboardPage(api: widget.api),
      LearnersPage(api: widget.api),
      ClassesPage(api: widget.api, onOpenAssignments: _openAssignments),
      if (assignmentApi == null)
        const Center(child: Text('作业接口未配置'))
      else
        KeyedSubtree(
          key: ValueKey('assignment-board-${_assignmentClassId ?? "all"}'),
          child: AssignmentBoardPage(
            api: assignmentApi,
            classIds: _classIds,
            initialClassId: _assignmentClassId,
          ),
        ),
    ];

    return Scaffold(
      key: _scaffoldKey,
      appBar: AppBar(
        title: const Text('量潮学习云 · LMS 后台'),
        leading: fixedRail
            ? null
            : IconButton(
                key: const Key('admin-menu-button'),
                tooltip: '打开导航',
                icon: const Icon(Icons.menu),
                onPressed: () => _scaffoldKey.currentState?.openDrawer(),
              ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 16),
            child: Center(
              child: Text('v0.1', style: Theme.of(context).textTheme.bodySmall),
            ),
          ),
        ],
      ),
      drawer: fixedRail
          ? null
          : Drawer(
              width: (width * 0.86).clamp(240.0, 320.0),
              child: SafeArea(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(
                      padding: const EdgeInsets.fromLTRB(20, 16, 20, 8),
                      child: Text(
                        '量潮学习云',
                        style: Theme.of(context).textTheme.titleLarge,
                      ),
                    ),
                    const Divider(),
                    Expanded(
                      child: ListView(
                        children: [
                          for (var i = 0; i < _destinations.length; i++)
                            ListTile(
                              key: Key('drawer-nav-${_destinations[i].label}'),
                              leading: Icon(
                                i == _index
                                    ? _destinations[i].selectedIcon
                                    : _destinations[i].icon,
                              ),
                              title: Text(_destinations[i].label),
                              selected: i == _index,
                              onTap: () => _selectIndex(i),
                            ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
      body: fixedRail
          ? Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                NavigationRail(
                  selectedIndex: _index,
                  onDestinationSelected: _selectIndex,
                  extended: width >= 900,
                  labelType: width >= 900
                      ? NavigationRailLabelType.none
                      : compactRail
                      ? NavigationRailLabelType.selected
                      : NavigationRailLabelType.all,
                  destinations: [
                    for (final d in _destinations)
                      NavigationRailDestination(
                        icon: Icon(d.icon),
                        selectedIcon: Icon(d.selectedIcon),
                        label: Text(d.label),
                      ),
                  ],
                ),
                const VerticalDivider(width: 1),
                Expanded(child: pages[_index]),
              ],
            )
          : pages[_index],
    );
  }
}

class _AdminDestination {
  const _AdminDestination({
    required this.label,
    required this.icon,
    required this.selectedIcon,
  });

  final String label;
  final IconData icon;
  final IconData selectedIcon;
}
