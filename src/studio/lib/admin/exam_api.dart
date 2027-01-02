// 考试与资格 API：考试队列（GET /exams、GET /exams/{id}/submissions、GET /exams/{id}/grades）、
// 评分写入（POST /exams/{id}/grades）、资格当前名单、学员资格与事件历史（只读）。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/exam.dart';
import 'assignment_api.dart';
import 'auth_store.dart';

class ExamApi {
  ExamApi({http.Client? client, required this.auth, String? baseUrl})
    : _client = client ?? http.Client(),
      baseUrl = baseUrl ?? AssignmentApi.defaultLearnBaseUrl();

  final http.Client _client;
  final AuthStore auth;
  final String baseUrl;

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    if (auth.token != null) 'Authorization': 'Bearer ${auth.token}',
  };

  String _query(Map<String, String> values) {
    final parts = values.entries
        .where((e) => e.value.isNotEmpty)
        .map(
          (e) =>
              '${Uri.encodeQueryComponent(e.key)}=${Uri.encodeQueryComponent(e.value)}',
        )
        .toList();
    return parts.isEmpty ? '' : '?${parts.join('&')}';
  }

  Future<List<Exam>> listExams({String? classId}) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/exams${_query({'class_id': classId ?? ''})}'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows.whereType<Map<String, dynamic>>().map(Exam.fromJson).toList();
  }

  Future<List<ExamSubmission>> listSubmissions(String examId) async {
    final resp = await _client
        .get(
          Uri.parse(
            '$baseUrl/exams/${Uri.encodeComponent(examId)}/submissions',
          ),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(ExamSubmission.fromJson)
        .toList();
  }

  Future<List<ExamGrade>> listGrades(String examId) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/exams/${Uri.encodeComponent(examId)}/grades'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(ExamGrade.fromJson)
        .toList();
  }

  Future<ExamGrade> submitGrade({
    required String examId,
    required String learnerId,
    required List<ExamCheck> checks,
    required String conclusion,
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/exams/${Uri.encodeComponent(examId)}/grades'),
          headers: _headers,
          body: jsonEncode({
            'learner_id': learnerId,
            'checks': checks.map((c) => c.toJson()).toList(),
            'conclusion': conclusion,
          }),
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200 && resp.statusCode != 201) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    return ExamGrade.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  Future<List<Entitlement>> listEntitlements({String? course}) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/entitlements${_query({'course': course ?? ''})}'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Entitlement.fromJson)
        .toList();
  }

  Future<List<Entitlement>> listLearnerEntitlements(
    String learnerSlug, {
    String? course,
  }) async {
    final resp = await _client
        .get(
          Uri.parse(
            '$baseUrl/learners/${Uri.encodeComponent(learnerSlug)}/entitlements'
            '${_query({'course': course ?? ''})}',
          ),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Entitlement.fromJson)
        .toList();
  }

  Future<List<EntitlementEvent>> listEntitlementHistory(
    String learnerSlug, {
    String? course,
  }) async {
    final resp = await _client
        .get(
          Uri.parse(
            '$baseUrl/learners/${Uri.encodeComponent(learnerSlug)}/entitlements/history'
            '${_query({'course': course ?? ''})}',
          ),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw AssignmentApiException(_error(resp), resp.statusCode);
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes));
    if (rows is! List) return const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(EntitlementEvent.fromJson)
        .toList();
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
