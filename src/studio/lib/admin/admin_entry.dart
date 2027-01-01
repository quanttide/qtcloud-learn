// Studio 生产入口的根守卫：未登录→登录页；已登录→拉 userinfo 与 /me/admin-classes
// 决定进入班级工作空间（平台管理员看全部班级，班级管理员只进被授权的班），否则无权限。
//
// 依赖均可注入，便于 widget 测试；生产由 main_admin.dart 用真实 AuthStore/API 装配。

import 'package:flutter/material.dart';

import 'admin_api.dart';
import 'admin_shell.dart';
import 'assignment_api.dart';
import 'auth_api.dart';
import 'exam_api.dart';
import 'auth_store.dart';
import 'grant_api.dart';
import 'login_page.dart';
import 'role_router.dart';

class AdminEntry extends StatefulWidget {
  const AdminEntry({
    super.key,
    required this.auth,
    this.authApi,
    this.grantApi,
    this.assignmentApi,
    this.examApi,
    this.adminApi,
    this.allowDevBypass = false,
  });

  final AuthStore auth;
  final AuthApi? authApi;
  final GrantApi? grantApi;
  final AssignmentApi? assignmentApi;
  final ExamApi? examApi;
  final AdminApi? adminApi;

  /// 测试/本地无身份云时：已注入 token 但角色拉取失败也进入后台，仅用于 widget 测试。
  final bool allowDevBypass;

  @override
  State<AdminEntry> createState() => _AdminEntryState();
}

class _AdminEntryState extends State<AdminEntry> {
  late final AuthApi _authApi = widget.authApi ?? AuthApi();
  late final GrantApi _grantApi =
      widget.grantApi ?? GrantApi(auth: widget.auth);
  late final AssignmentApi _assignmentApi =
      widget.assignmentApi ?? AssignmentApi(auth: widget.auth);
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
        // 生产环境授权仍由真实 token 鉴权，userinfo 失败不单独放行。
        if (!widget.allowDevBypass) rethrow;
      }

      final grants = await _grantApi.myAdminClasses();
      if (!mounted) return;
      setState(() {
        _decision = decideHome(platformAdmin: platformAdmin, grants: grants);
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
                child: Text('加载班级权限失败：$_error', textAlign: TextAlign.center),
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

    if (_decision?.kind == HomeKind.adminShell) {
      final grants = _decision?.grants ?? const [];
      final platformAdmin = _decision?.platformAdmin ?? false;
      final classIds = grants.map((g) => g.classId).toList();
      return AdminShell(
        api: _adminApi,
        grantApi: _grantApi,
        assignmentApi: _assignmentApi,
        examApi: widget.examApi ?? ExamApi(auth: widget.auth),
        platformAdmin: platformAdmin,
        allowedClassIds: classIds,
        initialClassId: classIds.isEmpty ? null : classIds.first,
      );
    }
    return _NoAccess(onLogout: widget.auth.logout);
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
                '当前账号没有班级管理权限',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              const Text(
                '如需管理班级，请联系平台管理员授予班级管理员权限。',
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
