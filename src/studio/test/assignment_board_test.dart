// 作业核对台端到端 widget 测试：模拟 provider HTTP，走班级管理员原生学籍核对：
// 选作业 → 查看核对 → 看到已交/未交/名单外；断言页面无粘贴入口。
// 用超高视口让 ListView 一次构建全部子节点，避免多 Scrollable 滚动竞争。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_api.dart';
import 'package:qtcloud_learn_studio/admin/assignment_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/pages/assignment_board_page.dart';

MockClient _boardClient({int reconcileStatus = 200}) {
  final exceptions = <Map<String, dynamic>>[
    {
      'assignment_id': 'a1',
      'class_id': 'c1',
      'learner_id': 'l2',
      'learner_name': '李四',
      'kind': 'missing',
      'status': 'open',
    },
    {
      'assignment_id': 'a1',
      'class_id': 'c1',
      'learner_id': 'l4',
      'learner_name': '赵六',
      'kind': 'outside_roster',
      'status': 'open',
      'latest_url': 'https://x/3',
    },
  ];
  return MockClient((request) async {
    final path = request.url.path;
    if (request.method == 'GET' && path.endsWith('/assignments')) {
      return http.Response(
        jsonEncode([
          {
            'id': 'a1',
            'class_id': 'c1',
            'title': '第1周 · Issue',
            'status': 'published',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'POST' && path.endsWith('/assignments')) {
      return http.Response(
        jsonEncode({
          'id': 'a-new',
          'class_id': 'c1',
          'title': '新作业',
          'status': 'published',
        }),
        201,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'GET' && path == '/assignments/a1/reconcile') {
      if (reconcileStatus != 200) {
        return http.Response(
          jsonEncode({
            'error': {
              'code': 'class_forbidden',
              'message': 'action not permitted',
            },
          }),
          reconcileStatus,
          headers: {'content-type': 'application/json'},
        );
      }
      return http.Response(
        jsonEncode({
          'total_roster': 3,
          'submitted': 1,
          'missing': 2,
          'outside_roster': 1,
          'duplicate_names': 1,
          'rows': [
            {
              'learner_id': 'l1',
              'name': '张三',
              'status': 'submitted',
              'count': 2,
              'duplicate': true,
              'latest_url': 'https://x/2',
            },
            {'learner_id': 'l2', 'name': '李四', 'status': 'missing'},
            {'learner_id': 'l3', 'name': '王五', 'status': 'missing'},
            {'name': '赵六', 'status': 'outside_roster'},
          ],
        }),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'GET' && path == '/assignments/a1/submissions') {
      return http.Response(
        jsonEncode([
          {
            'id': 's1',
            'assignment_id': 'a1',
            'class_id': 'c1',
            'learner_id': 'l1',
            'learner_name': '张三',
            'url': 'https://x/2',
            'source': 'self',
            'recorded_by': 'u-student',
            'recorded_by_name': 'zhangsan',
            'submitted_at': '2026-12-29T10:00:00Z',
          },
          {
            'id': 's2',
            'assignment_id': 'a1',
            'class_id': 'c1',
            'learner_id': 'l2',
            'learner_name': '李四',
            'url': 'https://x/4',
            'note': '纸质作业已收',
            'source': 'admin',
            'recorded_by': 'u-monitor',
            'recorded_by_name': 'monitor',
            'submitted_at': '2026-12-29T11:00:00Z',
          },
        ]),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'POST' &&
        path == '/admin/assignments/a1/submissions') {
      final body = jsonDecode(request.body) as Map<String, dynamic>;
      return http.Response(
        jsonEncode({
          'id': 's3',
          'assignment_id': 'a1',
          'class_id': 'c1',
          'learner_id': body['learner_id'],
          'learner_name': '王五',
          'url': body['url'],
          'note': body['note'],
          'source': 'admin',
          'recorded_by': 'u-monitor',
          'recorded_by_name': 'monitor',
          'submitted_at': '2026-12-29T12:00:00Z',
        }),
        201,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'GET' && path == '/assignments/a1/exceptions') {
      return http.Response(
        jsonEncode({'exceptions': exceptions}),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    if (request.method == 'POST' &&
        path.startsWith('/assignments/a1/exceptions/') &&
        path.endsWith('/handle')) {
      final learnerId = request.url.pathSegments[3];
      final body = jsonDecode(request.body) as Map<String, dynamic>;
      for (final item in exceptions) {
        if (item['learner_id'] == learnerId) {
          item['status'] = 'handled';
          item['resolution'] = body['resolution'];
          if ((body['note'] ?? '').toString().isNotEmpty) {
            item['note'] = body['note'];
          }
          item['handled_by'] = 'u-monitor';
          item['handled_by_name'] = 'monitor';
          item['handled_at'] = '2026-12-29T12:00:00Z';
          return http.Response(
            jsonEncode(item),
            200,
            headers: {'content-type': 'application/json'},
          );
        }
      }
      return http.Response(
        jsonEncode({
          'error': {
            'code': 'exception_not_found',
            'message': 'exception not found',
          },
        }),
        404,
        headers: {'content-type': 'application/json'},
      );
    }
    return http.Response(
      '{"error":"not found"}',
      404,
      headers: {'content-type': 'application/json'},
    );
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
  testWidgets('班级管理员选作业查看核对 → 看到已交/未交/名单外，无粘贴入口', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(
      client: _boardClient(),
      auth: auth,
      baseUrl: 'http://fake',
    );

    await tester.pumpWidget(
      _wrap(AssignmentBoardPage(api: api, classId: 'c1')),
    );
    await tester.pumpAndSettle();

    expect(find.text('第1周 · Issue'), findsOneWidget);
    // 页面只有作业标题输入框；不再有粘贴名单/提交框。
    expect(find.byType(TextField), findsOneWidget);
    expect(find.textContaining('粘贴'), findsNothing);
    expect(find.text('开始核对'), findsNothing);

    await tester.tap(find.widgetWithText(OutlinedButton, '查看核对'));
    await tester.pumpAndSettle();

    expect(find.text('名单 3'), findsOneWidget);
    expect(find.text('已交 1'), findsOneWidget);
    expect(find.text('未交 2'), findsOneWidget);
    expect(find.text('名单外 1'), findsOneWidget);
    expect(find.text('重复 1'), findsOneWidget);

    expect(find.text('张三'), findsWidgets);
    expect(find.text('李四'), findsWidgets);
    expect(find.text('王五'), findsWidgets);
    expect(find.text('赵六'), findsWidgets);
    expect(find.textContaining('重复 2 次'), findsOneWidget);
    expect(find.text('例外处理'), findsOneWidget);
    expect(find.textContaining('待处理'), findsWidgets);
    // 提交记录标出来源：本人提交 / 管理员补录（含操作人）
    expect(find.text('提交记录'), findsOneWidget);
    expect(find.textContaining('本人提交'), findsWidgets);
    expect(find.textContaining('管理员补录（操作人 monitor）'), findsWidgets);
  });

  testWidgets('班级管理员逐条处理例外：选择结论+备注后保存并显示留痕', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(
      client: _boardClient(),
      auth: auth,
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(
      _wrap(AssignmentBoardPage(api: api, classId: 'c1')),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(OutlinedButton, '查看核对'));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('exception-handle-l2')));
    await tester.pumpAndSettle();
    expect(find.text('处理例外 · 李四'), findsOneWidget);
    await tester.enterText(find.byKey(const Key('exception-note')), '已联系本人');
    await tester.tap(find.byKey(const Key('exception-save')));
    await tester.pumpAndSettle();

    expect(find.text('已处理：李四'), findsOneWidget);
    expect(find.textContaining('已处理：已确认'), findsWidgets);
    expect(find.textContaining('备注：已联系本人'), findsOneWidget);
    expect(find.textContaining('操作人：monitor'), findsOneWidget);
    expect(find.widgetWithText(OutlinedButton, '再处理'), findsWidgets);
  });

  testWidgets('核对返回 403 时显示错误信息（越权反馈）', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'student-token';
    final api = AssignmentApi(
      client: _boardClient(reconcileStatus: 403),
      auth: auth,
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(
      _wrap(AssignmentBoardPage(api: api, classId: 'c1')),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(OutlinedButton, '查看核对'));
    await tester.pumpAndSettle();

    expect(find.textContaining('action not permitted'), findsOneWidget);
  });

  testWidgets('布置作业：输入标题点布置后出现成功提示', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(
      client: _boardClient(),
      auth: auth,
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(
      _wrap(AssignmentBoardPage(api: api, classId: 'c1')),
    );
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField).first, '新作业');
    await tester.tap(find.widgetWithText(FilledButton, '布置'));
    await tester.pumpAndSettle();

    expect(find.text('已布置：新作业'), findsOneWidget);
  });

  testWidgets('AppBar 帮助按钮打开使用说明对话框', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final api = AssignmentApi(
      client: _boardClient(),
      auth: auth,
      baseUrl: 'http://fake',
    );
    await tester.pumpWidget(
      _wrap(AssignmentBoardPage(api: api, classId: 'c1')),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('使用帮助'));
    await tester.pumpAndSettle();
    expect(find.text('作业核对怎么用'), findsOneWidget);
    expect(find.textContaining('查看核对'), findsWidgets);
    expect(find.textContaining('不需要粘贴'), findsOneWidget);
    await tester.tap(find.text('知道了'));
    await tester.pumpAndSettle();
    expect(find.text('作业核对怎么用'), findsNothing);
  });

  testWidgets('管理员补录提交：从本班学籍名单选学员，填链接与备注后出现补录记录', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'monitor-token';
    final assignmentApi = AssignmentApi(
      client: _boardClient(),
      auth: auth,
      baseUrl: 'http://fake',
    );
    final adminApi = AdminApi(
      auth: auth,
      baseUrl: 'http://fake',
      client: MockClient((request) async {
        if (request.url.path == '/classes/c1/enrollments') {
          return http.Response(
            jsonEncode({
              'enrollments': [
                {'id': 'c1:l3', 'learner_id': 'l3', 'name': '王五'},
              ],
            }),
            200,
            headers: {'content-type': 'application/json'},
          );
        }
        if (request.url.path == '/artifacts') {
          return http.Response(
            '[]',
            200,
            headers: {'content-type': 'application/json'},
          );
        }
        return http.Response('{"error":"not found"}', 404);
      }),
    );

    await tester.pumpWidget(
      _wrap(
        AssignmentBoardPage(
          api: assignmentApi,
          classId: 'c1',
          adminApi: adminApi,
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('backfill-a1')));
    await tester.pumpAndSettle();
    expect(find.textContaining('补录提交 · 第1周 · Issue'), findsOneWidget);

    await tester.tap(find.byKey(const Key('backfill-learner-picker')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('王五').last);
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('backfill-url')),
      'https://x/paper',
    );
    await tester.enterText(
      find.byKey(const Key('backfill-note')),
      '纸质作业已收',
    );
    await tester.tap(find.byKey(const Key('backfill-submit')));
    await tester.pumpAndSettle();

    expect(find.text('已补录：王五'), findsOneWidget);
  });
}
