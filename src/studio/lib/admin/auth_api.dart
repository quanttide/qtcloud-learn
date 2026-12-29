// 身份云登录：password grant 换 access token，并可拉取 userinfo 判定平台角色。
// 移植自 qtcloud-course Studio 已验证的接法；token 由 AuthStore 持有（alpha.1 内存态）。

import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

class AuthApi {
  AuthApi({http.Client? client, String? authBaseUrl})
    : _client = client ?? http.Client(),
      authBaseUrl = authBaseUrl ?? defaultAuthBaseUrl();

  final http.Client _client;
  final String authBaseUrl;

  static String defaultAuthBaseUrl() {
    const fromEnv = String.fromEnvironment('QTCLOUD_AUTH_API_BASE_URL');
    if (fromEnv.isNotEmpty) return fromEnv;
    if (kReleaseMode) return 'https://api.quanttide.com/qtcloud-auth';
    return 'http://localhost:8081';
  }

  Future<String> login({
    required String username,
    required String password,
  }) async {
    final resp = await _client
        .post(
          Uri.parse(
            '${authBaseUrl.replaceFirst(RegExp(r'/$'), '')}/oauth/token',
          ),
          headers: const {'Content-Type': 'application/x-www-form-urlencoded'},
          body: {
            'grant_type': 'password',
            'username': username,
            'password': password,
          },
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode < 200 || resp.statusCode >= 300) {
      throw AuthApiException(_errorMessage(resp), resp.statusCode);
    }
    final body =
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
    final token = body['access_token'] as String?;
    if (token == null || token.isEmpty) {
      throw const AuthApiException('登录失败：认证服务未返回 token');
    }
    return token;
  }

  /// GET /userinfo：返回身份云账号（含平台 role=admin/空、sub、username）。
  Future<Map<String, dynamic>> userInfo(String token) async {
    final resp = await _client
        .get(
          Uri.parse('${authBaseUrl.replaceFirst(RegExp(r'/$'), '')}/userinfo'),
          headers: {'Authorization': 'Bearer $token'},
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw AuthApiException(
        '获取账号信息失败（HTTP ${resp.statusCode}）',
        resp.statusCode,
      );
    }
    return jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
  }

  String _errorMessage(http.Response resp) {
    if (resp.statusCode >= 502 && resp.statusCode <= 504) {
      return '认证服务正在唤醒（首次访问可能约 1 分钟），请稍后重试';
    }
    try {
      final body =
          jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>;
      return body['error_description'] as String? ??
          body['error'] as String? ??
          '登录失败（HTTP ${resp.statusCode}）';
    } on FormatException {
      return '登录失败（HTTP ${resp.statusCode}）';
    }
  }
}

class AuthApiException implements Exception {
  const AuthApiException(this.message, [this.statusCode = 0]);
  final String message;
  final int statusCode;
  bool get waking => statusCode >= 502 && statusCode <= 504;
  @override
  String toString() => message;
}
