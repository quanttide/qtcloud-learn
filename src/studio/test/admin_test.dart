// LMS 后台测试：AdminApi 解析学员/作品 + 后台学员表与成果页展示（注入内存替身，不发网络请求）。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/assignment_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/main_admin.dart';
import 'package:qtcloud_learn_studio/admin/admin_api.dart';

/// 内存 Mock 客户端：按路径返回预设 JSON。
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
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (path.endsWith('/classes')) {
      return http.Response(
        jsonEncode([
          {
            'id': 'ai-programming-1',
            'name': 'AI编程班',
            'course': 'ai-programming',
            'status': 'running',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (path == '/classes/ai-programming-1/assignments') {
      return http.Response(
        jsonEncode([
          {
            'id': 'asn-1',
            'class_id': 'ai-programming-1',
            'title': '第1周作业',
            'status': 'published',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (path.endsWith('/artifacts')) {
      return http.Response(
        jsonEncode([
          {
            'id': 'artifact-1',
            'learner_id': 'lea-1',
            'class_id': 'ai-programming-1',
            'class_name': 'AI编程班',
            'title': '滁州夜市 · 串串摊（复刻版）',
            'note': '照官方版复刻上线',
            'state': '已完成',
            'url': 'https://example.com/a1',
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

void _useDesktopSurface(WidgetTester tester) {
  tester.view.devicePixelRatio = 1.0;
  tester.view.physicalSize = const Size(1200, 900);
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

void main() {
  test('AdminApi 解析学员档案与作品列表', () async {
    final api = AdminApi(client: _mockClient(), baseUrl: 'http://fake');

    final learners = await api.fetchLearners();
    expect(learners.length, 1);
    expect(learners.first.name, '张三');
    expect(learners.first.userId, 'user-1');
    expect(learners.first.badge, '2 件作品');
    expect(learners.first.note, '课堂作品示例');

    final artifacts = await api.fetchArtifacts();
    expect(artifacts.length, 1);
    expect(artifacts.first.title, '滁州夜市 · 串串摊（复刻版）');
    expect(artifacts.first.className, 'AI编程班');
    expect(artifacts.first.state, '已完成');
    expect(artifacts.first.actionLabel, '打开作品 →');
  });

  testWidgets('AdminShell 宽屏侧栏四项 + 学员二级作品视图', (tester) async {
    _useDesktopSurface(tester);
    final client = _mockClient();
    final api = AdminApi(client: client, baseUrl: 'http://fake');
    final assignmentApi = AssignmentApi(
      client: client,
      auth: AuthStore(token: 'monitor-token'),
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(AdminApp(api: api, assignmentApi: assignmentApi));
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
      find.descendant(of: rail, matching: find.text('班级')),
      findsOneWidget,
    );
    expect(
      find.descendant(of: rail, matching: find.text('作业')),
      findsOneWidget,
    );
    expect(find.text('成果'), findsNothing);

    // 学员一级页：姓名/标识/计数/备注。
    await tester.tap(find.descendant(of: rail, matching: find.text('学员')));
    await tester.pumpAndSettle();
    expect(find.text('张三'), findsOneWidget);
    expect(find.text('lea-1'), findsOneWidget);
    expect(find.text('2 件作品'), findsOneWidget);
    expect(find.text('课堂作品示例'), findsOneWidget);

    // 作品/成果降级为学员模块内二级切换。
    await tester.tap(find.text('作品/成果'));
    await tester.pumpAndSettle();
    expect(find.text('滁州夜市 · 串串摊（复刻版）'), findsOneWidget);
    expect(find.text('已完成'), findsOneWidget);
  });

  testWidgets('班级页可从班级进入该班作业', (tester) async {
    _useDesktopSurface(tester);
    final client = _mockClient();
    final api = AdminApi(client: client, baseUrl: 'http://fake');
    final assignmentApi = AssignmentApi(
      client: client,
      auth: AuthStore(token: 'monitor-token'),
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(AdminApp(api: api, assignmentApi: assignmentApi));
    await tester.pumpAndSettle();

    await tester.tap(
      find.descendant(
        of: find.byType(NavigationRail),
        matching: find.text('班级'),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('AI编程班'), findsOneWidget);

    await tester.tap(
      find.byKey(const Key('open-class-assignments-ai-programming-1')),
    );
    await tester.pumpAndSettle();
    expect(find.text('第1周作业'), findsOneWidget);
  });

  testWidgets('390×844 手机端用汉堡抽屉承载同样四项导航，无底部导航', (tester) async {
    tester.view.devicePixelRatio = 1.0;
    tester.view.physicalSize = const Size(390, 844);
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final api = AdminApi(client: _mockClient(), baseUrl: 'http://fake');
    await tester.pumpWidget(AdminApp(api: api));
    await tester.pumpAndSettle();

    expect(find.byType(NavigationRail), findsNothing);
    expect(find.byType(BottomNavigationBar), findsNothing);
    expect(find.byKey(const Key('admin-menu-button')), findsOneWidget);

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
      ['概览', '学员', '班级', '作业'],
    );

    await tester.tap(find.descendant(of: drawer, matching: find.text('班级')));
    await tester.pumpAndSettle();
    expect(find.byType(Drawer), findsNothing);
    expect(find.text('AI编程班'), findsOneWidget);
  });
}
