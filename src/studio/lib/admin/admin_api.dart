// 后台数据 API：学员、班级学籍、作品（qtcloud-learn provider，根路径无版本前缀）。
// 读接口：GET /learners、GET /classes/{id}/enrollments、GET /artifacts。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/admin_class.dart';
import '../models/artifact.dart';
import '../models/class_enrollment.dart';
import '../models/learner.dart';
import 'auth_store.dart';

/// 默认后台 API 地址（--dart-define=QTCLOUD_LEARN_API_URL=... 注入生产网关）。
String defaultAdminBaseUrl() {
  const String fromEnv = String.fromEnvironment('QTCLOUD_LEARN_API_URL');
  if (fromEnv.isNotEmpty) {
    return fromEnv;
  }
  return 'http://localhost:8080';
}

class AdminApiException implements Exception {
  const AdminApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  @override
  String toString() => message;
}

class AdminApi {
  AdminApi({http.Client? client, String? baseUrl, this.auth})
    : _client = client ?? http.Client(),
      baseUrl = baseUrl ?? defaultAdminBaseUrl();

  final http.Client _client;
  final String baseUrl;
  final AuthStore? auth;

  Map<String, String> get _headers => {
    if (auth?.token != null) 'Authorization': 'Bearer ${auth!.token}',
  };

  /// 学员档案（后台学员表）。GET /learners 返回数组。
  Future<List<Learner>> fetchLearners() async {
    final rows = await _getList('/learners');
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Learner.fromJson)
        .toList();
  }

  /// 班级列表（顶部班级工作空间切换器）。GET /classes 返回数组。
  Future<List<AdminClass>> fetchClasses() async {
    final rows = await _getList('/classes');
    return rows
        .whereType<Map<String, dynamic>>()
        .map(AdminClass.fromJson)
        .toList();
  }

  /// 班级学籍名单。GET /classes/{id}/enrollments 返回 `{enrollments: [...]}`。
  Future<List<ClassEnrollment>> fetchClassEnrollments(String classId) async {
    final resp = await _get(
      '/classes/${Uri.encodeComponent(classId)}/enrollments',
    );
    if (resp.statusCode != 200) {
      throw AdminApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    final rows = decoded is Map<String, dynamic>
        ? (decoded['enrollments'] as List<dynamic>? ?? const [])
        : decoded is List
        ? decoded
        : const [];
    return rows
        .whereType<Map<String, dynamic>>()
        .map(ClassEnrollment.fromJson)
        .toList();
  }

  /// 学生作品（后台成果仓库）。GET /artifacts 返回数组，支持按学员、班级与作业筛选。
  Future<List<LearnArtifact>> fetchArtifacts({
    String? learnerId,
    String? classId,
    String? className,
    String? assignmentId,
  }) async {
    final query = <String, String>{
      if (learnerId != null && learnerId.isNotEmpty) 'learner_id': learnerId,
      if (classId != null && classId.isNotEmpty) 'class_id': classId,
      if (className != null && className.isNotEmpty) 'class_name': className,
      if (assignmentId != null && assignmentId.isNotEmpty)
        'assignment_id': assignmentId,
    };
    final qs = query.entries
        .map(
          (e) =>
              '${Uri.encodeQueryComponent(e.key)}=${Uri.encodeQueryComponent(e.value)}',
        )
        .join('&');
    final rows = await _getList(qs.isEmpty ? '/artifacts' : '/artifacts?$qs');
    return rows
        .whereType<Map<String, dynamic>>()
        .map(LearnArtifact.fromJson)
        .toList();
  }

  /// 把作品关联到作业（或传空串解除关联）。PUT /artifacts/{id} 整份替换，
  /// 因此先读完整作品对象，只改 assignment_id 再回写，避免丢失既有字段。
  Future<LearnArtifact> setArtifactAssignment(
    String artifactId,
    String assignmentId,
  ) async {
    final encoded = Uri.encodeComponent(artifactId);
    final resp = await _get('/artifacts/$encoded');
    if (resp.statusCode != 200) {
      throw AdminApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    body['assignment_id'] = assignmentId;
    final put = await _client
        .put(
          Uri.parse('$baseUrl/artifacts/$encoded'),
          headers: {
            'Content-Type': 'application/json',
            if (auth?.token != null) 'Authorization': 'Bearer ${auth!.token}',
          },
          body: jsonEncode(body),
        )
        .timeout(const Duration(seconds: 15));
    if (put.statusCode != 200) {
      throw AdminApiException('HTTP ${put.statusCode}', put.statusCode);
    }
    return LearnArtifact.fromJson(
      jsonDecode(utf8.decode(put.bodyBytes)) as Map<String, dynamic>,
    );
  }

  Future<List<dynamic>> _getList(String path) async {
    final resp = await _get(path);
    if (resp.statusCode != 200) {
      throw AdminApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    return decoded is List ? decoded : const [];
  }

  Future<http.Response> _get(String path) {
    return _client
        .get(Uri.parse('$baseUrl$path'), headers: _headers)
        .timeout(const Duration(seconds: 15));
  }
}
