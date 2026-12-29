// 学员目录（带 token）：任命成员时选择 learner。
import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/learner.dart';
import 'auth_store.dart';

class LearnersApi {
  LearnersApi({http.Client? client, required this.auth, String? baseUrl})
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

  Future<List<Learner>> fetchLearners() async {
    final resp = await _client
        .get(
          Uri.parse('$baseUrl/learners'),
          headers: {
            if (auth.token != null) 'Authorization': 'Bearer ${auth.token}',
          },
        )
        .timeout(const Duration(seconds: 15));
    if (resp.statusCode != 200) {
      throw LearnersApiException('HTTP ${resp.statusCode}');
    }
    final rows = jsonDecode(utf8.decode(resp.bodyBytes)) as List<dynamic>;
    return rows
        .whereType<Map<String, dynamic>>()
        .map(Learner.fromJson)
        .toList();
  }
}

class LearnersApiException implements Exception {
  const LearnersApiException(this.message);
  final String message;
  @override
  String toString() => message;
}
