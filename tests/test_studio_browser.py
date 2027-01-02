"""Studio 管理链路的真浏览器验收（tests v0.2.0-beta.2）。

真栈（本地 provider + 身份替身）、按本地栈基址编译的 Studio 网页产物、无头 Chromium 真页面；
班级管理员与平台管理员的动作都在页面上点出来，再用真实服务回读核对；
建班、学习者建档、学籍导入、作品建档是平台管理员的低频事务，前置用 CLI 造（Studio 不提供这些页面）。
"""

from __future__ import annotations

from typing import Any
from urllib.parse import urlparse

from flutter_ui import FlutterUi
from support import ADMIN, MONITOR, STUDENT, STUDENT2, seed_class, submit_as_student


def _wait_artifact(stack: Any, artifact_id: str, ok: Any, timeout: float = 15.0) -> dict[str, Any]:
    """等真实服务里的作品落到期望状态（页面点击与后台写入之间隔着一跳网络）。"""
    import time

    deadline = time.time() + timeout
    last: dict[str, Any] = {}
    while time.time() < deadline:
        status, artifact = stack.http("GET", f"/artifacts/{artifact_id}", ADMIN)
        assert status == 200, artifact
        last = artifact
        if ok(artifact):
            return artifact
        time.sleep(0.25)
    raise AssertionError(f"作品 {artifact_id} 未落到期望状态：{last}")


def _studio(page: Any, site: str) -> FlutterUi:
    return FlutterUi(page, site)


def _login_studio(ui: FlutterUi, username: str, password: str) -> None:
    ui.open("/")
    ui.type_into("用户名", username)
    ui.type_into("密码", password)
    ui.tap("登录", exact=True)
    ui.wait_text("班级工作空间")


def test_studio_load_has_no_external_resource_domains(browser_page: Any, studio_site: str, stack: Any) -> None:
    """页面加载请求域名护栏：只允许本地栈/自家 API，出现外站域名即失败并列出清单。"""
    page = browser_page
    domains: set[str] = set()

    def on_request(request: Any) -> None:
        host = urlparse(request.url).hostname or ""
        if host:
            domains.add(host)

    page.on("request", on_request)
    ui = _studio(page, studio_site)
    ui.open("/")
    ui.wait_text("登录")

    allowed = {"127.0.0.1", "localhost", "::1"}
    for origin in (studio_site, stack.base, stack.auth_base):
        host = urlparse(origin).hostname
        if host:
            allowed.add(host)
    external = sorted(host for host in domains if host not in allowed)
    assert external == [], f"页面加载出现外站域名：{external}；全部请求域名：{sorted(domains)}"


def test_platform_admin_grants_and_revokes_in_settings(browser_page: Any, studio_site: str, stack: Any) -> None:
    """平台管理员在设置页的管理员授权区块授予与收回：页面留痕，真实服务同步，被收回者立刻没有权限。"""
    # 只建班与学籍，先不授予
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "accept-class", "--name", "验收班", "--status", "recruiting")
    assert code == 0, out
    for learner_id, user_id, name, username in [
        ("l-mon", "u-monitor", "班级管理员甲", "monitor"),
        ("l-stu", "u-student", "学员甲", "student"),
    ]:
        code, _, out = stack.cli(
            ADMIN, "--json", "learner", "create", "--id", learner_id, "--user-id", user_id, "--name", name
        )
        assert code == 0, out
        code, _, out = stack.cli(
            ADMIN, "--json", "enrollment", "import", "--class", "accept-class", "--learner", learner_id, "--username", username
        )
        assert code == 0, out

    page = browser_page
    ui = _studio(page, studio_site)
    _login_studio(ui, "admin", "admin-pass")

    ui.tap("设置")
    ui.wait_text("管理员授权")
    ui.wait_text("本班还没有班级管理员授权")

    ui.tap("授予")
    ui.wait_text("授予班级管理员")
    ui.tap("班级管理员甲")
    ui.tap("授予")
    ui.wait_text("有效　授予人：u-admin")

    # 服务端同步：被授予者读到被授权班级
    code, me, out = stack.cli(MONITOR, "--json", "admin", "me")
    assert code == 0, out
    assert [(g["class_id"], g["status"]) for g in me] == [("accept-class", "active")]

    # 收回：确认后页面留痕，服务端不再授权
    ui.tap("收回")
    ui.wait_text("收回班级管理员权限")
    ui.tap("收回")
    ui.wait_text("已收回　授予人：u-admin")
    ui.wait_text("收回人：u-admin")

    code, me, out = stack.cli(MONITOR, "--json", "admin", "me")
    assert code == 0, out
    assert me == [], me


def test_class_admin_sees_only_authorized_class_and_read_only_roster(
    browser_page: Any, studio_site: str, stack: Any
) -> None:
    """班级管理员只进被授权班、看不到设置里的管理员授权；学籍名单只读，没有增删入口。"""
    seed_class(stack)
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "other-class", "--name", "外班", "--status", "recruiting")
    assert code == 0, out

    page = browser_page
    ui = _studio(page, studio_site)
    _login_studio(ui, "monitor", "monitor-pass")

    ui.wait_text("验收班")
    assert "外班" not in ui.text(), "班级管理员不该看到没被授权的班"
    assert "管理员授权" not in ui.labels(), "班级管理员不该看到设置里的管理员授权"
    assert "设置" not in ui.labels(), "班级管理员不该看到设置页"

    ui.tap("学员")
    ui.wait_text("本班学籍")
    ui.wait_text("学员甲")
    ui.wait_text("学员乙")
    forbidden = [l for l in ui.labels() if any(w in l for w in ("添加学员", "新增学员", "导入学籍", "移除学员", "删除学籍"))]
    assert forbidden == [], f"学籍名单应为只读，却出现写入口：{forbidden}"


def test_class_admin_creates_assignment_reconciles_backfills_and_handles_exception(
    browser_page: Any, studio_site: str, stack: Any
) -> None:
    """班级管理员在作业页布置作业、看学员本人提交、补录离线提交、核对并处理例外；服务端逐项对上。"""
    seed_class(stack)
    asn = _create_assignment(ui=None, stack=stack, title="第一次作业")
    submit_as_student(stack, asn, token=STUDENT, url="https://example.com/stu")

    page = browser_page
    ui = _studio(page, studio_site)
    _login_studio(ui, "monitor", "monitor-pass")

    ui.tap("练习")
    ui.wait_text("练习")
    ui.wait_text("第一次作业")

    # 看核对：学员甲是本人提交，名单里另两位未交
    ui.tap("查看核对")
    ui.wait_text("核对结果 · 第一次作业")
    ui.wait_text("本人提交")
    assert "学员甲" in ui.text()
    ui.wait_text("未交")

    # 补录：从本班学籍名单选学员乙，填链接与备注
    ui.tap("补录提交")
    ui.wait_text("补录提交 · 第一次作业")
    ui.tap("学员（来自本班学籍名单）")
    ui.tap("学员乙")
    ui.type_into("提交链接", "https://example.com/stu2")
    ui.type_into("备注（选填，如：纸质作业已收）", "纸质作业已收")
    ui.tap("补录")
    ui.wait_text("管理员补录")
    ui.wait_text("纸质作业已收")

    # 服务端：两条提交，来源分清
    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    assert sorted((r["learner_id"], r["source"]) for r in rows) == [("l-stu", "self"), ("l-stu2", "admin")]

    # 例外处理：名单里的班级管理员甲未交 → 豁免并留备注
    ui.tap("处理")
    ui.wait_text("处理例外 · 班级管理员")
    ui.tap("处理结论")
    ui.tap("豁免")
    ui.type_into("处理备注（可选）", "已确认本学期不交")
    ui.tap("保存处理")
    ui.wait_text("已处理：豁免")
    ui.wait_text("已确认本学期不交")

    status, body = stack.http("GET", f"/assignments/{asn}/exceptions", MONITOR)
    assert status == 200, body
    handled = [e for e in body["exceptions"] if e.get("status") == "handled"]
    assert handled and handled[0]["learner_id"] == "l-mon" and handled[0]["resolution"] == "waived", body
    assert handled[0]["handled_by_name"] == "monitor", handled[0]


def test_class_admin_associates_and_detaches_artifact(
    browser_page: Any, studio_site: str, stack: Any
) -> None:
    """班级管理员在 Studio 把已建档的作品关联到作业，也能解除；服务端作品的作业字段随之变化。"""
    seed_class(stack)
    asn = _create_assignment(ui=None, stack=stack, title="第一次作业")
    code, _, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-2", "--learner", "l-stu2",
        "--class", "accept-class", "--title", "作品乙", "--note", "乙的说明",
        "--state", "已完成", "--url", "https://example.com/art-2",
    )
    assert code == 0, out

    page = browser_page
    ui = _studio(page, studio_site)
    _login_studio(ui, "monitor", "monitor-pass")
    ui.tap("练习")
    ui.wait_text("练习")

    ui.tap("作品")
    ui.wait_text("作业作品 · 第一次作业")
    ui.wait_text("本作业暂无作品")
    ui.tap("选择作品")
    ui.tap("作品乙（l-stu2）")
    ui.tap("关联到本作业")
    artifact = _wait_artifact(stack, "art-2", lambda a: a.get("assignment_id") == asn)
    ui.wait_text("解除")

    ui.tap("解除")
    ui.wait_text("本作业暂无作品")
    _wait_artifact(stack, "art-2", lambda a: a.get("assignment_id") in ("", None))


def test_mobile_viewport_assignment_flow(browser_page: Any, studio_site: str, stack: Any) -> None:
    """390×844 手机视口下，班级管理员能布置作业并看到核对结果。"""
    seed_class(stack)
    page = browser_page
    page.set_viewport_size({"width": 390, "height": 844})
    ui = _studio(page, studio_site)
    _login_studio(ui, "monitor", "monitor-pass")

    # 手机视口下页签收进抽屉，先从「打开导航」进去
    ui.tap("打开导航")
    ui.tap("练习")
    ui.wait_text("练习")
    ui.type_into("作业标题（如：第1周 · Issue）", "手机视口作业")
    ui.tap("布置")
    ui.wait_text("手机视口作业")
    ui.tap("查看核对")
    ui.wait_text("核对结果 · 手机视口作业")
    ui.wait_text("未交")


def _create_assignment(ui: Any, stack: Any, title: str) -> str:
    code, body, out = stack.cli(MONITOR, "--json", "assignment", "create", "--class", "accept-class", "--title", title)
    assert code == 0, out
    return body["id"]
