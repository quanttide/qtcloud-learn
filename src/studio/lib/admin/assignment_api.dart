// 作业循环 API：作业列表/布置 + 按学籍名单对账（只读 GET）。
// 写操作只用 GET/POST（FC HTTP 触发器在平台层拦截 PATCH）。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/assignment.dart';
import 'auth_store.dart';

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
        .get(
          Uri.parse('$baseUrl/classes/$classId/assignments'),
          headers: _headers,
        )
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

  /// 原生学籍对账：服务端以本班 Enrollment 名单 + 本作业提交记录算出
  /// 已交/未交/名单外；不再发送粘贴名单或提交记录。
  Future<ReconcileSummary> reconcile(String assignmentId) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/assignments/$assignmentId/reconcile'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    return ReconcileSummary.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  Future<List<ReconcileException>> listExceptions(String assignmentId) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/assignments/$assignmentId/exceptions'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    final rows = decoded is Map<String, dynamic>
        ? decoded['exceptions']
        : decoded;
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(ReconcileException.fromJson)
        .toList();
  }

  /// 处理一条例外并留痕；可重复处理，记录追加保存。
  Future<ReconcileException> handleException({
    required String assignmentId,
    required String learnerId,
    required String resolution,
    String note = '',
  }) async {
    final resp = await _client
        .post(
          Uri.parse(
            '$baseUrl/assignments/$assignmentId/exceptions/'
            '${Uri.encodeComponent(learnerId)}/handle',
          ),
          headers: _headers,
          body: jsonEncode({
            'resolution': resolution,
            if (note.isNotEmpty) 'note': note,
          }),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    return ReconcileException.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  String _error(http.Response resp) {
    try {
      final body =
          jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
      final err = body['error'];
      if (err is Map<String, dynamic>) {
        return (err['message'] ?? err['code']).toString();
      }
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
