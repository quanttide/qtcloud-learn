// 后台数据 API：学员与作品（qtcloud-learn provider，根路径无版本前缀）。
// 读接口：GET /learners、GET /artifacts（数组响应）；写接口留待成果管理阶段。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/admin_class.dart';
import '../models/artifact.dart';
import '../models/learner.dart';

/// 默认后台 API 地址（--dart-define=QTCLOUD_LEARN_API_URL=... 注入生产网关）。
String defaultAdminBaseUrl() {
  const String fromEnv = String.fromEnvironment('QTCLOUD_LEARN_API_URL');
  if (fromEnv.isNotEmpty) {
    return fromEnv;
  }
  return 'http://localhost:8080';
}

class AdminApiException implements Exception {
  const AdminApiException(this.message);
  final String message;
  @override
  String toString() => message;
}

class AdminApi {
  AdminApi({http.Client? client, String? baseUrl})
    : _client = client ?? http.Client(),
      baseUrl = baseUrl ?? defaultAdminBaseUrl();

  final http.Client _client;
  final String baseUrl;

  /// 学员档案（后台学员表）。GET /learners 返回数组。
  Future<List<Learner>> fetchLearners() async {
    final rows = await _getList('/learners');
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Learner.fromJson)
        .toList();
  }

  /// 班级列表（管理壳班级入口）。GET /classes 返回数组。
  Future<List<AdminClass>> fetchClasses() async {
    final rows = await _getList('/classes');
    return rows
        .whereType<Map<String, dynamic>>()
        .map(AdminClass.fromJson)
        .toList();
  }

  /// 学生作品（后台成果仓库）。GET /artifacts 返回数组，支持按学员与班级筛选。
  Future<List<LearnArtifact>> fetchArtifacts({
    String? learnerId,
    String? classId,
    String? className,
  }) async {
    final query = <String, String>{
      if (learnerId != null && learnerId.isNotEmpty) 'learner_id': learnerId,
      if (classId != null && classId.isNotEmpty) 'class_id': classId,
      if (className != null && className.isNotEmpty) 'class_name': className,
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

  Future<List<dynamic>> _getList(String path) async {
    final resp = await _client
        .get(Uri.parse('$baseUrl$path'))
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw AdminApiException('HTTP ${resp.statusCode}');
    }
    return jsonDecode(utf8.decode(resp.bodyBytes)) as List<dynamic>;
  }
}
