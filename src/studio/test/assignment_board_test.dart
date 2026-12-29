// 作业核对台端到端 widget 测试：模拟 provider HTTP，走班委关键用户流程：
// 粘贴名单/提交 → 开始核对 → 看到四分类结果；覆盖空名单校验、越权反馈、布置作业。
// 用超高视口让 ListView 一次构建全部子节点，避免多 Scrollable 滚动竞争。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/assignment_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/pages/assignment_board_page.dart';

MockClient _boardClient({int reconcileStatus = 200}) {
  return MockClient((request) async {
    final path = request.url.path;
    if (request.method == 'GET' && path.endsWith('/assignments')) {
      return http.Response(jsonEncode([
        {'id': 'a1', 'class_id': 'c1', 'title': '第1周 · Issue', 'status': 'published'},
      ]), 200, headers: {'content-type': 'application/json'});
    }
    if (request.method == 'POST' && path.endsWith('/assignments')) {
      return http.Response(
        jsonEncode({'id': 'a-new', 'class_id': 'c1', 'title': '新作业', 'status': 'published'}),
        201,
        headers: {'content-type': 'application/json'},
      );
    }
    if (path.endsWith('/assignments/reconcile')) {
      if (reconcileStatus != 200) {
        return http.Response(
          jsonEncode({'error': {'code': 'forbidden', 'message': 'action not permitted'}}),
          reconcileStatus,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response(jsonEncode({
        'total_roster': 3,
        'submitted': 1,
        'missing': 2,
        'outside_roster': 1,
        'duplicate_names': 1,
        'rows': [
          {'name': '张三', 'status': 'submitted', 'count': 2, 'duplicate': true, 'latest_url': 'https://x/2'},
          {'name': '李四', 'status': 'missing'},
          {'name': '王五', 'status': 'missing'},
          {'name': '赵六', 'status': 'outside_roster'},
        ],
      }), 200, headers: {'content-type': 'application/json'});
    }
    return http.Response('{"error":"not found"}', 404, headers: {'content-type': 'application/json'});
  });
}

Widget _wrap(Widget child) => MaterialApp(home: child);

void _useTallSurface(WidgetTester tester) {
  tester.view.devicePixelRatio = 1.0;
  tester.view.physicalSize = const Size(1200, 9000);
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

void main() {
  testWidgets('班委粘贴名单与提交 → 核对 → 看到四分类与逐行结果', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(client: _boardClient(), auth: auth, baseUrl: 'http://fake');

    await tester.pumpWidget(_wrap(AssignmentBoardPage(
      api: api,
      classIds: const ['c1'],
      initialClassId: 'c1',
    )));
    await tester.pumpAndSettle();

    // 本班作业列表加载。
    expect(find.text('第1周 · Issue'), findsOneWidget);

    // 三个输入框：标题 + 名单 + 提交。
    final fields = find.byType(TextField);
    expect(fields, findsNWidgets(3));
    await tester.enterText(fields.at(1), '张三\n李四\n王五');
    await tester.enterText(fields.at(2), '张三\thttps://x/1\n张三\thttps://x/2\n赵六\thttps://x/3');
    await tester.pump();

    await tester.tap(find.widgetWithText(FilledButton, '开始核对'));
    await tester.pumpAndSettle();

    // 汇总 chips。
    expect(find.text('名单 3'), findsOneWidget);
    expect(find.text('已交 1'), findsOneWidget);
    expect(find.text('未交 2'), findsOneWidget);
    expect(find.text('名单外 1'), findsOneWidget);
    expect(find.text('重复 1'), findsOneWidget);

    // 逐行结果（张三同时出现在输入框与结果，故用 findsWidgets）。
    expect(find.text('张三'), findsWidgets);
    expect(find.text('李四'), findsWidgets);
    expect(find.text('王五'), findsWidgets);
    expect(find.text('赵六'), findsOneWidget);
    expect(find.textContaining('重复 2 次'), findsOneWidget);
  });

  testWidgets('名单为空时点核对给出提示，不发请求', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(client: _boardClient(), auth: auth, baseUrl: 'http://fake');
    await tester.pumpWidget(_wrap(AssignmentBoardPage(api: api, classIds: const ['c1'])));
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FilledButton, '开始核对'));
    await tester.pump(); // 让 SnackBar 入树（不等它自动消失）。
    expect(find.text('请先粘贴班级名单（每行一个名字）'), findsOneWidget);
  });

  testWidgets('核对返回 403 时显示错误信息（越权反馈）', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'student-token';
    final api = AssignmentApi(
      client: _boardClient(reconcileStatus: 403),
      auth: auth,
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(_wrap(AssignmentBoardPage(api: api, classIds: const ['c1'])));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField).at(1), '张三');
    await tester.pump();
    await tester.tap(find.widgetWithText(FilledButton, '开始核对'));
    await tester.pumpAndSettle();

    expect(find.textContaining('action not permitted'), findsOneWidget);
  });

  testWidgets('布置作业：输入标题点布置后出现成功提示', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(client: _boardClient(), auth: auth, baseUrl: 'http://fake');
    await tester.pumpWidget(_wrap(AssignmentBoardPage(api: api, classIds: const ['c1'])));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField).first, '新作业');
    await tester.tap(find.widgetWithText(FilledButton, '布置'));
    await tester.pumpAndSettle();

    expect(find.text('已布置：新作业'), findsOneWidget);
  });

  testWidgets('AppBar 帮助按钮打开使用说明对话框', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(client: _boardClient(), auth: auth, baseUrl: 'http://fake');
    await tester.pumpWidget(_wrap(AssignmentBoardPage(api: api, classIds: const ['c1'])));
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('使用帮助'));
    await tester.pumpAndSettle();
    expect(find.text('作业核对怎么用'), findsOneWidget);
    expect(find.textContaining('开始核对'), findsWidgets);
    await tester.tap(find.text('知道了'));
    await tester.pumpAndSettle();
    expect(find.text('作业核对怎么用'), findsNothing);
  });
}
