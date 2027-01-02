// 班级工作空间测试：顶部切班驱动概览/学员/练习；无「班级」一级导航。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_api.dart';
import 'package:qtcloud_learn_studio/admin/assignment_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/main_admin.dart';

MockClient _mockClient() {
  return MockClient((request) async {
    final path = request.url.path;

    if (path.endsWith('/learners')) {
      return http.Response(
        jsonEncode([
          {
            'id': 'lea-1',
            'user_id': 'user-1',
            'name': '张三',
            'badge': '2 件作品',
            'note': '课堂作品示例',
          },
          {
            'id': 'lea-2',
            'user_id': 'user-2',
            'name': '李四',
            'badge': '1 件作品',
            'note': '产品班学员',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }

    if (path.endsWith('/classes')) {
      return http.Response(
        jsonEncode([
          {
            'id': 'c1',
            'name': 'AI编程班',
            'course': 'ai-programming',
            'status': 'running',
          },
          {
            'id': 'c2',
            'name': '产品实战班',
            'course': 'product-practice',
            'status': 'running',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }

    if (path == '/classes/c1/enrollments' ||
        path == '/classes/c2/enrollments') {
      final c1 = path.contains('/c1/');
      return http.Response(
        jsonEncode({
          'enrollments': [
            {
              'id': c1 ? 'e1' : 'e2',
              'class_id': c1 ? 'c1' : 'c2',
              'learner_id': c1 ? 'lea-1' : 'lea-2',
              'name': c1 ? '张三' : '李四',
              'username': c1 ? 'zhangsan' : 'lisi',
            },
          ],
        }),
        200,
        headers: {'content-type': 'application/json'},
      );
    }

    if (path == '/classes/c1/assignments' ||
        path == '/classes/c2/assignments') {
      final c1 = path.contains('/c1/');
      return http.Response(
        jsonEncode([
          {
            'id': c1 ? 'asn-1' : 'asn-2',
            'class_id': c1 ? 'c1' : 'c2',
            'title': c1 ? '第1周作业' : '产品作业',
            'status': 'published',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }

    if (path.endsWith('/artifacts')) {
      final classId = request.url.queryParameters['class_id'];
      final c2 = classId == 'c2';
      return http.Response(
        jsonEncode([
          {
            'id': c2 ? 'artifact-2' : 'artifact-1',
            'learner_id': c2 ? 'lea-2' : 'lea-1',
            'class_id': c2 ? 'c2' : 'c1',
            'class_name': c2 ? '产品实战班' : 'AI编程班',
            'title': c2 ? '产品原型' : '滁州夜市 · 串串摊（复刻版）',
            'note': '课堂作品',
            'state': '已完成',
            'url': 'https://example.com/a',
            'action': '打开作品 →',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }

    return http.Response('{"error":"not found"}', 404);
  });
}

void _desktop(WidgetTester tester) {
  tester.view.devicePixelRatio = 1.0;
  tester.view.physicalSize = const Size(1200, 900);
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Widget _app(MockClient client) {
  final api = AdminApi(client: client, baseUrl: 'http://fake');
  final assignmentApi = AssignmentApi(
    client: client,
    auth: AuthStore(token: 'monitor-token'),
    baseUrl: 'http://fake',
  );
  return AdminApp(api: api, assignmentApi: assignmentApi);
}

void main() {
  test('AdminApi 解析学员、班级学籍与作品', () async {
    final api = AdminApi(client: _mockClient(), baseUrl: 'http://fake');

    final learners = await api.fetchLearners();
    expect(learners.length, 2);
    expect(learners.first.name, '张三');

    final enrollments = await api.fetchClassEnrollments('c1');
    expect(enrollments.single.learnerId, 'lea-1');
    expect(enrollments.single.name, '张三');

    final artifacts = await api.fetchArtifacts(classId: 'c1');
    expect(artifacts.single.title, '滁州夜市 · 串串摊（复刻版）');
    expect(artifacts.single.className, 'AI编程班');
  });

  testWidgets('桌面端：顶部切班联动学员与练习，无班级一级导航', (tester) async {
    _desktop(tester);
    final client = _mockClient();
    await tester.pumpWidget(_app(client));
    await tester.pumpAndSettle();

    final rail = find.byType(NavigationRail);
    expect(rail, findsOneWidget);
    expect(
      find.descendant(of: rail, matching: find.text('概览')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: rail, matching: find.text('学员')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: rail, matching: find.text('练习')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: rail, matching: find.text('考试')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: rail, matching: find.text('设置')),
      findsOneWidget,
    );
    expect(find.descendant(of: rail, matching: find.text('班级')), findsNothing);

    // 初始 c1 概览：本班学籍 1、作品 1。
    expect(find.text('本班学籍'), findsOneWidget);
    expect(find.text('1'), findsWidgets);

    // 顶部切换到 c2，概览统计随班级刷新。
    await tester.tap(find.byKey(const Key('class-workspace-switcher')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('class-option-c2')));
    await tester.pumpAndSettle();
    expect(find.text('本班作品'), findsOneWidget);

    // c2 学员页。
    await tester.tap(find.descendant(of: rail, matching: find.text('学员')));
    await tester.pumpAndSettle();
    expect(find.text('李四'), findsOneWidget);
    expect(find.text('lea-2'), findsOneWidget);
    expect(find.text('作品/成果'), findsNothing);

    // c2 练习页：作品已并入练习行。
    await tester.tap(find.descendant(of: rail, matching: find.text('练习')));
    await tester.pumpAndSettle();
    expect(find.text('产品作业'), findsOneWidget);
    expect(find.text('第1周作业'), findsNothing);
    expect(find.textContaining('作品 1'), findsOneWidget);
  });

  testWidgets('390×844 手机端：汉堡抽屉五项（概览/学员/练习/考试/设置），顶部切换器可用，无底部导航', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1.0;
    tester.view.physicalSize = const Size(390, 844);
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final client = _mockClient();
    await tester.pumpWidget(_app(client));
    await tester.pumpAndSettle();

    expect(find.byType(NavigationRail), findsNothing);
    expect(find.byType(BottomNavigationBar), findsNothing);
    expect(find.byKey(const Key('admin-menu-button')), findsOneWidget);
    expect(find.byKey(const Key('class-workspace-switcher')), findsOneWidget);

    await tester.tap(find.byKey(const Key('admin-menu-button')));
    await tester.pumpAndSettle();

    final drawer = find.byType(Drawer);
    expect(
      tester
          .widgetList<ListTile>(
            find.descendant(of: drawer, matching: find.byType(ListTile)),
          )
          .map((t) => (t.title as Text).data)
          .toList(),
      ['概览', '学员', '练习', '考试', '设置'],
    );

    await tester.tap(find.descendant(of: drawer, matching: find.text('学员')));
    await tester.pumpAndSettle();
    expect(find.byType(Drawer), findsNothing);
    expect(find.text('张三'), findsOneWidget);

    // 手机顶部切换器存在；桌面级下拉的真实选择交互由桌面用例覆盖。
    expect(find.byKey(const Key('class-workspace-switcher')), findsOneWidget);
    expect(find.text('AI编程班'), findsOneWidget);
  });
}
