// Studio v0.2.0-alpha.1：班级工作空间分流（纯函数）+ AdminEntry 登录后分流 + 设置页管理员授权区块授予/收回。
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_api.dart';
import 'package:qtcloud_learn_studio/admin/admin_entry.dart';
import 'package:qtcloud_learn_studio/admin/admin_shell.dart';
import 'package:qtcloud_learn_studio/admin/auth_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/grant_api.dart';
import 'package:qtcloud_learn_studio/admin/role_router.dart';
import 'package:qtcloud_learn_studio/models/admin_grant.dart';

http.Response _json(Object body, [int status = 200]) => http.Response(
  jsonEncode(body),
  status,
  headers: {'content-type': 'application/json; charset=utf-8'},
);

void main() {
  group('decideHome', () {
    const grant = ClassAdminGrant(id: 'g1', classId: 'c1', learnerId: 'l1');

    test('平台管理员进班级工作空间（全部班级）', () {
      final d = decideHome(platformAdmin: true, grants: const []);
      expect(d.kind, HomeKind.adminShell);
      expect(d.platformAdmin, isTrue);
    });

    test('有有效授权的学习者进班级工作空间（仅被授权班）', () {
      final d = decideHome(platformAdmin: false, grants: const [grant]);
      expect(d.kind, HomeKind.adminShell);
      expect(d.platformAdmin, isFalse);
      expect(d.grants.single.classId, 'c1');
    });

    test('只有已收回的授权无权限', () {
      const revoked = ClassAdminGrant(
        id: 'g2',
        classId: 'c1',
        learnerId: 'l1',
        status: 'revoked',
      );
      final d = decideHome(platformAdmin: false, grants: const [revoked]);
      expect(d.kind, HomeKind.noAccess);
    });

    test('无任何授权无权限（不再有学员入口）', () {
      final d = decideHome(platformAdmin: false, grants: const []);
      expect(d.kind, HomeKind.noAccess);
    });
  });

  testWidgets('平台管理员登录后进入班级工作空间，含设置入口', (tester) async {
    final auth = AuthStore(token: 'adm-token');
    final authApi = AuthApi(
      authBaseUrl: 'http://auth.test',
      client: MockClient((req) async {
        if (req.url.path.endsWith('/userinfo')) {
          return _json({
            'sub': 'u-admin',
            'username': 'admin',
            'role': 'admin',
          });
        }
        return http.Response('not found', 404);
      }),
    );
    final client = MockClient((req) async {
      if (req.url.path == '/me/admin-classes') return _json(const []);
      if (req.url.path == '/classes') {
        return _json([
          {'id': 'c1', 'name': '甲班', 'status': 'running'},
        ]);
      }
      if (req.url.path == '/classes/c1/admins') return _json(const []);
      if (req.url.path == '/classes/c1/enrollments') {
        return _json({'enrollments': const []});
      }
      return _json(const []);
    });

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(
          auth: auth,
          authApi: authApi,
          grantApi: GrantApi(
            auth: auth,
            baseUrl: 'http://learn.test',
            client: client,
          ),
          adminApi: AdminApi(
            auth: auth,
            baseUrl: 'http://learn.test',
            client: client,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('班级工作空间'), findsWidgets);
    expect(find.text('甲班'), findsWidgets);
    // 平台管理员导航有「设置」
    expect(find.text('设置'), findsWidgets);
  });

  testWidgets('班级管理员登录后只看到被授权班级，且看不到设置', (tester) async {
    final auth = AuthStore(token: 'mon-token');
    final authApi = AuthApi(
      authBaseUrl: 'http://auth.test',
      client: MockClient((req) async {
        if (req.url.path.endsWith('/userinfo')) {
          return _json({'sub': 'u-mon', 'username': 'mon', 'role': 'user'});
        }
        return http.Response('not found', 404);
      }),
    );
    final client = MockClient((req) async {
      if (req.url.path == '/me/admin-classes') {
        return _json([
          {
            'id': 'g1',
            'class_id': 'c1',
            'learner_id': 'l1',
            'status': 'active',
          },
        ]);
      }
      if (req.url.path == '/classes') {
        return _json([
          {'id': 'c1', 'name': '甲班', 'status': 'running'},
          {'id': 'c2', 'name': '乙班', 'status': 'running'},
        ]);
      }
      if (req.url.path == '/classes/c1/enrollments') {
        return _json({'enrollments': const []});
      }
      if (req.url.path == '/learners' || req.url.path == '/artifacts') {
        return _json(const []);
      }
      return _json(const []);
    });
    final grantApi = GrantApi(
      auth: auth,
      baseUrl: 'http://learn.test',
      client: client,
    );
    final adminApi = AdminApi(
      auth: auth,
      baseUrl: 'http://learn.test',
      client: client,
    );

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(
          auth: auth,
          authApi: authApi,
          grantApi: grantApi,
          adminApi: adminApi,
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('班级工作空间'), findsOneWidget);
    expect(find.text('甲班'), findsWidgets);
    // 未被授权的乙班不进入切换器选项
    await tester.tap(find.text('甲班').first);
    await tester.pumpAndSettle();
    expect(find.text('乙班'), findsNothing);
    // 班级管理员看不到设置与管理员授权
    expect(find.text('设置'), findsNothing);
    expect(find.text('管理员授权'), findsNothing);
    expect(find.byIcon(Icons.settings_outlined), findsNothing);
    expect(find.byIcon(Icons.settings), findsNothing);
  });

  testWidgets('无授权账号显示无权限并可退出', (tester) async {
    final auth = AuthStore(token: 'none-token');
    final authApi = AuthApi(
      authBaseUrl: 'http://auth.test',
      client: MockClient((req) async {
        if (req.url.path.endsWith('/userinfo')) {
          return _json({'sub': 'u-none', 'username': 'none', 'role': 'user'});
        }
        return http.Response('not found', 404);
      }),
    );
    final grantApi = GrantApi(
      auth: auth,
      baseUrl: 'http://learn.test',
      client: MockClient((req) async => _json(const [])),
    );

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(auth: auth, authApi: authApi, grantApi: grantApi),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('当前账号没有班级管理权限'), findsOneWidget);
    await tester.tap(find.text('退出登录'));
    await tester.pumpAndSettle();
    expect(find.text('退出登录'), findsNothing);
    expect(auth.isLoggedIn, isFalse);
  });

  testWidgets('设置页：管理员授权区块授予与收回', (tester) async {
    var grants = <Map<String, dynamic>>[];
    final auth = AuthStore(token: 'adm-token');
    final grantApi = GrantApi(
      auth: auth,
      baseUrl: 'http://learn.test',
      client: MockClient((req) async {
        if (req.url.path == '/classes/c1/admins' && req.method == 'GET') {
          return _json(grants);
        }
        if (req.url.path == '/classes/c1/admins' && req.method == 'POST') {
          final body = jsonDecode(req.body) as Map<String, dynamic>;
          final g = {
            'id': 'g-${grants.length + 1}',
            'class_id': 'c1',
            'learner_id': body['learner_id'],
            'granted_by': 'u-admin',
            'granted_at': '2026-12-30T10:00:00Z',
            'status': 'active',
          };
          grants = [...grants, g];
          return _json(g, 201);
        }
        if (req.url.path.startsWith('/admins/') &&
            req.url.path.endsWith('/revoke')) {
          final id = req.url.path.split('/')[2];
          final idx = grants.indexWhere((g) => g['id'] == id);
          final revoked = {
            ...grants[idx],
            'status': 'revoked',
            'revoked_by': 'u-admin',
            'revoked_at': '2026-12-30T11:00:00Z',
          };
          grants = [...grants]..[idx] = revoked;
          return _json(revoked);
        }
        if (req.url.path == '/learners') {
          return _json([
            {'id': 'l1', 'user_id': 'u1', 'name': '张三'},
          ]);
        }
        if (req.url.path == '/classes') {
          return _json([
            {'id': 'c1', 'name': '甲班', 'status': 'running'},
          ]);
        }
        return _json(const []);
      }),
    );

    await tester.pumpWidget(
      MaterialApp(
        home: AdminShell(
          api: AdminApi(
            auth: auth,
            baseUrl: 'http://learn.test',
            client: MockClient((req) async {
              if (req.url.path == '/classes') {
                return _json([
                  {'id': 'c1', 'name': '甲班', 'status': 'running'},
                ]);
              }
              if (req.url.path == '/classes/c1/enrollments') {
                return _json({'enrollments': const []});
              }
              if (req.url.path == '/learners') {
                return _json([
                  {'id': 'l1', 'user_id': 'u1', 'name': '张三'},
                ]);
              }
              return _json(const []);
            }),
          ),
          grantApi: grantApi,
          platformAdmin: true,
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 桌面宽屏：切到设置页（导航栏用设置图标定位，未选中项在紧凑栏不显示文字）
    await tester.tap(find.byIcon(Icons.settings_outlined));
    await tester.pumpAndSettle();
    expect(find.text('设置'), findsWidgets);
    expect(find.byKey(const Key('settings-grants-section')), findsOneWidget);
    expect(find.text('管理员授权'), findsWidgets);
    expect(find.text('本班还没有班级管理员授权'), findsOneWidget);

    await tester.tap(find.byKey(const Key('grant-open-button')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grant-learner-l1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grant-submit')));
    await tester.pumpAndSettle();

    expect(find.text('张三'), findsWidgets);
    expect(find.textContaining('有效'), findsWidgets);

    await tester.tap(find.byKey(const Key('grant-revoke-g-1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grant-revoke-confirm')));
    await tester.pumpAndSettle();

    expect(find.textContaining('已收回'), findsWidgets);
    expect(find.byKey(const Key('grant-revoke-g-1')), findsNothing);
  });
}
