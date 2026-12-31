"""跨页面端到端验收（tests v0.2.0-beta.3）：一个班的一轮收作业，从平台管理员造班到学员回显。

只用一套真栈（本地 provider + 身份替身 + Lite 与会话级产物 + 无头 Chromium）：
平台管理员用 CLI 建班、建档、导入学籍并授予班级管理员；
学员在 Lite 登录提交本人作业；
班级管理员在 Studio 布置作业、看提交、补录离线提交、处理例外、把作品关联到作业；
学员回到 Lite 看到班级进度与本人记录；匿名访客只看到公开内容。
每一步都回读真实服务，页面与数据对不上就在这里失败。
"""

from __future__ import annotations

import time
from typing import Any

from flutter_ui import FlutterUi
from support import ADMIN, MONITOR, STUDENT, seed_class


def _new_page(browser_page: Any) -> Any:
    """开一个独立浏览器上下文（两个角色的 localStorage 互不干扰）。"""
    context = browser_page.context.browser.new_context(viewport={"width": 1280, "height": 900})
    return context.new_page()


def _login_lite(page: Any, base: str, username: str, password: str) -> None:
    page.goto(base + "/", wait_until="networkidle")
    page.get_by_role("heading", name="登录学习云").wait_for(timeout=15000)
    page.get_by_label("账号").fill(username)
    page.get_by_label("密码").fill(password)
    page.locator("form.loginForm button[type=submit]").click()
    page.get_by_role("heading", name="我的作业").wait_for(timeout=15000)


def test_full_class_round_from_cli_setup_to_student_readback(
    browser_page: Any, lite_site: str, studio_site: str, stack: Any
) -> None:
    # 1) 平台管理员经 CLI 造班、建档、导入学籍并授予班级管理员
    seed_class(stack)
    code, artifact, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-2", "--learner", "l-stu2",
        "--class", "accept-class", "--title", "作品乙", "--note", "乙的说明",
        "--state", "已完成", "--url", "https://example.com/art-2",
    )
    assert code == 0, out

    # 2) 班级管理员在 Studio 登录并布置作业
    admin_page = _new_page(browser_page)
    admin_ui = FlutterUi(admin_page, studio_site)
    admin_ui.open("/")
    admin_ui.type_into("用户名", "monitor")
    admin_ui.type_into("密码", "monitor-pass")
    admin_ui.tap("登录", exact=True)
    admin_ui.wait_text("班级工作空间")
    admin_ui.tap("作业")
    admin_ui.wait_text("作业核对")
    admin_ui.type_into("作业标题（如：第1周 · Issue）", "第一次作业")
    admin_ui.tap("布置")
    admin_ui.wait_text("第一次作业")

    status, assignments = stack.http("GET", "/classes/accept-class/assignments", MONITOR)
    assert status == 200, assignments
    asn = next(a["id"] for a in assignments if a["title"] == "第一次作业")

    # 3) 学员在 Lite 登录并提交本人作业
    student_page = _new_page(browser_page)
    _login_lite(student_page, lite_site, "student", "student-pass")
    card = student_page.locator('article[aria-label="第一次作业"]')
    card.wait_for(timeout=15000)
    assert card.locator(".state").inner_text() == "未提交"
    card.get_by_label("第一次作业 提交链接").fill("https://example.com/lite-work")
    card.get_by_label("第一次作业 备注").fill("Lite 本人提交")
    card.locator("button[type=submit]").click()
    card.locator(".state", has_text="已提交").wait_for(timeout=15000)

    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    assert [(r["learner_id"], r["source"], r["url"]) for r in rows] == [
        ("l-stu", "self", "https://example.com/lite-work")
    ]

    # 4) 班级管理员在 Studio 核对、补录离线提交、处理例外、把作品关联到作业
    admin_ui.tap("查看核对")
    admin_ui.wait_text("核对结果 · 第一次作业")
    admin_ui.wait_text("本人提交")
    admin_ui.wait_text("未交")

    admin_ui.tap("补录提交")
    admin_ui.wait_text("补录提交 · 第一次作业")
    admin_ui.tap("学员（来自本班学籍名单）")
    admin_ui.tap("学员乙")
    admin_ui.type_into("提交链接", "https://example.com/stu2")
    admin_ui.type_into("备注（选填，如：纸质作业已收）", "纸质作业已收")
    admin_ui.tap("补录")
    admin_ui.wait_text("管理员补录")
    admin_ui.wait_text("纸质作业已收")

    admin_ui.tap("处理")
    admin_ui.wait_text("处理例外 · 班级管理员")
    admin_ui.tap("处理结论")
    admin_ui.tap("豁免")
    admin_ui.type_into("处理备注（可选）", "已确认本学期不交")
    admin_ui.tap("保存处理")
    admin_ui.wait_text("已处理：豁免")

    admin_ui.tap("作品")
    admin_ui.wait_text("作业作品 · 第一次作业")
    admin_ui.tap("选择作品")
    admin_ui.tap("作品乙（l-stu2）")
    admin_ui.tap("关联到本作业")
    _wait_for(lambda: stack.http("GET", "/artifacts/art-2", ADMIN)[1].get("assignment_id") == asn, "作品未关联到作业")

    # 服务端事实：两条提交（来源分清）、例外已处理、作品已关联到作业
    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert sorted((r["learner_id"], r["source"]) for r in rows) == [("l-stu", "self"), ("l-stu2", "admin")]
    status, body = stack.http("GET", f"/assignments/{asn}/exceptions", MONITOR)
    handled = [e for e in body["exceptions"] if e.get("status") == "handled"]
    assert handled and handled[0]["learner_id"] == "l-mon" and handled[0]["resolution"] == "waived", body

    # 5) 学员回到 Lite：作业页看到班级进度，班级页看到本班作品，我的页看到本人记录
    student_page.reload(wait_until="networkidle")
    card = student_page.locator('article[aria-label="第一次作业"]')
    card.wait_for(timeout=15000)
    deadline = time.time() + 20
    while time.time() < deadline and "已交 2 / 名单 3" not in card.inner_text():
        time.sleep(0.3)
    progress_text = card.inner_text()
    assert "已交 2 / 名单 3" in progress_text, progress_text
    assert "学员甲" in progress_text and "学员乙" in progress_text, progress_text

    student_page.goto(lite_site + "/classes/accept-class/", wait_until="networkidle")
    student_page.get_by_role("heading", name="验收班").first.wait_for(timeout=15000)
    student_page.get_by_text("作品乙").first.wait_for(timeout=15000)
    body_text = student_page.inner_text("body")
    assert "本班学员（3）" in body_text
    assert "班级进度" in body_text

    student_page.goto(lite_site + "/me/", wait_until="networkidle")
    student_page.get_by_role("heading", name="本人提交记录（1）").wait_for(timeout=15000)
    me_text = student_page.inner_text("body")
    assert "https://example.com/lite-work" in me_text
    assert "本人所在班级：验收班" in me_text

    # 6) 匿名访客只看公开内容：公开作品清单里有已建档的作品，没有本班共享资源
    anon_page = _new_page(browser_page)
    anon_page.goto(lite_site + "/classes/", wait_until="networkidle")
    anon_page.get_by_role("heading", name="选择班级看作品").wait_for(timeout=15000)
    anon_text = anon_page.inner_text("body")
    assert "作品乙" in anon_text
    assert anon_page.get_by_role("heading", name="本班学员").count() == 0
    assert anon_page.get_by_role("heading", name="班级进度").count() == 0


def _wait_for(condition: Any, message: str, timeout: float = 20.0) -> None:
    deadline = time.time() + timeout
    while time.time() < deadline:
        if condition():
            return
        time.sleep(0.3)
    raise AssertionError(message)
