// 考试评分台与资格名单 widget 测试：模拟 provider HTTP，覆盖队列投影、判定闸门、资格名单/历史。

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/admin_api.dart';
import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/exam_api.dart';
import 'package:qtcloud_learn_studio/admin/pages/entitlements_page.dart';
import 'package:qtcloud_learn_studio/admin/pages/exam_grade_page.dart';
import 'package:qtcloud_learn_studio/admin/pages/exam_queue_page.dart';
import 'package:qtcloud_learn_studio/admin/pages/terms_page.dart';
import 'package:qtcloud_learn_studio/models/exam.dart';

http.Response _json(Object body, [int status = 200]) => http.Response(
  jsonEncode(body),
  status,
  headers: {'content-type': 'application/json; charset=utf-8'},
);

void _useTallSurface(WidgetTester tester) {
  tester.view.devicePixelRatio = 1.0;
  tester.view.physicalSize = const Size(1200, 9000);
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Widget _wrap(Widget child) => MaterialApp(home: Scaffold(body: child));

MockClient _queueClient() {
  return MockClient((request) async {
    final path = request.url.path;
    if (request.method == 'GET' && path == '/classes') {
      return _json([
        {'id': 'c1', 'name': '甲班', 'status': 'running', 'term': '2027-q1'},
      ]);
    }
    if (request.method == 'GET' && path == '/exams') {
      return _json([
        {
          'id': 'e1',
          'class_id': 'c1',
          'course_id': 'production-internship',
          'course_version': '2027.1',
          'attempts_limit': 1,
          'window': {
            'open': '2027-01-01T08:00:00Z',
            'close': '2027-01-01T20:00:00Z',
          },
          'status': 'open',
        },
      ]);
    }
    if (request.method == 'GET' && path == '/exams/e1/submissions') {
      return _json([
        {
          'id': 's1',
          'exam_id': 'e1',
          'learner_id': 'l1',
          'step': '提案',
          'round': 1,
          'payload': {'url': 'https://example.com/1'},
        },
        {
          'id': 's2',
          'exam_id': 'e1',
          'learner_id': 'l2',
          'step': '中期',
          'round': 1,
          'payload': {'url': 'https://example.com/2'},
        },
      ]);
    }
    if (request.method == 'GET' && path == '/exams/e1/grades') {
      return _json([
        {
          'id': 'g1',
          'exam_id': 'e1',
          'learner_id': 'l1',
          'checks': [],
          'conclusion': 'failed',
          'grader': 'admin',
          'history': [],
        },
      ]);
    }
    return _json({'error': 'not found'}, 404);
  });
}

void main() {
  testWidgets('考试队列按考试聚：显示班级、课程、窗口、已交轮次与待判条数', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'admin-token';
    final client = _queueClient();
    await tester.pumpWidget(
      _wrap(
        ExamQueuePage(
          api: ExamApi(auth: auth, baseUrl: 'http://fake', client: client),
          adminApi: AdminApi(
            auth: auth,
            baseUrl: 'http://fake',
            client: client,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('考试队列'), findsOneWidget);
    expect(find.text('班级：甲班'), findsOneWidget);
    expect(find.text('课程：production-internship'), findsOneWidget);
    expect(
      find.text('窗口：2027-01-01T08:00:00Z ~ 2027-01-01T20:00:00Z'),
      findsOneWidget,
    );
    expect(find.text('已交 2 轮次'), findsOneWidget);
    expect(find.text('待判 1 条'), findsOneWidget);
  });

  testWidgets('评分页：闸门项未过不得给通过；通过后改判再次提交显示历史留痕', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'admin-token';
    var postCount = 0;
    final client = MockClient((request) async {
      if (request.method == 'POST' && request.url.path == '/exams/e1/grades') {
        postCount++;
        final body = jsonDecode(request.body) as Map<String, dynamic>;
        if (postCount == 1) {
          return _json({
            'id': 'g1',
            'exam_id': 'e1',
            'learner_id': body['learner_id'],
            'checks': body['checks'],
            'conclusion': body['conclusion'],
            'grader': 'admin',
            'graded_at': '2027-01-01T10:00:00Z',
            'history': [],
          }, 201);
        }
        return _json({
          'id': 'g1',
          'exam_id': 'e1',
          'learner_id': body['learner_id'],
          'checks': body['checks'],
          'conclusion': body['conclusion'],
          'grader': 'admin',
          'graded_at': '2027-01-01T10:05:00Z',
          'history': [
            {
              'checks': [],
              'conclusion': 'passed',
              'grader': 'admin',
              'graded_at': '2027-01-01T10:00:00Z',
            },
          ],
        }, 200);
      }
      return _json({'error': 'not found'}, 404);
    });
    const exam = Exam(
      id: 'e1',
      classId: 'c1',
      courseId: 'production-internship',
      window: ExamWindow(
        open: '2027-01-01T08:00:00Z',
        close: '2027-01-01T20:00:00Z',
      ),
      status: 'open',
    );
    await tester.pumpWidget(
      _wrap(
        ExamGradePage(
          api: ExamApi(auth: auth, baseUrl: 'http://fake', client: client),
          exam: exam,
          submissions: const [
            ExamSubmission(
              id: 's1',
              examId: 'e1',
              learnerId: 'l1',
              step: '提案',
              round: 1,
            ),
          ],
          initialLearnerId: 'l1',
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 全部通过后，把闸门项 cri-294 改回不通过；选「通过」提交被拦。
    await tester.tap(find.byKey(const Key('grade-all-passed')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('criterion-switch-cri-294')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('conclusion-passed')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grade-submit')));
    await tester.pumpAndSettle();
    expect(find.text('闸门项未通过，不得给通过'), findsOneWidget);
    expect(postCount, 0);

    // 恢复闸门项后提交通过
    await tester.tap(find.byKey(const Key('criterion-switch-cri-294')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grade-submit')));
    await tester.pumpAndSettle();
    expect(postCount, 1);
    expect(find.text('判定结论：通过'), findsOneWidget);
    expect(find.text('改判留痕：0 条'), findsOneWidget);

    // 改判：一条不通过 + 结论不通过，再提交看到 history 留痕
    await tester.tap(find.byKey(const Key('criterion-switch-cri-295')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('conclusion-failed')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('grade-submit')));
    await tester.pumpAndSettle();
    expect(postCount, 2);
    expect(find.text('改判留痕：1 条'), findsOneWidget);
    expect(find.textContaining('历史 1：通过'), findsOneWidget);
  });

  testWidgets('资格名单按课程列已发资格与未通过者，并可查看资格历史', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'admin-token';
    final client = MockClient((request) async {
      final path = request.url.path;
      if (request.method == 'GET' && path == '/entitlements') {
        return _json([
          {
            'learner_id': 'l1',
            'course_id': 'production-internship',
            'exam_id': 'e1',
            'course_version': '2027.1',
            'conclusion': 'passed',
            'granted_at': '2027-01-01T09:00:00Z',
          },
        ]);
      }
      if (request.method == 'GET' && path == '/learners') {
        return _json([
          {'id': 'l1', 'name': '张三', 'slug': 'alice'},
          {'id': 'l2', 'name': '李四', 'slug': 'bob'},
        ]);
      }
      if (request.method == 'GET' && path == '/exams') {
        return _json([
          {
            'id': 'e1',
            'class_id': 'c1',
            'course_id': 'production-internship',
            'course_version': '2027.1',
            'status': 'open',
          },
        ]);
      }
      if (request.method == 'GET' && path == '/exams/e1/grades') {
        return _json([
          {
            'id': 'g2',
            'exam_id': 'e1',
            'learner_id': 'l2',
            'checks': [],
            'conclusion': 'failed',
            'grader': 'admin',
            'graded_at': '2027-01-01T10:00:00Z',
            'history': [],
          },
        ]);
      }
      if (request.method == 'GET' &&
          path == '/learners/alice/entitlements/history') {
        return _json([
          {
            'id': 'evt-1',
            'learner_id': 'l1',
            'course_id': 'production-internship',
            'exam_id': 'e1',
            'course_version': '2027.1',
            'kind': 'grant',
            'conclusion': 'passed',
            'at': '2027-01-01T09:00:00Z',
            'by': 'admin',
            'reason': '考试通过',
          },
          {
            'id': 'evt-2',
            'learner_id': 'l1',
            'course_id': 'production-internship',
            'exam_id': 'e1',
            'course_version': '2027.1',
            'kind': 'revoke',
            'conclusion': 'passed',
            'at': '2027-01-01T11:00:00Z',
            'by': 'admin',
            'reason': '材料造假',
          },
        ]);
      }
      return _json({'error': 'not found'}, 404);
    });
    await tester.pumpWidget(
      _wrap(
        EntitlementsPage(
          api: ExamApi(auth: auth, baseUrl: 'http://fake', client: client),
          adminApi: AdminApi(
            auth: auth,
            baseUrl: 'http://fake',
            client: client,
          ),
          initialCourse: 'production-internship',
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('课程：production-internship'), findsOneWidget);
    expect(find.text('张三'), findsOneWidget);
    expect(find.text('未通过：李四（考试 e1 · 2027-01-01T10:00:00Z）'), findsOneWidget);
    expect(find.textContaining('version'), findsNothing);

    await tester.tap(find.byKey(const Key('entitlement-history-l1')));
    await tester.pumpAndSettle();
    expect(find.textContaining('grant'), findsOneWidget);
    expect(find.textContaining('revoke'), findsOneWidget);
  });

  testWidgets('期次视图按 term 分组，归档班级只读展示', (tester) async {
    _useTallSurface(tester);
    final auth = AuthStore()..token = 'admin-token';
    final client = MockClient((request) async {
      if (request.method == 'GET' && request.url.path == '/classes') {
        return _json([
          {
            'id': 'c1',
            'name': '甲班',
            'status': 'running',
            'term': '2027-q1',
            'phase': 'teaching',
          },
          {
            'id': 'c0',
            'name': '旧班',
            'status': 'closed',
            'term': '2026-q4',
            'phase': 'archived',
          },
        ]);
      }
      return _json({'error': 'not found'}, 404);
    });
    await tester.pumpWidget(
      _wrap(
        TermsPage(
          api: AdminApi(auth: auth, baseUrl: 'http://fake', client: client),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('期次：2027-q1'), findsOneWidget);
    expect(find.text('期次：2026-q4'), findsOneWidget);
    expect(find.text('已归档 · 只读'), findsOneWidget);
    expect(find.text('甲班'), findsOneWidget);
    expect(find.text('旧班'), findsOneWidget);
  });
}
