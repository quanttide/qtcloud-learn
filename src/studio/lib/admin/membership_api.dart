// 班级成员角色 API：/me/memberships 与班级名单/任命/改任期。
// 所有请求带 AuthStore 的 Bearer token；401 由调用方回到登录态。

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/membership.dart';
import 'auth_store.dart';

class MembershipApi {
  MembershipApi({http.Client? client, required this.auth, String? baseUrl})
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

  /// 当前身份在各班级的在任角色。
  Future<List<ClassMembership>> fetchMyMemberships() async {
    final resp = await _client
        .get(Uri.parse('$baseUrl/me/memberships'), headers: _headers)
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw MembershipApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    return _decodeMembershipList(resp);
  }

  Future<List<ClassMembership>> fetchClassMemberships(String classId) async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/classes/$classId/memberships'),
          headers: _headers,
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw MembershipApiException('HTTP ${resp.statusCode}', resp.statusCode);
    }
    return _decodeMembershipList(resp);
  }

  // 网关/后端在「无数据」时历史上可能返回字面 null（已在 provider 修复），
  // 这里统一容错：只接受 List；null/Map/其他类型一律按空名单，绝不让类型转换白屏。
  List<ClassMembership> _decodeMembershipList(http.Response resp) {
    final decoded = jsonDecode(utf8.decode(resp.bodyBytes));
    if (decoded is! List) return const <ClassMembership>[];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(ClassMembership.fromJson)
        .toList();
  }

  Future<ClassMembership> appoint({
    required String classId,
    required String learnerId,
    required String role,
    List<String>? duty,
    String? termStart,
    String? termEnd,
  }) async {
    final start = (termStart != null && termStart.isNotEmpty)
        ? termStart
        : null;
    final end = (termEnd != null && termEnd.isNotEmpty) ? termEnd : null;
    final body = <String, dynamic>{
      'learner_id': learnerId,
      'role': role,
      'duty': ?duty,
      'term_start': ?start,
      'term_end': ?end,
    };
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/classes/$classId/memberships'),
          headers: _headers,
          body: jsonEncode(body),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 201 && resp.statusCode != 200) {
      throw MembershipApiException(_error(resp), resp.statusCode);
    }
    return ClassMembership.fromJson(
      jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
    );
  }

  Future<ClassMembership> updateMembership(
    String id,
    Map<String, dynamic> patch,
  ) async {
    // FC HTTP 触发器拦截 PATCH，统一走 POST 动作别名。
    final resp = await _client
        .post(
          Uri.parse('$baseUrl/memberships/$id/update'),
          headers: _headers,
          body: jsonEncode(patch),
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw MembershipApiException(_error(resp), resp.statusCode);
    }
    return ClassMembership.fromJson(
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

class MembershipApiException implements Exception {
  const MembershipApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  @override
  String toString() => message;
}
