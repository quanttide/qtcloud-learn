// Studio 生产入口的根守卫：未登录→登录页；已登录→拉 userinfo 与 /me/memberships
// 决定进入现有管理后台（平台 admin）还是班委工作台（有在任班级角色），否则无权限。
//
// 依赖均可注入，便于 widget 测试；生产由 main_admin.dart 用真实 AuthStore/API 装配。

import 'package:flutter/material.dart';

import 'admin_api.dart';
import 'admin_shell.dart';
import 'assignment_api.dart';
import 'auth_api.dart';
import 'auth_store.dart';
import 'committee_board_page.dart';
import 'login_page.dart';
import 'membership_api.dart';
import 'role_router.dart';
import 'student_api.dart';
import 'student_home_page.dart';
import '../models/student_enrollment.dart';

class AdminEntry extends StatefulWidget {
  const AdminEntry({
    super.key,
    required this.auth,
    this.authApi,
    this.membershipApi,
    this.assignmentApi,
    this.studentApi,
    this.adminApi,
    this.allowDevBypass = false,
  });

  final AuthStore auth;
  final AuthApi? authApi;
  final MembershipApi? membershipApi;
  final AssignmentApi? assignmentApi;
  final StudentApi? studentApi;
  final AdminApi? adminApi;

  /// 测试/本地无身份云时：已注入 token 但角色拉取失败也进入后台，仅用于 widget 测试。
  final bool allowDevBypass;

  @override
  State<AdminEntry> createState() => _AdminEntryState();
}

class _AdminEntryState extends State<AdminEntry> {
  late final AuthApi _authApi = widget.authApi ?? AuthApi();
  late final MembershipApi _membershipApi =
      widget.membershipApi ?? MembershipApi(auth: widget.auth);
  late final AssignmentApi _assignmentApi =
      widget.assignmentApi ?? AssignmentApi(auth: widget.auth);
  late final StudentApi _studentApi =
      widget.studentApi ?? StudentApi(auth: widget.auth);
  late final AdminApi _adminApi =
      widget.adminApi ?? AdminApi(auth: widget.auth);

  bool _loading = false;
  String? _error;
  HomeDecision? _decision;

  @override
  void initState() {
    super.initState();
    widget.auth.addListener(_onAuthChanged);
    if (widget.auth.isLoggedIn) _resolve();
  }

  @override
  void dispose() {
    widget.auth.removeListener(_onAuthChanged);
    super.dispose();
  }

  void _onAuthChanged() {
    if (!widget.auth.isLoggedIn) {
      setState(() {
        _decision = null;
        _error = null;
        _loading = false;
      });
      return;
    }
    _resolve();
  }

  Future<void> _resolve() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      var platformAdmin = false;
      try {
        final info = await _authApi.userInfo(widget.auth.token!);
        platformAdmin = info['role'] == 'admin';
      } catch (_) {
        // 测试/本地注入了假 token 与 allowDevBypass 时，忽略 userinfo 失败；
        // 生产环境 memberships 仍由真实 token 鉴权，userinfo 失败不单独放行。
        if (!widget.allowDevBypass) rethrow;
      }

      final memberships = await _membershipApi.fetchMyMemberships();
      var enrollments = const <StudentEnrollment>[];
      final hasCommitteeRole = memberships.any((m) => m.isCurrent);
      if (!platformAdmin && !hasCommitteeRole) {
        enrollments = await _studentApi.fetchMyEnrollments();
      }
      if (!mounted) return;
      setState(() {
        _decision = decideHome(
          platformAdmin: platformAdmin,
          memberships: memberships,
          enrollments: enrollments,
        );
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

  @override
  Widget build(BuildContext context) {
    if (!widget.auth.isLoggedIn) {
      return LoginPage(authApi: _authApi, auth: widget.auth);
    }
    if (_loading && _decision == null) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (_error != null && _decision == null) {
      return Scaffold(
        body: Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.error_outline, size: 40),
              const SizedBox(height: 12),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 32),
                child: Text('加载班级角色失败：$_error', textAlign: TextAlign.center),
              ),
              const SizedBox(height: 16),
              FilledButton(onPressed: _resolve, child: const Text('重试')),
              TextButton(
                onPressed: widget.auth.logout,
                child: const Text('退出登录'),
              ),
            ],
          ),
        ),
      );
    }

    switch (_decision?.kind) {
      case HomeKind.adminShell:
        final currentClassId = _decision!.memberships
            .where((m) => m.isCurrent && m.classId.isNotEmpty)
            .map((m) => m.classId)
            .firstOrNull;
        return AdminShell(
          api: _adminApi,
          assignmentApi: _assignmentApi,
          initialClassId: currentClassId,
        );
      case HomeKind.committeeBoard:
        return CommitteeBoardPage(
          memberships: _decision!.memberships,
          auth: widget.auth,
          membershipApi: _membershipApi,
          assignmentApi: _assignmentApi,
        );
      case HomeKind.studentHome:
        return StudentHomePage(
          api: _studentApi,
          auth: widget.auth,
          enrollments: _decision!.enrollments,
        );
      case HomeKind.noAccess:
      case null:
        return _NoAccess(onLogout: widget.auth.logout);
    }
  }
}

class _NoAccess extends StatelessWidget {
  const _NoAccess({required this.onLogout});
  final VoidCallback onLogout;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('量潮学习云')),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.lock_outline, size: 44),
              const SizedBox(height: 12),
              Text(
                '当前账号没有班级管理角色',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              const Text(
                '如需班委或教师权限，请联系管理员在班级成员中任命。',
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 20),
              OutlinedButton(onPressed: onLogout, child: const Text('退出登录')),
            ],
          ),
        ),
      ),
    );
  }
}
