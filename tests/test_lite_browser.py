"""Lite 学员链路的真浏览器验收（tests v0.2.0-beta.1）。

真栈（本地 provider + 身份替身）、真 Lite 产物（按本地栈基址编译）、无头 Chromium 真页面；
断言只认页面上看得见的业务事实与真实 provider 的回读，不注入 token、不绕过登录。
"""

from __future__ import annotations

from typing import Any

from support import ADMIN, MONITOR, STUDENT, create_assignment, seed_class, submit_as_student


def _login(page: Any, base: str, username: str, password: str) -> None:
    """走真登录表单：打开作业入口，填账号密码换 token。"""
    page.goto(base + "/", wait_until="networkidle")
    page.get_by_role("heading", name="登录学习云").wait_for(timeout=15000)
    page.get_by_label("账号").fill(username)
    page.get_by_label("密码").fill(password)
    page.locator("form.loginForm button[type=submit]").click()
    page.get_by_role("heading", name="我的作业").wait_for(timeout=15000)


def test_student_logs_in_and_submits_assignment(browser_page: Any, lite_site: str, stack: Any) -> None:
    """学员从作业入口登录、看到未提交、填入提交链接提交，页面与真实服务都认这次提交。"""
    seed_class(stack)
    asn = create_assignment(stack, title="第一次作业")
    page = browser_page

    _login(page, lite_site, "student", "student-pass")

    card = page.locator('article[aria-label="第一次作业"]')
    card.wait_for(timeout=15000)
    assert card.locator(".state").inner_text() == "未提交"
    assert "班级进度：已交 0 / 名单 3" in card.inner_text()

    card.get_by_label("第一次作业 提交链接").fill("https://example.com/lite-work")
    card.get_by_label("第一次作业 备注").fill("Lite 内提交")
    card.locator("button[type=submit]").click()

    card.locator(".state", has_text="已提交").wait_for(timeout=15000)
    text = card.inner_text()
    assert "最近一次提交：https://example.com/lite-work" in text
    assert "备注：Lite 内提交" in text
    assert "班级进度：已交 1 / 名单 3" in text
    assert "已交学员：学员甲" in text

    # 页面说已交，服务端也必须真有一条来源为学员本人的提交
    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    assert [(r["learner_id"], r["source"], r["url"]) for r in rows] == [
        ("l-stu", "self", "https://example.com/lite-work")
    ]


def test_student_sees_class_shared_resources_and_progress(browser_page: Any, lite_site: str, stack: Any) -> None:
    """学员在班级页看到本班学员、班级进度与同学作品；同一份事实在「我的」里只有本人记录。"""
    seed_class(stack)
    asn = create_assignment(stack, title="第一次作业")
    code, _, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-1", "--learner", "l-stu2",
        "--class", "accept-class", "--title", "同学作品乙", "--note", "乙的说明",
        "--state", "已完成", "--url", "https://example.com/art-1",
    )
    assert code == 0, out
    submit_as_student(stack, asn, token=STUDENT, url="https://example.com/mine")

    page = browser_page
    _login(page, lite_site, "student", "student-pass")

    page.locator('nav[aria-label="主导航"]').get_by_role("link", name="班级", exact=True).click()
    page.get_by_role("heading", name="选择班级看作品").wait_for(timeout=15000)
    page.locator(".classCard", has_text="验收班").click()

    page.get_by_role("heading", name="本班学员（3）").wait_for(timeout=15000)
    body = page.inner_text("body")
    assert "班级进度" in body
    assert "第一次作业 · 已交 1 / 名单 3 · 已交学员：学员甲" in body
    assert "本班作品（1）" in body
    assert "同学作品乙" in body
    # 同学作品带说明，但页面不出现提交链接、来源等内部字段
    assert "乙的说明" in body
    assert "source" not in body and "l-stu2" not in body

    # 我的：本人提交记录只有自己的那条
    page.goto(lite_site + "/me/", wait_until="networkidle")
    page.get_by_role("heading", name="本人提交记录（1）").wait_for(timeout=15000)
    me = page.inner_text("body")
    assert "第一次作业 · https://example.com/mine" in me
    assert "本人所在班级：验收班" in me
    assert "我的作品（0）" in me


def test_anonymous_sees_only_public_content(browser_page: Any, lite_site: str, stack: Any) -> None:
    """匿名访客只读公开班级与公开作品：作业入口要登录，班级页不出现本班共享资源。"""
    seed_class(stack)
    asn = create_assignment(stack, title="第一次作业")
    code, _, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-1", "--learner", "l-stu",
        "--class", "accept-class", "--title", "公开作品甲", "--note", "作品说明",
        "--state", "已完成", "--url", "https://example.com/art-1",
    )
    assert code == 0, out
    submit_as_student(stack, asn, token=STUDENT, url="https://example.com/mine")

    page = browser_page
    page.goto(lite_site + "/", wait_until="networkidle")
    page.get_by_role("heading", name="登录学习云").wait_for(timeout=15000)
    assert "未登录时只能浏览公开的班级与作品。" in page.inner_text("body")

    page.goto(lite_site + "/classes/", wait_until="networkidle")
    page.get_by_role("heading", name="选择班级看作品").wait_for(timeout=15000)
    body = page.inner_text("body")
    assert "验收班" in body
    assert "公开作品清单（共 1 件）" in body
    assert "公开作品甲" in body
    assert page.get_by_role("heading", name="本班学员").count() == 0
    assert page.get_by_role("heading", name="班级进度").count() == 0

    page.goto(lite_site + "/classes/accept-class/", wait_until="networkidle")
    page.get_by_role("heading", name="验收班").wait_for(timeout=15000)
    page.get_by_text("公开作品甲").first.wait_for(timeout=15000)
    assert page.get_by_role("heading", name="本班学员").count() == 0
    assert page.get_by_role("heading", name="班级进度").count() == 0


def test_account_without_enrollment_sees_no_assignments(browser_page: Any, lite_site: str, stack: Any) -> None:
    """有账号没有本班学籍：作业入口不给填报，提示联系班级管理员。"""
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "accept-class", "--name", "验收班", "--status", "recruiting")
    assert code == 0, out
    code, _, out = stack.cli(ADMIN, "--json", "learner", "create", "--id", "l-mon", "--user-id", "u-monitor", "--name", "班级管理员")
    assert code == 0, out
    code, _, out = stack.cli(ADMIN, "--json", "enrollment", "import", "--class", "accept-class", "--learner", "l-mon", "--username", "monitor")
    assert code == 0, out
    code, _, out = stack.cli(ADMIN, "--json", "admin", "grant", "--class", "accept-class", "--learner", "l-mon")
    assert code == 0, out
    create_assignment(stack, title="第一次作业")

    page = browser_page
    _login(page, lite_site, "student", "student-pass")
    page.get_by_text("当前账号还没有本班学籍").wait_for(timeout=15000)
    body = page.inner_text("body")
    assert "联系班级管理员" in body
    assert "第一次作业" not in body, "没有学籍的账号不该看到本班作业"


def test_mobile_viewport_submit_flow(browser_page: Any, lite_site: str, stack: Any) -> None:
    """390×844 手机视口复跑登录与提交：底部三 Tab 可见，提交后页面与真实服务一致。"""
    seed_class(stack)
    asn = create_assignment(stack, title="第一次作业")
    page = browser_page
    page.set_viewport_size({"width": 390, "height": 844})

    _login(page, lite_site, "student", "student-pass")
    nav = page.locator('nav[aria-label="主导航"]')
    nav.wait_for(timeout=15000)
    assert nav.locator(".navItem").all_inner_texts() == ["👥\n班级", "📝\n作业", "👤\n我的"]

    card = page.locator('article[aria-label="第一次作业"]')
    card.wait_for(timeout=15000)
    card.get_by_label("第一次作业 提交链接").fill("https://example.com/mobile-work")
    card.locator("button[type=submit]").click()
    card.locator(".state", has_text="已提交").wait_for(timeout=15000)
    assert "班级进度：已交 1 / 名单 3" in card.inner_text()

    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    assert [(r["learner_id"], r["url"]) for r in rows] == [("l-stu", "https://example.com/mobile-work")]


def test_old_links_retired_and_deep_links_survive_refresh(
    browser_page: Any, lite_site: str, stack: Any
) -> None:
    """旧链接按新契约收口：/works 改写到班级页，?learner= 旧档案入口退役；现行深链直接刷新可用。"""
    seed_class(stack)
    create_assignment(stack, title="第一次作业")
    stack.http("PATCH", "/learners/l-stu", ADMIN, {"slug": "stu-jia"})
    code, _, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-1", "--learner", "l-stu",
        "--class", "accept-class", "--title", "作品甲", "--note", "作品说明",
        "--state", "已完成", "--url", "https://example.com/art-1",
    )
    assert code == 0, out
    status, body = stack.http("PATCH", "/artifacts/art-1", ADMIN, {"slug": "work-1"})
    assert status == 200, body

    page = browser_page

    # 旧 /works 链接：地址改写到班级页，作品清单在班级页里
    page.goto(lite_site + "/works/", wait_until="networkidle")
    page.get_by_role("heading", name="选择班级看作品").wait_for(timeout=15000)
    assert page.url.endswith("/classes/"), page.url

    # 旧 ?learner= 档案入口退役：按现行路由落作业入口，不再出现旧档案页
    page.goto(lite_site + "/?learner=l-stu", wait_until="networkidle")
    page.get_by_role("heading", name="登录学习云").wait_for(timeout=15000)
    assert "学习者公开档案" not in page.inner_text("body")

    # 现行深链直接打开（不经站内跳转）也能渲染
    page.goto(lite_site + "/classes/accept-class/", wait_until="networkidle")
    page.get_by_role("heading", name="验收班").first.wait_for(timeout=15000)
    page.goto(lite_site + "/learners/stu-jia/", wait_until="networkidle")
    page.get_by_role("heading", name="学员甲").wait_for(timeout=15000)
    page.goto(lite_site + "/learners/stu-jia/portfolios/work-1/", wait_until="networkidle")
    page.get_by_role("heading", name="作品甲").wait_for(timeout=15000)
