// Studio v0.1.4-alpha.1：学员用登录账号进入提交视图并提交；
// 断言提交请求体不含 learner_id/学号，页面没有学号输入框。
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_entry.dart';
import 'package:qtcloud_learn_studio/admin/auth_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/membership_api.dart';
import 'package:qtcloud_learn_studio/admin/student_api.dart';

void main() {
  testWidgets('AdminEntry 学员登录进入我的作业并用账号提交，无学号输入', (tester) async {
    tester.view.devicePixelRatio = 1.0;
    tester.view.physicalSize = const Size(1000, 3000);
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final auth = AuthStore(token: 'student-pat', username: 'student');
    final authApi = AuthApi(
      client: MockClient((req) async {
        if (req.url.path.endsWith('/userinfo')) {
          return http.Response(
            jsonEncode({'sub': 'u-student', 'role': ''}),
            200,
            headers: {'content-type': 'application/json'},
          );
        }
        return http.Response('{}', 404);
      }),
      authBaseUrl: 'http://auth',
    );

    var submitted = false;
    Map<String, dynamic>? submittedBody;
    final learnClient = MockClient((req) async {
      final path = req.url.path;
      if (path == '/me/memberships') {
        return http.Response(
          '[]',
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (path == '/enrollments') {
        return http.Response(
          jsonEncode({
            'enrollments': [
              {
                'id': 'c1:l-stu',
                'class_id': 'c1',
                'learner_id': 'l-stu',
                'username': 'student',
              },
            ],
          }),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (path == '/classes') {
        return http.Response(
          jsonEncode([
            {'id': 'c1', 'name': '生产实习班', 'status': 'running'},
          ]),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (path == '/classes/c1/assignments') {
        return http.Response(
          jsonEncode([
            {
              'id': 'a1',
              'class_id': 'c1',
              'title': '第1周作业',
              'status': 'published',
            },
          ]),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (path == '/me/submissions') {
        return http.Response(
          jsonEncode(
            submitted
                ? [
                    {
                      'id': 'sub-1',
                      'assignment_id': 'a1',
                      'class_id': 'c1',
                      'learner_id': 'l-stu',
                      'learner_name': '学员乙',
                      'url': 'https://x/my-work',
                      'submitted_at': '2026-12-30T00:00:00Z',
                    },
                  ]
                : [],
          ),
          200,
          headers: {'content-type': 'application/json'},
        );
      }
      if (req.method == 'POST' && path == '/assignments/a1/submissions') {
        submitted = true;
        submittedBody = jsonDecode(req.body) as Map<String, dynamic>;
        return http.Response(
          jsonEncode({
            'id': 'sub-1',
            'assignment_id': 'a1',
            'class_id': 'c1',
            'learner_id': 'l-stu',
            'learner_name': '学员乙',
            'url': 'https://x/my-work',
            'submitted_at': '2026-12-30T00:00:00Z',
          }),
          201,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response('{}', 404);
    });

    await tester.pumpWidget(
      MaterialApp(
        home: AdminEntry(
          auth: auth,
          authApi: authApi,
          membershipApi: MembershipApi(
            client: learnClient,
            auth: auth,
            baseUrl: 'http://learn',
          ),
          studentApi: StudentApi(
            client: learnClient,
            auth: auth,
            baseUrl: 'http://learn',
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('我的作业'), findsOneWidget);
    expect(find.text('生产实习班'), findsOneWidget);
    expect(find.text('第1周作业'), findsOneWidget);
    expect(find.text('以当前登录账号提交，无需填写学号。'), findsOneWidget);

    // 页面只有提交链接与备注两个输入框，不得出现学号/learner_id 输入。
    for (final field in tester.widgetList<TextField>(find.byType(TextField))) {
      final label = field.decoration?.labelText ?? '';
      expect(label.contains('学号'), isFalse);
      expect(label.toLowerCase().contains('learner'), isFalse);
    }

    await tester.enterText(
      find.byKey(const Key('student-url-a1')),
      'https://x/my-work',
    );
    await tester.tap(find.byKey(const Key('student-submit-a1')));
    await tester.pumpAndSettle();

    expect(submitted, isTrue);
    expect(submittedBody?['url'], 'https://x/my-work');
    expect(submittedBody?.containsKey('learner_id'), isFalse);
    expect(submittedBody?.containsKey('learner_name'), isFalse);
    expect(find.text('已提交：第1周作业'), findsOneWidget);
    expect(find.text('已提交'), findsWidgets);
  });
}
