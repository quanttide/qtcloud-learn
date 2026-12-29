// 学员视图 API：本人学籍/班级/作业/提交。
// 身份只来自 AuthStore 的登录 token；请求体绝不发送 learner_id/学号。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/assignment.dart';
import '../models/student_enrollment.dart';
import 'auth_store.dart';

class StudentApi {
  StudentApi({http.Client? client, required this.auth, String? baseUrl})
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

  Future<List<StudentEnrollment>> fetchMyEnrollments() async {
    final resp = await _get('/enrollments');
    if (resp.statusCode != 200) {
      throw StudentApiException(_error(resp), resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    final rows = decoded is Map<String, dynamic>
        ? (decoded['enrollments'] as List<dynamic>?)
        : (decoded is List ? decoded : null);
    if (rows == null) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(StudentEnrollment.fromJson)
        .toList();
  }

  Future<List<StudentClass>> fetchClasses() async {
    final resp = await _get('/classes');
    if (resp.statusCode != 200) {
      throw StudentApiException(_error(resp), resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    if (decoded is! List) return const [];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(StudentClass.fromJson)
        .toList();
  }

  Future<List<Assignment>> fetchAssignments(String classId) async {
    final resp = await _get('/classes/$classId/assignments');
    if (resp.statusCode != 200) {
      throw StudentApiException(_error(resp), resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    if (decoded is! List) return const [];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(Assignment.fromJson)
        .toList();
  }

  Future<List<SubmissionRecord>> fetchMySubmissions({String? classId}) async {
    final query = (classId == null || classId.isEmpty)
        ? ''
        : '?class_id=${Uri.encodeQueryComponent(classId)}';
    final resp = await _get('/me/submissions$query');
    if (resp.statusCode != 200) {
      throw StudentApiException(_error(resp), resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    if (decoded is! List) return const [];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(SubmissionRecord.fromJson)
        .toList();
  }

  /// 以当前登录账号提交：只发送作业链接与备注，不发送 learner_id/学号。
  Future<SubmissionRecord> submit({
    required String assignmentId,
    required String url,
    String note = '',
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/assignments/$assignmentId/submissions'),
          headers: _headers,
          body: jsonEncode({'url': url, if (note.isNotEmpty) 'note': note}),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 201 && resp.statusCode != 200) {
      throw StudentApiException(_error(resp), resp.statusCode);
    }
    return SubmissionRecord.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  Future<http.Response> _get(String path) {
    return _client
        .get(Uri.parse('$baseUrl$path'), headers: _headers)
        .timeout(const Duration(seconds: 15));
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

class StudentApiException implements Exception {
  const StudentApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  @override
  String toString() => message;
}
