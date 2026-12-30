"""跨端闭环验收：CLI 驱动真实 provider，学员本人提交走 HTTP（CLI 不代持学员身份）。

每个用例拿到一套全新的栈（见 conftest.stack），前置自己建；断言来自真实返回值与 CLI 退出码。
"""

from __future__ import annotations

from typing import Any

ADMIN = "admin-token"
MONITOR = "monitor-token"
STUDENT = "student-token"
STUDENT2 = "student2-token"


def seed_class(stack: Any, class_id: str = "accept-class") -> None:
    """前置：平台管理员建班、建学习者、导入学籍、授予班级管理员。"""
    code, bodies, out = stack.cli(ADMIN, "--json", "class", "create", "--id", class_id, "--name", "验收班", "--status", "recruiting")
    assert code == 0, out
    for learner_id, user_id, name in [
        ("l-mon", "u-monitor", "班级管理员"),
        ("l-stu", "u-student", "学员甲"),
        ("l-stu2", "u-student2", "学员乙"),
    ]:
        code, _, out = stack.cli(ADMIN, "--json", "learner", "create", "--id", learner_id, "--user-id", user_id, "--name", name)
        assert code == 0, out
    for learner_id, username in [("l-mon", "monitor"), ("l-stu", "student"), ("l-stu2", "student2")]:
        code, _, out = stack.cli(
            ADMIN, "--json", "enrollment", "import", "--class", class_id, "--learner", learner_id, "--username", username
        )
        assert code == 0, out
    code, grant, out = stack.cli(ADMIN, "--json", "admin", "grant", "--class", class_id, "--learner", "l-mon")
    assert code == 0, out
    assert grant["status"] == "active"


def create_assignment(stack: Any, class_id: str = "accept-class", title: str = "第一次作业") -> str:
    code, body, out = stack.cli(MONITOR, "--json", "assignment", "create", "--class", class_id, "--title", title)
    assert code == 0, out
    return body["id"]


def test_closed_loop_grant_assign_submit_backfill_reconcile_shared_revoke(stack: Any) -> None:
    seed_class(stack)

    # 班级管理员只能看到被授权的班
    code, me, out = stack.cli(MONITOR, "--json", "admin", "me")
    assert code == 0, out
    assert [g["class_id"] for g in me] == ["accept-class"]

    asn = create_assignment(stack)

    # 学员本人提交：学员 token 直接调 provider（CLI 不代持学员身份）
    status, self_sub = stack.http("POST", f"/assignments/{asn}/submissions", STUDENT, {"url": "https://example.com/stu", "note": "我的说明"})
    assert status == 201, self_sub
    assert self_sub["source"] == "self"
    assert self_sub["learner_id"] == "l-stu"

    # 管理员补录
    code, admin_sub, out = stack.cli(
        MONITOR, "--json", "submission", "backfill", "--assignment", asn, "--learner", "l-stu2", "--url", "https://example.com/stu2"
    )
    assert code == 0, out
    assert admin_sub["source"] == "admin"
    assert admin_sub["recorded_by_name"] == "monitor"

    # 名单与核对：已交 2 / 未交 1
    code, roster, out = stack.cli(MONITOR, "--json", "enrollment", "roster", "--class", "accept-class")
    assert code == 0, out
    assert len(roster["enrollments"]) == 3

    code, summary, out = stack.cli(MONITOR, "--json", "reconcile", "show", "--assignment", asn)
    assert code == 0, out
    assert (summary["submitted"], summary["missing"], summary["outside_roster"]) == (2, 1, 0)

    # 例外列表与处理留痕
    code, exceptions, out = stack.cli(MONITOR, "--json", "exception", "list", "--assignment", asn)
    assert code == 0, out
    missing_ids = [e["learner_id"] for e in exceptions["exceptions"]]
    assert missing_ids == ["l-mon"]
    code, handled, out = stack.cli(
        MONITOR, "--json", "exception", "handle", "--assignment", asn, "--learner", "l-mon", "--resolution", "waived", "--note", "已在群里确认"
    )
    assert code == 0, out
    assert handled["status"] == "handled"

    # 作品与关联
    code, artifact, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", "art-1", "--learner", "l-stu", "--class", "accept-class",
        "--title", "作品甲", "--note", "说明", "--state", "已完成", "--url", "https://example.com/art", "--assignment", asn,
    )
    assert code == 0, out
    assert artifact["assignment_id"] == asn

    # 本班共享资源与班级进度
    code, shared, out = stack.cli(MONITOR, "--json", "shared", "get", "--class", "accept-class")
    assert code == 0, out
    assert [a["id"] for a in shared["artifacts"]] == ["art-1"]
    progress = {p["assignment_id"]: p for p in shared["progress"]}
    assert progress[asn]["submitted_count"] == 2
    assert progress[asn]["roster_count"] == 3

    # 收回授权后再操作被拒（403 → 退出码 4）
    code, grants, out = stack.cli(ADMIN, "--json", "admin", "list", "--class", "accept-class")
    assert code == 0, out
    grant_id = next(g["id"] for g in grants if g["status"] == "active")
    code, revoked, out = stack.cli(ADMIN, "--json", "admin", "revoke", grant_id, "--confirm")
    assert code == 0, out
    assert revoked["status"] == "revoked"
    code, _, out = stack.cli(MONITOR, "--json", "assignment", "create", "--class", "accept-class", "--title", "收回后越权")
    assert code == 4, out

    # 匿名读共享资源 401（退出码 3）；跨班 403（退出码 4）；读不存在的班 404（退出码 5）
    code, _, out = stack.cli(None, "--json", "shared", "get", "--class", "accept-class")
    assert code == 3, out
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "other-class", "--name", "外班", "--status", "recruiting")
    assert code == 0, out
    code, _, out = stack.cli(STUDENT, "--json", "shared", "get", "--class", "other-class")
    assert code == 4, out
    code, _, out = stack.cli(STUDENT, "--json", "shared", "get", "--class", "nope")
    assert code == 5, out

    # 上一代契约路径全部 404
    for path in ["/memberships", "/me/memberships"]:
        status, _ = stack.http("GET", path, ADMIN)
        assert status == 404, path
    # 已被移除的写端点：路由不存在时 Go 会按方法拒绝（405），同样是明确拒绝
    status, _ = stack.http("POST", "/classes/accept-class/enrollments", ADMIN, {"learner_id": "l-stu"})
    assert status in (404, 405)
    status, _ = stack.http("POST", "/submissions/sub-1/review", MONITOR, {"review_state": "passed"})
    assert status in (404, 405)


def test_backfill_rejects_learner_outside_roster(stack: Any) -> None:
    seed_class(stack)
    asn = create_assignment(stack)
    code, _, out = stack.cli(ADMIN, "--json", "learner", "create", "--id", "l-out", "--name", "班外学员")
    assert code == 0, out
    code, _, out = stack.cli(
        MONITOR, "--json", "submission", "backfill", "--assignment", asn, "--learner", "l-out", "--url", "https://example.com/out"
    )
    assert code == 4, out


def test_student_cannot_submit_for_someone_else(stack: Any) -> None:
    seed_class(stack)
    asn = create_assignment(stack)
    # 请求体里塞别人的 learner_id 也无效：服务端按登录身份记为本人
    status, body = stack.http(
        "POST", f"/assignments/{asn}/submissions", STUDENT, {"learner_id": "l-stu2", "learner_name": "学员乙", "url": "https://example.com/x"}
    )
    assert status == 201, body
    assert body["learner_id"] == "l-stu"
    assert body["source"] == "self"


def test_shared_resources_do_not_expose_internal_fields(stack: Any) -> None:
    seed_class(stack)
    asn = create_assignment(stack)
    stack.http("POST", f"/assignments/{asn}/submissions", STUDENT, {"url": "https://example.com/stu", "note": "内部说明"})
    status, shared = stack.http("GET", "/classes/accept-class/shared", STUDENT)
    assert status == 200, shared
    for artifact in shared["artifacts"]:
        assert "note" not in artifact
        assert "artifact_ids" not in artifact
    for learner in shared["learners"]:
        assert "user_id" not in learner
        assert "note" not in learner
    for item in shared["progress"]:
        assert set(item).issuperset({"assignment_id", "title", "submitted_count", "roster_count"})
        serialized = str(item)
        assert "https://example.com" not in serialized
        for person in item.get("submitted", []):
            assert set(person) == {"learner_id", "name"}


def test_permission_matrix_anonymous_and_non_member(stack: Any) -> None:
    seed_class(stack)
    # 匿名读名单 / 建作业 / 读共享资源一律 401
    for method, path in [
        ("GET", "/classes/accept-class/enrollments"),
        ("GET", "/classes/accept-class/assignments"),
        ("GET", "/classes/accept-class/shared"),
    ]:
        status, _ = stack.http(method, path)
        assert status == 401, path
    # 普通学员（本班成员）不能布置作业，也不能补录
    status, _ = stack.http("POST", "/classes/accept-class/assignments", STUDENT, {"class_id": "accept-class", "title": "越权作业"})
    assert status == 403
    # 学员能读本班作业，但读不到别班
    code, other, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "other-class", "--name", "外班", "--status", "recruiting")
    assert code == 0, out
    status, _ = stack.http("GET", "/classes/other-class/assignments", STUDENT)
    assert status == 403
