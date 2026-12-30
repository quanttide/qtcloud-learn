// Studio 班级工作空间认证状态（平台管理员与班级管理员共用）。
//
// alpha.1 用可注入的内存 AuthStore：生产运行时由登录页写入 token；
// 测试可直接注入 token/成员而不走真实身份云。持久化（shared_preferences）
// 在需要「重启免登录」的下一迭代接入，避免本批引入平台插件与测试复杂度。

import 'package:flutter/foundation.dart';

class AuthStore extends ChangeNotifier {
  AuthStore({this.token, this.username});

  String? token;
  String? username;

  bool get isLoggedIn => token != null && token!.isNotEmpty;

  void setSession({required String token, String? username}) {
    this.token = token;
    this.username = username;
    notifyListeners();
  }

  void logout() {
    token = null;
    username = null;
    notifyListeners();
  }
}
