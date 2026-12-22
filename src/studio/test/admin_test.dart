// LMS 后台测试：AdminApi 解析学员/作品 + 后台学员表与成果页展示（注入内存替身，不发网络请求）。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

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

  testWidgets('AdminShell 侧边栏三板块 + 学员表/成果页', (WidgetTester tester) async {
    final api = AdminApi(client: _mockClient(), baseUrl: 'http://fake');
    await tester.pumpWidget(AdminApp(api: api));
    await tester.pumpAndSettle();

    // 侧边栏
    expect(find.text('概览'), findsWidgets);
    expect(find.text('学员'), findsWidgets);
    expect(find.text('成果'), findsWidgets);

    // 切到学员 tab：姓名/标识/计数/备注
    await tester.tap(
      find.descendant(
        of: find.byType(NavigationRail),
        matching: find.text('学员'),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('张三'), findsOneWidget);
    expect(find.text('lea-1'), findsOneWidget);
    expect(find.text('2 件作品'), findsOneWidget);
    expect(find.text('课堂作品示例'), findsOneWidget);

    // 成果页：作品标题 + 状态 + 班级
    await tester.tap(
      find.descendant(
        of: find.byType(NavigationRail),
        matching: find.text('成果'),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('滁州夜市 · 串串摊（复刻版）'), findsOneWidget);
    expect(find.text('已完成'), findsOneWidget);
    expect(find.textContaining('AI编程班'), findsWidgets);
  });
}
