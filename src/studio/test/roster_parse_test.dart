import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_learn_studio/admin/roster_parse.dart';

void main() {
  group('parseRoster', () {
    test('每行一个名字，去空行与重复', () {
      final r = parseRoster('张三\n李四\n\n张三\n');
      expect(r.map((e) => e.name).toList(), ['张三', '李四']);
    });

    test('从飞书制表符列中取姓名，跳过序号', () {
      final r = parseRoster('1\t张三\t计算机\n2\t李四\t软件');
      expect(r[0].name, '张三');
      expect(r[1].name, '李四');
    });
  });

  group('parseSubmissions', () {
    test('抽取姓名与 URL', () {
      final s = parseSubmissions('张三\thttps://a/1\n李四\thttps://b/2');
      expect(s[0].name, '张三');
      expect(s[0].url, 'https://a/1');
      expect(s[1].url, 'https://b/2');
    });

    test('整行只有 URL 与时间时不崩，保留 url', () {
      final s = parseSubmissions('https://x/y 2026-12-29');
      expect(s.single.url, 'https://x/y');
    });

    test('空文本返回空', () {
      expect(parseSubmissions('   \n'), isEmpty);
      expect(parseRoster(''), isEmpty);
    });
  });
}
