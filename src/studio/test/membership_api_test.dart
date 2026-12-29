import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_learn_studio/admin/auth_store.dart';
import 'package:qtcloud_learn_studio/admin/membership_api.dart';

void main() {
  test('fetchMyMemberships 对字面 null 响应容错为空列表（线上白屏回归）', () async {
    final api = MembershipApi(
      auth: AuthStore()..token = 't',
      baseUrl: 'http://fake',
      client: MockClient(
        (req) async => http.Response(
          'null',
          200,
          headers: {'content-type': 'application/json'},
        ),
      ),
    );
    final rows = await api.fetchMyMemberships();
    expect(rows, isEmpty);
  });

  test('fetchClassMemberships 对非数组对象容错为空列表', () async {
    final api = MembershipApi(
      auth: AuthStore()..token = 't',
      baseUrl: 'http://fake',
      client: MockClient(
        (req) async => http.Response(
          '{"error":{}}',
          200,
          headers: {'content-type': 'application/json'},
        ),
      ),
    );
    expect(await api.fetchClassMemberships('c1'), isEmpty);
  });
}
