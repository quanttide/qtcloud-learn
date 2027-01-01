// 管理壳：班级工作空间（ClassWorkspace）。
// 平台管理员与班级管理员共用此壳：平台管理员可切换全部班级并管理班级管理员授权；
// 班级管理员只在被授权班级之间切换，看不到管理员授权页。
// 顶部班级切换器决定当前班级；一级导航为 概览 / 学员 / 作业（平台管理员另有 管理员授权）。
// 宽屏固定侧边栏；窄屏汉堡抽屉 + 顶部紧凑切换器，不使用底部导航。

import 'package:flutter/material.dart';

import '../models/admin_class.dart';
import 'admin_api.dart';
import 'assignment_api.dart';
import 'auth_store.dart';
import 'exam_api.dart';
import 'grant_api.dart';
import 'pages/admins_page.dart';
import 'pages/assignment_board_page.dart';
import 'pages/dashboard_page.dart';
import 'pages/entitlements_page.dart';
import 'pages/exam_queue_page.dart';
import 'pages/learners_page.dart';
import 'pages/terms_page.dart';
import 'widgets/class_workspace_switcher.dart';

class AdminShell extends StatefulWidget {
  const AdminShell({
    super.key,
    required this.api,
    this.grantApi,
    this.assignmentApi,
    this.examApi,
    this.initialClassId,
    this.platformAdmin = true,
    this.allowedClassIds = const [],
  });

  final AdminApi api;
  final GrantApi? grantApi;
  final AssignmentApi? assignmentApi;
  final ExamApi? examApi;
  final String? initialClassId;

  /// 平台管理员看全部班级并能管理班级管理员授权；班级管理员只看被授权班级。
  final bool platformAdmin;
  final List<String> allowedClassIds;

  @override
  State<AdminShell> createState() => _AdminShellState();
}

class _AdminShellState extends State<AdminShell> {
  final _scaffoldKey = GlobalKey<ScaffoldState>();
  late final GrantApi _grantApi =
      widget.grantApi ?? GrantApi(auth: widget.api.auth);
  late final ExamApi _examApi =
      widget.examApi ?? ExamApi(auth: widget.api.auth ?? AuthStore());
  int _index = 0;
  List<AdminClass> _classes = const [];
  String? _selectedClassId;
  bool _loadingClasses = true;
  String? _classesError;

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
      label: '作业',
      icon: Icons.assignment_outlined,
      selectedIcon: Icons.assignment,
    ),
  ];

  static const _examDestination = _AdminDestination(
    label: '考试',
    icon: Icons.fact_check_outlined,
    selectedIcon: Icons.fact_check,
  );

  static const _entitlementDestination = _AdminDestination(
    label: '资格',
    icon: Icons.workspace_premium_outlined,
    selectedIcon: Icons.workspace_premium,
  );

  static const _termDestination = _AdminDestination(
    label: '期次',
    icon: Icons.calendar_month_outlined,
    selectedIcon: Icons.calendar_month,
  );

  static const _grantDestination = _AdminDestination(
    label: '管理员授权',
    icon: Icons.verified_user_outlined,
    selectedIcon: Icons.verified_user,
  );

  List<_AdminDestination> get _tabs => [
    ..._destinations,
    _examDestination,
    _entitlementDestination,
    _termDestination,
    if (widget.platformAdmin) _grantDestination,
  ];

  @override
  void initState() {
    super.initState();
    _selectedClassId = widget.initialClassId;
    _loadClasses();
  }

  Future<void> _loadClasses() async {
    setState(() {
      _loadingClasses = true;
      _classesError = null;
    });
    try {
      final all = await widget.api.fetchClasses();
      final classes = widget.platformAdmin
          ? all
          : all.where((c) => widget.allowedClassIds.contains(c.id)).toList();
      if (!mounted) return;
      String? selected = _selectedClassId;
      if (selected == null || !classes.any((c) => c.id == selected)) {
        selected = classes
            .firstWhere(
              (c) => c.status == 'running',
              orElse: () => classes.isNotEmpty
                  ? classes.first
                  : const AdminClass(id: '', name: ''),
            )
            .id;
      }
      setState(() {
        _classes = classes;
        _selectedClassId = selected?.isEmpty == true ? null : selected;
        _loadingClasses = false;
      });
    } catch (e) {
      if (mounted) {
        setState(() {
          _loadingClasses = false;
          _classesError = '班级列表加载失败';
        });
      }
    }
  }

  void _selectIndex(int i) {
    setState(() => _index = i);
    final scaffold = _scaffoldKey.currentState;
    if (scaffold?.isDrawerOpen ?? false) Navigator.of(context).pop();
  }

  void _switchClass(String id) {
    if (id == _selectedClassId) return;
    setState(() {
      _selectedClassId = id;
      // 切班后回到概览，避免旧班的学员/作业状态短暂留在屏幕上。
      _index = 0;
    });
  }

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    final fixedRail = width >= 600;
    final compactRail = width >= 600 && width < 900;
    final classId = _selectedClassId ?? '';
    final assignmentApi = widget.assignmentApi;

    final pages = <Widget>[
      DashboardPage(api: widget.api, classId: classId),
      LearnersPage(api: widget.api, classId: classId),
      if (assignmentApi == null)
        const Center(child: Text('作业接口未配置'))
      else
        AssignmentBoardPage(
          api: assignmentApi,
          classId: classId,
          adminApi: widget.api,
        ),
      ExamQueuePage(
        api: _examApi,
        adminApi: widget.api,
        classId: classId.isEmpty ? null : classId,
      ),
      EntitlementsPage(api: _examApi, adminApi: widget.api),
      TermsPage(api: widget.api),
      if (widget.platformAdmin)
        AdminsPage(
          api: widget.api,
          grantApi: _grantApi,
          classId: classId,
          classes: _classes,
        ),
    ];

    return Scaffold(
      key: _scaffoldKey,
      drawer: fixedRail
          ? null
          : Drawer(
              width: (width * 0.86).clamp(240.0, 320.0),
              child: SafeArea(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const Padding(
                      padding: EdgeInsets.fromLTRB(20, 16, 20, 8),
                      child: Text(
                        '量潮学习云',
                        style: TextStyle(
                          fontSize: 22,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                    const Divider(),
                    Expanded(
                      child: ListView(
                        children: [
                          for (var i = 0; i < _tabs.length; i++)
                            ListTile(
                              key: Key('drawer-nav-${_tabs[i].label}'),
                              leading: Icon(
                                i == _index
                                    ? _tabs[i].selectedIcon
                                    : _tabs[i].icon,
                              ),
                              title: Text(_tabs[i].label),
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
      body: SafeArea(
        child: Column(
          children: [
            _WorkspaceHeader(
              fixedRail: fixedRail,
              scaffoldKey: _scaffoldKey,
              classes: _classes,
              selectedClassId: _selectedClassId,
              loading: _loadingClasses,
              error: _classesError,
              onRetry: _loadClasses,
              onChanged: _switchClass,
            ),
            const Divider(height: 1),
            Expanded(
              child: fixedRail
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
                            for (final d in _tabs)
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
            ),
          ],
        ),
      ),
    );
  }
}

class _WorkspaceHeader extends StatelessWidget {
  const _WorkspaceHeader({
    required this.fixedRail,
    required this.scaffoldKey,
    required this.classes,
    required this.selectedClassId,
    required this.loading,
    required this.error,
    required this.onRetry,
    required this.onChanged,
  });

  final bool fixedRail;
  final GlobalKey<ScaffoldState> scaffoldKey;
  final List<AdminClass> classes;
  final String? selectedClassId;
  final bool loading;
  final String? error;
  final VoidCallback onRetry;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    final mobile = width < 600;
    return Padding(
      padding: EdgeInsets.fromLTRB(mobile ? 8 : 16, 8, 16, 8),
      child: Column(
        children: [
          Row(
            children: [
              if (!fixedRail)
                IconButton(
                  key: const Key('admin-menu-button'),
                  tooltip: '打开导航',
                  icon: const Icon(Icons.menu),
                  onPressed: () => scaffoldKey.currentState?.openDrawer(),
                ),
              if (fixedRail) ...[
                const Icon(Icons.school_outlined),
                const SizedBox(width: 8),
              ],
              Expanded(
                child: Text(
                  '量潮学习云 · 班级工作空间',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ),
              Text('v0.2', style: Theme.of(context).textTheme.bodySmall),
            ],
          ),
          const SizedBox(height: 8),
          ClassWorkspaceSwitcher(
            classes: classes,
            selectedClassId: selectedClassId,
            onChanged: onChanged,
            loading: loading,
            error: error,
            onRetry: onRetry,
            compact: mobile,
          ),
        ],
      ),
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
