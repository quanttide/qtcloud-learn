// Studio v0.1.2-alpha.1：角色分流纯函数 + AdminEntry 登录后分流 widget 测试。
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_entry.dart';
import 'package:qtcloud_learn_studio/admin/auth_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/membership_api.dart';
import 'package:qtcloud_learn_studio/admin/role_router.dart';
import 'package:qtcloud_learn_studio/admin/student_api.dart';
import 'package:qtcloud_learn_studio/models/membership.dart';
import 'package:qtcloud_learn_studio/models/student_enrollment.dart';

void main() {
  group('decideHome', () {
    const m = ClassMembership(
      id: 'mem-1',
      classId: 'c1',
      learnerId: 'l1',
      role: 'study_committee',
    );

    test('平台 admin 进后台，即使无班级角色', () {
      final d = decideHome(platformAdmin: true, memberships: const []);
      expect(d.kind, HomeKind.adminShell);
    });

    test('有在任角色的学员进班委工作台', () {
      final d = decideHome(platformAdmin: false, memberships: const [m]);
      expect(d.kind, HomeKind.committeeBoard);
      expect(d.memberships.single.roleLabel, '学习委员');
    });

    test('只有已结束任期的学员无权限', () {
      const ended = ClassMembership(
        id: 'mem-2',
        classId: 'c1',
        learnerId: 'l1',
        role: 'monitor',
        status: 'ended',
      );
      final d = decideHome(platformAdmin: false, memberships: const [ended]);
      expect(d.kind, HomeKind.noAccess);
    });

    test('无任何角色无权限', () {
      final d = decideHome(platformAdmin: false, memberships: const []);
      expect(d.kind, HomeKind.noAccess);
    });

    test('无班委角色但有学籍进学员提交视图', () {
      const e = StudentEnrollment(id: 'c1:l1', classId: 'c1', learnerId: 'l1');
      final d = decideHome(
        platformAdmin: false,
        memberships: const [],
        enrollments: const [e],
      );
      expect(d.kind, HomeKind.studentHome);
      expect(d.enrollments.single.classId, 'c1');
    });
  });

  testWidgets('AdminEntry 班委登录后进入工作台并显示班级与角色', (tester) async {
    final auth = AuthStore(token: 'pat-test', username: 'xuewei');

    final authClient = MockClient((req) async {
      if (req.url.path.endsWith('/userinfo')) {
        return http.Response(
          jsonEncode({'sub': 'sub-1', 'role': ''}),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response('{}', 404);
    });
    final authApi = AuthApi(client: authClient, authBaseUrl: 'http://auth');

    final learnClient = MockClient((req) async {
      if (req.url.path == '/me/memberships') {
        return http.Response(
          jsonEncode([
            {
              'id': 'mem-1',
              'class_id': 'production-internship-1',
              'learner_id': 'learner-1',
              'role': 'monitor',
              'status': 'active',
            },
          ]),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response('{}', 404);
    });
    final membershipApi = MembershipApi(
      client: learnClient,
      auth: auth,
      baseUrl: 'http://learn',
    );

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(
          auth: auth,
          authApi: authApi,
          membershipApi: membershipApi,
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('班委工作台'), findsOneWidget);
    expect(find.text('production-internship-1'), findsOneWidget);
    expect(find.text('班长'), findsOneWidget);
    // 占位入口明确标待接入，不放假功能。
    expect(find.text('待接入'), findsWidgets);
  });

  testWidgets('AdminEntry 无角色账号显示无权限并可退出', (tester) async {
    final auth = AuthStore(token: 'pat-test', username: 'guest');

    final authClient = MockClient((req) async {
      if (req.url.path.endsWith('/userinfo')) {
        return http.Response(
          jsonEncode({'sub': 'sub-9', 'role': ''}),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response('{}', 404);
    });
    final authApi = AuthApi(client: authClient, authBaseUrl: 'http://auth');

    final learnClient = MockClient((req) async {
      if (req.url.path == '/me/memberships') {
        return http.Response(
          jsonEncode([]),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (req.url.path == '/enrollments') {
        return http.Response(
          jsonEncode({'enrollments': []}),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response('{}', 404);
    });
    final membershipApi = MembershipApi(
      client: learnClient,
      auth: auth,
      baseUrl: 'http://learn',
    );

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(
          auth: auth,
          authApi: authApi,
          membershipApi: membershipApi,
          studentApi: StudentApi(
            client: learnClient,
            auth: auth,
            baseUrl: 'http://learn',
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('当前账号没有班级管理角色'), findsOneWidget);
    await tester.tap(find.text('退出登录'));
    await tester.pumpAndSettle();
    // 回到登录页（未注入 AuthApi.login，仅校验登录表单出现）。
    expect(find.text('班委与教师登录'), findsOneWidget);
  });
}
