// 班级管理员授权 API：授予、收回、按班查看授权记录、我的被授权班级。
// 授权与收回仅平台管理员可用；/me/admin-classes 供登录后判定可管理的班级。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/admin_grant.dart';
import 'assignment_api.dart';
import 'auth_store.dart';

class GrantApi {
  GrantApi({http.Client? client, this.auth, String? baseUrl})
    : _client = client ?? http.Client(),
      baseUrl = baseUrl ?? AssignmentApi.defaultLearnBaseUrl();

  final http.Client _client;
  final AuthStore? auth;
  final String baseUrl;

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    if (auth?.token != null) 'Authorization': 'Bearer ${auth!.token}',
  };

  /// 我的有效班级管理员授权。GET /me/admin-classes 返回数组。
  Future<List<ClassAdminGrant>> myAdminClasses() async {
    final resp = await _client
        .get(Uri.parse('$baseUrl/me/admin-classes'), headers: _headers)
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw GrantApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    return _decodeList(resp);
  }

  /// 某班全部授权记录（含已收回）。GET /classes/{id}/admins 返回数组。
  Future<List<ClassAdminGrant>> listByClass(String classId) async {
    final resp = await _client
        .get(
          Uri.parse(
            '$baseUrl/classes/${Uri.encodeComponent(classId)}/admins',
          ),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw GrantApiException(_error(resp), resp.statusCode);
    }
    return _decodeList(resp);
  }

  /// 授予某学习者本班班级管理员权限。POST /classes/{id}/admins。
  Future<ClassAdminGrant> grant({
    required String classId,
    required String learnerId,
  }) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/classes/${Uri.encodeComponent(classId)}/admins'),
          headers: _headers,
          body: jsonEncode({'learner_id': learnerId}),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 201 && resp.statusCode != 200) {
      throw GrantApiException(_error(resp), resp.statusCode);
    }
    return ClassAdminGrant.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  /// 收回授权。POST /admins/{id}/revoke。
  Future<ClassAdminGrant> revoke(String id) async {
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/admins/${Uri.encodeComponent(id)}/revoke'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw GrantApiException(_error(resp), resp.statusCode);
    }
    return ClassAdminGrant.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  List<ClassAdminGrant> _decodeList(http.Response resp) {
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    if (decoded is! List) return const <ClassAdminGrant>[];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(ClassAdminGrant.fromJson)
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

class GrantApiException implements Exception {
  const GrantApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  @override
  String toString() => message;
}
