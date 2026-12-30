"""本班共享资源与本人访问（tests v0.2.0-alpha.3）。

口径：学籍同时是名单与班级成员身份；本班成员可读本班共享资源（同学作品、学员公开档案、
班级进度）与本人记录；本人提交是主路径、管理员补录是例外通道，两者都算已交但来源分得清；
提交记录与内部字段不因同班关系开放；匿名只读公开投影。
"""

from __future__ import annotations

from typing import Any

from support import ADMIN, MONITOR, STUDENT, STUDENT2, create_assignment, seed_class, submit_as_student


def _make_artifact(stack: Any, artifact_id: str = "art-1", learner_id: str = "l-stu") -> dict[str, Any]:
    code, body, out = stack.cli(
        ADMIN, "--json", "artifact", "create", "--id", artifact_id, "--learner", learner_id,
        "--class", "accept-class", "--title", "作品甲", "--note", "作品说明",
        "--state", "已完成", "--url", f"https://example.com/{artifact_id}",
    )
    assert code == 0, out
    return body


def test_member_reads_class_shared_resources(stack: Any) -> None:
    """本班学员能读本班共享资源：同学作品、学员公开档案与班级进度。"""
    seed_class(stack)
    asn = create_assignment(stack)
    _make_artifact(stack)
    submit_as_student(stack, asn, url="https://example.com/stu")

    status, shared = stack.http("GET", "/classes/accept-class/shared", STUDENT)
    assert status == 200, shared
    assert shared["class_id"] == "accept-class"
    assert [a["id"] for a in shared["artifacts"]] == ["art-1"]
    assert {learner["id"] for learner in shared["learners"]} == {"l-mon", "l-stu", "l-stu2"}

    progress = {item["assignment_id"]: item for item in shared["progress"]}
    assert set(progress) == {asn}
    item = progress[asn]
    assert (item["title"], item["submitted_count"], item["roster_count"]) == ("第一次作业", 1, 3)
    assert [s["name"] for s in item["submitted"]] == ["学员甲"]

    # 共享资源里看不到提交链接、备注与来源，也看不到提交记录本身
    for entry in shared["progress"]:
        assert "https://example.com" not in str(entry), entry
        assert "source" not in str(entry), entry
    status, _ = stack.http("GET", f"/assignments/{asn}/submissions", STUDENT)
    assert status == 403, "同学之间不能读彼此的提交记录"


def test_anonymous_sees_only_public_projection(stack: Any) -> None:
    """匿名只读公开投影：共享资源 401，公开作品集不含内部备注与内部引用字段。"""
    seed_class(stack)
    _make_artifact(stack)

    status, _ = stack.http("GET", "/classes/accept-class/shared")
    assert status == 401

    status, works = stack.http("GET", "/portfolios")
    assert status == 200, works
    assert works, "公开作品集应列出已完成的作品"
    for work in works:
        assert "note" not in work, f"公开作品集不应含内部备注：{work}"
        for internal in ("artifact_refs", "proposal_ref", "source_url", "publish_ref", "check_detail"):
            assert internal not in work, work

    # 匿名能读公开班级与学员档案，但看不到账号标识与内部备注
    status, class_body = stack.http("GET", "/classes/accept-class")
    assert status == 200, class_body
    assert "id" in class_body and "name" in class_body

    status, learners = stack.http("GET", "/learners")
    assert status == 200, learners
    for learner in learners:
        assert "user_id" not in learner
        assert "note" not in learner


def test_cross_class_access_is_rejected(stack: Any) -> None:
    """跨班拒绝：不是本班成员读不到本班共享资源、作业与名单；学籍外不能补录。"""
    seed_class(stack)
    asn = create_assignment(stack)
    code, _, out = stack.cli(ADMIN, "--json", "class", "create", "--id", "other-class", "--name", "外班", "--status", "recruiting")
    assert code == 0, out

    for path in (
        "/classes/other-class/shared",
        "/classes/other-class/assignments",
        "/classes/other-class/enrollments",
    ):
        status, body = stack.http("GET", path, STUDENT)
        assert status == 403, f"{path} 期望 403，实际 {status}：{body}"

    # 读不存在的班是 404，不是 403
    status, _ = stack.http("GET", "/classes/no-such-class/shared", STUDENT)
    assert status == 404

    # 补录只能落在本班学籍之内
    code, _, out = stack.cli(ADMIN, "--json", "learner", "create", "--id", "l-out", "--name", "班外学员")
    assert code == 0, out
    status, body = stack.http(
        "POST", f"/admin/assignments/{asn}/submissions", MONITOR, {"learner_id": "l-out", "url": "https://example.com/out"}
    )
    assert status == 403, body


def test_self_and_admin_sources_are_distinguished(stack: Any) -> None:
    """本人提交与管理员补录都算已交，但来源与操作人分得清，且只对管理员可见。"""
    seed_class(stack)
    asn = create_assignment(stack)

    mine = submit_as_student(stack, asn, url="https://example.com/stu", note="第一版")
    assert (mine["source"], mine["learner_id"]) == ("self", "l-stu")

    status, backfilled = stack.http(
        "POST", f"/admin/assignments/{asn}/submissions", MONITOR, {"learner_id": "l-stu2", "url": "https://example.com/stu2", "note": "纸质作业"}
    )
    assert status == 201, backfilled
    assert backfilled["source"] == "admin"
    assert backfilled["recorded_by_name"] == "monitor"

    status, rows = stack.http("GET", f"/assignments/{asn}/submissions", MONITOR)
    assert status == 200, rows
    by_learner = {row["learner_id"]: row for row in rows}
    assert by_learner["l-stu"]["source"] == "self"
    assert by_learner["l-stu2"]["source"] == "admin"

    # 两类来源都进入核对
    code, summary, out = stack.cli(MONITOR, "--json", "reconcile", "show", "--assignment", asn)
    assert code == 0, out
    assert (summary["submitted"], summary["missing"]) == (2, 1)

    # 班级进度把两类来源都算已交，但不区分来源、不带链接与备注
    progress = next(
        item for item in stack.http("GET", "/classes/accept-class/shared", STUDENT)[1]["progress"] if item["assignment_id"] == asn
    )
    assert (progress["submitted_count"], progress["roster_count"]) == (2, 3)
    assert {s["learner_id"] for s in progress["submitted"]} == {"l-stu", "l-stu2"}
    for person in progress["submitted"]:
        assert set(person) == {"learner_id", "name"}


def test_repeat_submissions_count_once_in_progress(stack: Any) -> None:
    """同一学员多次提交：核对按最新一次计、进度只算一人；名单外提交不计入已交。"""
    seed_class(stack)
    asn = create_assignment(stack)
    submit_as_student(stack, asn, url="https://example.com/first")
    latest = submit_as_student(stack, asn, url="https://example.com/second")

    code, summary, out = stack.cli(MONITOR, "--json", "reconcile", "show", "--assignment", asn)
    assert code == 0, out
    assert (summary["submitted"], summary["duplicate_names"]) == (1, 1)
    row = next(r for r in summary["rows"] if r["learner_id"] == "l-stu")
    assert row["count"] == 2
    assert row["latest_url"] == latest["url"]

    progress = next(
        item for item in stack.http("GET", "/classes/accept-class/shared", STUDENT)[1]["progress"] if item["assignment_id"] == asn
    )
    assert progress["submitted_count"] == 1

    # 班外学员补录被拒，因此核对里既不算已交也不出现「名单外」
    code, _, out = stack.cli(ADMIN, "--json", "learner", "create", "--id", "l-out", "--name", "班外学员")
    assert code == 0, out
    status, body = stack.http("POST", f"/admin/assignments/{asn}/submissions", MONITOR, {"learner_id": "l-out", "url": "https://example.com/out"})
    assert status == 403, body
    code, summary, out = stack.cli(MONITOR, "--json", "reconcile", "show", "--assignment", asn)
    assert code == 0, out
    assert (summary["submitted"], summary["outside_roster"]) == (1, 0)


def test_mine_only_and_no_write_to_classmates_content(stack: Any) -> None:
    """我的记录只含本人；同班内容可见不可互改。"""
    seed_class(stack)
    asn = create_assignment(stack)
    submit_as_student(stack, asn, url="https://example.com/stu")
    stack.http("POST", f"/admin/assignments/{asn}/submissions", MONITOR, {"learner_id": "l-stu2", "url": "https://example.com/stu2"})
    _make_artifact(stack)

    # 本人提交只看到自己的那一条
    status, mine = stack.http("GET", "/me/submissions", STUDENT)
    assert status == 200, mine
    assert [row["learner_id"] for row in mine] == ["l-stu"]
    status, other_mine = stack.http("GET", "/me/submissions", STUDENT2)
    assert status == 200, other_mine
    assert all(row["learner_id"] == "l-stu2" for row in other_mine)

    # 学籍只列本人所在班
    status, enrollments = stack.http("GET", "/enrollments", STUDENT)
    assert status == 200, enrollments
    rows = enrollments.get("enrollments", enrollments) if isinstance(enrollments, dict) else enrollments
    assert [row["class_id"] for row in rows] == ["accept-class"]

    # 学员不能新建、修改或删除同学作品
    status, _ = stack.http("POST", "/artifacts", STUDENT, {
        "id": "art-x", "learner_id": "l-stu", "class_id": "accept-class",
        "title": "越权作品", "note": "越权", "state": "已完成", "url": "https://example.com/x",
    })
    assert status == 403
    status, _ = stack.http("PATCH", "/artifacts/art-1", STUDENT, {"title": "改别人的作品"})
    assert status == 403
    status, _ = stack.http("DELETE", "/artifacts/art-1", STUDENT)
    assert status == 403

    # 学员不能为别人提交：请求体里的 learner_id 被忽略，落库仍是本人
    body = submit_as_student(stack, asn, token=STUDENT2, learner_id="l-stu", url="https://example.com/spoof")
    assert body["learner_id"] == "l-stu2"
    assert body["source"] == "self"
