// 粘贴文本解析：把从飞书表格/群里复制的多行文本解析成名单与提交记录。
// 纯函数、无 Flutter 依赖，便于单测。

class ParsedPerson {
  const ParsedPerson({this.learnerId = '', required this.name});
  final String learnerId;
  final String name;
}

class ParsedSubmission {
  const ParsedSubmission({
    this.learnerId = '',
    required this.name,
    this.url = '',
    this.submittedAt = '',
  });
  final String learnerId;
  final String name;
  final String url;
  final String submittedAt;
}

/// 解析名单：每行一个名字；若含制表符/逗号/多空格列，取第一个非空、非纯 URL 的短列作为姓名。
/// 支持「姓名」「序号 姓名」「姓名 学号」等常见复制形态。
List<ParsedPerson> parseRoster(String raw) {
  final out = <ParsedPerson>[];
  final seen = <String>{};
  for (var line in raw.split(RegExp(r'[\r\n]+'))) {
    line = line.trim();
    if (line.isEmpty) continue;
    var cells = line.split(RegExp(r'\t|,|，|\s{2,}')).map((e) => e.trim()).where((e) => e.isNotEmpty).toList();
    if (cells.isEmpty) cells = line.split(RegExp(r'\s+'));
    // 去掉纯数字序号列，选第一个像姓名的列（非 URL、长度 <= 24）。
    String? name;
    String id = '';
    for (final c in cells) {
      if (RegExp(r'^\d+$').hasMatch(c)) continue;
      if (c.startsWith('http')) continue;
      if (name == null && c.length <= 24) {
        name = c;
      } else if (RegExp(r'^[A-Za-z0-9_\-:]+$').hasMatch(c) && id.isEmpty) {
        id = c;
      }
    }
    name ??= cells.isNotEmpty ? cells.first : '';
    if (name.isEmpty) continue;
    final key = name;
    if (seen.add(key)) out.add(ParsedPerson(learnerId: id, name: name));
  }
  return out;
}

final _urlReg = RegExp(r'https?://[^\s,，\t]+');

/// 解析提交记录：每行一条；抽取姓名（第一个非 URL、非时间、非纯数字的短列）、URL 与时间。
List<ParsedSubmission> parseSubmissions(String raw) {
  final out = <ParsedSubmission>[];
  for (var line in raw.split(RegExp(r'[\r\n]+'))) {
    line = line.trim();
    if (line.isEmpty) continue;
    final urlMatch = _urlReg.firstMatch(line);
    final url = urlMatch?.group(0) ?? '';
    final cells = line
        .split(RegExp(r'\t|,|，|\s{2,}'))
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toList();
    String name = '';
    String at = '';
    for (final c in cells) {
      if (c.startsWith('http')) continue;
      if (RegExp(r'^\d+$').hasMatch(c)) continue;
      if (RegExp(r'\d{4}[-/]\d{1,2}[-/]\d{1,2}').hasMatch(c)) {
        at = c;
        continue;
      }
      if (name.isEmpty && c.length <= 24) name = c;
    }
    // 没有分列时，从整行去掉 URL 后取前段作为名字。
    if (name.isEmpty) {
      name = line.replaceAll(url, '').trim();
      final parts = name.split(RegExp(r'\s+'));
      name = parts.isNotEmpty ? parts.first : '';
    }
    if (name.isEmpty && url.isEmpty) continue;
    out.add(ParsedSubmission(name: name, url: url, submittedAt: at));
  }
  return out;
}
