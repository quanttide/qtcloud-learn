// 作业循环 API：作业列表/布置 + 无状态名单核对。
// 写操作只用 GET/POST（FC HTTP 触发器在平台层拦截 PATCH）。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/assignment.dart';
import 'auth_store.dart';
import 'roster_parse.dart';

class AssignmentApi {
  AssignmentApi({http.Client? client, required this.auth, String? baseUrl})
    : _client = client ?? http.Client(),
      baseUrl = baseUrl ?? defaultLearnBaseUrl();

  final http.Client _client;
  final AuthStore auth;
  final String baseUrl;

  static String defaultLearnBaseUrl() {
    const fromEnv = String.fromEnvironment('QTCLOUD_LEARN_API_URL');
    if (fromEnv.isNotEmpty) return fromEnv.replaceFirst(RegExp(r'/$'), '');
    return 'http://localhost:8080';
  }

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    if (auth.token != null) 'Authorization': 'Bearer ${auth.token}',
  };

  Future<List<Assignment>> listByClass(String classId) async {
    final resp = await _client
        .get(Uri.parse('$baseUrl/classes/$classId/assignments'), headers: _headers)
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw AssignmentApiException('HTTP ${resp.statusCode}');
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes)) as List<dynamic>;
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Assignment.fromJson)
        .toList();
  }

  Future<Assignment> create({
    required String classId,
    required String title,
    String brief = '',
    String dueAt = '',
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/classes/$classId/assignments'),
          headers: _headers,
          body: jsonEncode({
            'class_id': classId,
            'title': title,
            if (brief.isNotEmpty) 'brief': brief,
            if (dueAt.isNotEmpty) 'due_at': dueAt,
          }),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 201 && resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    return Assignment.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  /// 无状态核对：直接发送粘贴解析出的名单/提交。
  Future<ReconcileSummary> reconcile({
    required String classId,
    required List<ParsedPerson> roster,
    required List<ParsedSubmission> submissions,
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/classes/$classId/assignments/reconcile'),
          headers: _headers,
          body: jsonEncode({
            'roster': roster
                .map((p) => {'learner_id': p.learnerId, 'name': p.name})
                .toList(),
            'submissions': submissions
                .map((s) => {
                  'learner_id': s.learnerId,
                  'name': s.name,
                  if (s.url.isNotEmpty) 'url': s.url,
                  if (s.submittedAt.isNotEmpty) 'submitted_at': s.submittedAt,
                })
                .toList(),
          }),
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    return ReconcileSummary.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  String _error(http.Response resp) {
    try {
      final body = jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
      final err = body['error'];
      if (err is Map<String, dynamic>) return (err['message'] ?? err['code']).toString();
      return body['message']?.toString() ?? 'HTTP ${resp.statusCode}';
    } on FormatException {
      return 'HTTP ${resp.statusCode}';
    }
  }
}

class AssignmentApiException implements Exception {
  const AssignmentApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  @override
  String toString() => message;
}
