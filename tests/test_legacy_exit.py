"""上一代契约退出（tests v0.2.0-alpha.2）：旧路径明确失败、旧字段不返回、无双读。

覆盖四项遗留契约退出：提交评审、课时完成度、`Class.course` 与班级展示投影、自助登记学籍；
外加上一代权限接口（`/memberships`、`/me/memberships`）与旧粘贴核对端点。
断言只认 v0.2.0 现行契约，任何一项回潮都会在这里失败。
"""

from __future__ import annotations

from typing import Any

from support import (
    ADMIN,
    LEGACY_CLASS_FIELDS,
    LEGACY_ENDPOINTS,
    MONITOR,
    STUDENT,
    create_assignment,
    seed_class,
    submit_as_student,
)


def test_legacy_endpoints_are_gone(stack: Any) -> None:
    """上一代端点一律 NotFound 或方法不允许，绝不落入现行处理器。"""
    seed_class(stack)
    asn = create_assignment(stack)
    submit_as_student(stack, asn, url="https://example.com/stu")
    for method, path in LEGACY_ENDPOINTS:
        status, body = stack.http(method, path, ADMIN, {})
        assert status in (404, 405), f"{method} {path} 期望明确失败，实际 {status}：{body}"


def test_submissions_carry_no_review_fields(stack: Any) -> None:
    """提交评审退出：提交记录不含 review_state / review_note，评审状态不再是提交的一部分。"""
    seed_class(stack)
    asn = create_assignment(stack)

    mine = submit_as_student(stack, asn, url="https://example.com/stu")
    assert "review_state" not in mine, mine
    assert "review_note" not in mine, mine

    status, backfilled = stack.http(
        "POST",
        f"/admin/assignments/{asn}/submissions",
        MONITOR,
        {"learner_id": "l-stu2", "url": "https://example.com/stu2"},
    )
    assert status == 201, backfilled
    assert "review_state" not in backfilled, backfilled
    assert "review_note" not in backfilled, backfilled

    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    assert rows, "本作业应有两条提交记录"
    for row in rows:
        assert "review_state" not in row, row
        assert "review_note" not in row, row

    # 我的提交同样不带评审字段
    status, mine_rows = stack.http("GET", "/me/submissions", STUDENT)
    assert status == 200, mine_rows
    assert mine_rows
    for row in mine_rows:
        assert "review_state" not in row, row
        assert "review_note" not in row, row


def test_class_has_no_course_or_presentation_fields(stack: Any) -> None:
    """Class.course 与展示投影退出：班级只有 id/name/status/start/quota/window/apply 与时间戳。"""
    seed_class(stack)
    for path in ("/classes", "/classes/accept-class"):
        status, body = stack.http("GET", path, ADMIN)
        assert status == 200, body
        rows = body if isinstance(body, list) else [body]
        assert rows
        for row in rows:
            for field in LEGACY_CLASS_FIELDS:
                assert field not in row, f"{path} 仍返回上一代字段 {field}：{row}"

    # 建班时塞上一代字段不会被静默接受：DisallowUnknownFields 直接 400
    status, body = stack.http(
        "POST",
        "/classes",
        ADMIN,
        {"id": "legacy-class", "name": "旧字段班", "status": "recruiting", "course": "vibe-coding"},
    )
    assert status == 400, f"建班带 course 应被拒，实际 {status}：{body}"

    # 局部更新同样不接受上一代字段
    status, body = stack.http(
        "PATCH",
        "/classes/accept-class",
        ADMIN,
        {"course": "vibe-coding"},
    )
    assert status == 400, f"更新带 course 应被拒，实际 {status}：{body}"


def test_self_enrollment_needs_login_and_empty_body(stack: Any) -> None:
    """本人报名入班（登录即报名）：必须登录、请求体只收空 JSON；入班才可读本班作业。"""
    seed_class(stack)
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "other-class", "--name", "外班", "--status", "recruiting")
    assert code == 0, out
    # 匿名报名 401；带未定义字段回 400 invalid_body
    status, _ = stack.http("POST", "/classes/other-class/enrollments", None, {})
    assert status == 401
    status, body = stack.http("POST", "/classes/other-class/enrollments", STUDENT, {"learner_id": "l-stu"})
    assert status == 400 and body["error"]["code"] == "invalid_body", body

    # 未入班的学员读不到别班作业；已入班的学员可读本班作业
    status, _ = stack.http("GET", "/classes/other-class/assignments", STUDENT)
    assert status == 403, "未入班的学员不能读别班作业"
    status, _ = stack.http("GET", "/classes/accept-class/assignments", STUDENT)
    assert status == 200, "已入班的学员可读本班作业"


def test_single_authority_for_class_admin(stack: Any) -> None:
    """无双读：班级管理权限只认班级管理员授权，上一代成员角色路径不再返回任何内容。"""
    seed_class(stack)
    # 现行授权：我的被授权班级只列有效授权
    code, me, out = stack.cli(MONITOR, "--json", "admin", "me")
    assert code == 0, out
    assert [(g["class_id"], g["status"]) for g in me] == [("accept-class", "active")]

    # 授权记录只由管理员读，学员读不到
    status, _ = stack.http("GET", "/classes/accept-class/admins", STUDENT)
    assert status == 403

    # 上一代权限接口已不存在，无双读
    for path in ("/memberships", "/me/memberships"):
        status, body = stack.http("GET", path, MONITOR)
        assert status == 404, f"{path} 应 404，实际 {status}：{body}"
