"""考试链路端到端验收（契约级）：考试对象、四步提交、逐条判定与资格。

真实 provider + 假身份云 + 课程云替身（tests/course_catalog.py），不碰界面；断言只写真实返回值。
"""

from __future__ import annotations

import threading
import time
from datetime import datetime, timedelta, timezone
from typing import Any

from course_catalog import get_course_catalog
from support import ADMIN, MONITOR, STUDENT, seed_class

CATALOG = get_course_catalog()
COURSE_ID = CATALOG["course_id"]
LESSON_IDS = CATALOG["lesson_ids"]
CRITERION_IDS = CATALOG["criterion_ids"]
STEPS = ["提案", "中期", "交付", "复盘"]
LEARNER_SLUG = "stu-jia"


def _window(open_offset_hours: float, close_offset_hours: float) -> dict[str, str]:
    now = datetime.now(timezone.utc)
    fmt = "%Y-%m-%dT%H:%M:%SZ"
    return {
        "open": (now + timedelta(hours=open_offset_hours)).strftime(fmt),
        "close": (now + timedelta(hours=close_offset_hours)).strftime(fmt),
    }


def _window_seconds(open_offset_seconds: int, close_offset_seconds: int) -> dict[str, str]:
    now = datetime.now(timezone.utc)
    fmt = "%Y-%m-%dT%H:%M:%SZ"
    return {
        "open": (now + timedelta(seconds=open_offset_seconds)).strftime(fmt),
        "close": (now + timedelta(seconds=close_offset_seconds)).strftime(fmt),
    }


def _seed_with_slug(stack: Any) -> None:
    seed_class(stack)
    # seed_class 建的学习者没有显式 slug；资格对外读按 learnerSlug 寻址，先补公开 slug。
    status, body = stack.http("PUT", "/learners/l-stu", ADMIN, {"slug": LEARNER_SLUG})
    assert status == 200 and body["slug"] == LEARNER_SLUG, (status, body)


def _create_exam(
    stack: Any,
    *,
    status: str = "open",
    window: dict[str, str] | None = None,
    attempts_limit: int = 1,
    course_version: str = "2027.1",
) -> dict[str, Any]:
    payload = {
        "class_id": "accept-class",
        "course_id": COURSE_ID,
        "course_version": course_version,
        "lesson_ids": LESSON_IDS,
        "attempts_limit": attempts_limit,
        "window": window or _window(-1, 1),
        "status": status,
    }
    http_status, body = stack.http("POST", "/exams", ADMIN, payload)
    assert http_status == 201, (http_status, body)
    return body


def _submit_step(stack: Any, exam_id: str, step: str) -> dict[str, Any]:
    payload = {
        "step": step,
        "payload": {"url": f"https://example.com/exam/{step}", "note": f"{step}提交"},
    }
    status, body = stack.http("POST", f"/exams/{exam_id}/submissions", STUDENT, payload)
    assert status == 201, (status, body)
    return body


def _grade(stack: Any, exam_id: str, checks: list[dict[str, Any]], conclusion: str) -> tuple[int, Any]:
    return stack.http(
        "POST",
        f"/exams/{exam_id}/grades",
        ADMIN,
        {"learner_id": "l-stu", "checks": checks, "conclusion": conclusion},
    )


def _all_passed_checks() -> list[dict[str, Any]]:
    checks: list[dict[str, Any]] = []
    for item in CATALOG["criteria"]:
        checks.append(
            {
                "criterion_id": item["id"],
                "passed": True,
                "note": "客户验收通过" if item.get("gate") else f"逐条通过 {item['id']}",
            }
        )
    return checks


def test_exam_main_loop(stack: Any) -> None:
    """主线：建考试→四步提交留档→六条判据逐条判定通过→资格成立。"""
    _seed_with_slug(stack)
    exam = _create_exam(stack)
    exam_id = exam["id"]

    submitted = [_submit_step(stack, exam_id, step) for step in STEPS]
    assert [row["step"] for row in submitted] == STEPS
    assert [row["round"] for row in submitted] == [1, 1, 1, 1]
    assert all(row["payload"]["url"].startswith("https://example.com/exam/") for row in submitted)

    status, rows = stack.http("GET", f"/exams/{exam_id}/submissions", MONITOR)
    assert status == 200, (status, rows)
    assert len(rows) == 4, rows
    assert [row["step"] for row in rows] == STEPS, rows
    assert [row["round"] for row in rows] == [1, 1, 1, 1], rows

    checks = _all_passed_checks()
    assert {check["criterion_id"] for check in checks} == set(CRITERION_IDS)
    status, grade = _grade(stack, exam_id, checks, "passed")
    assert status == 201, (status, grade)
    assert grade["conclusion"] == "passed", grade
    assert len(grade["checks"]) == len(CRITERION_IDS) == 6, grade
    graded_ids = [check["criterion_id"] for check in grade["checks"]]
    assert set(graded_ids) == set(CRITERION_IDS), grade
    assert all(cid in CRITERION_IDS for cid in graded_ids), grade
    by_id = {check["criterion_id"]: check for check in grade["checks"]}
    assert by_id[CATALOG["gate_criterion_id"]]["passed"] is True, by_id
    # 评分人由登录身份署名（实现取 token 用户名）。
    assert grade["grader"] == "admin", grade
    assert grade["history"] == [], grade

    status, entitlements = stack.http("GET", f"/learners/{LEARNER_SLUG}/entitlements", None)
    assert status == 200, (status, entitlements)
    assert len(entitlements) == 1, entitlements
    ent = entitlements[0]
    assert ent["learner_id"] == "l-stu", ent
    assert ent["course_id"] == COURSE_ID, ent
    assert ent["exam_id"] == exam_id, ent
    assert ent["conclusion"] == "passed", ent
    assert ent["course_version"], ent
    assert ent["granted_at"], ent


def test_exam_submission_outside_window(stack: Any) -> None:
    """否定路径：窗口外提交被拒（实现错误码 exam_window_closed，409）。"""
    seed_class(stack)
    exam = _create_exam(stack, status="open", window=_window(-2, -1))
    status, body = stack.http(
        "POST",
        f"/exams/{exam['id']}/submissions",
        STUDENT,
        {"step": "提案", "payload": {"url": "https://example.com/exam/out", "note": "窗口外"}},
    )
    assert status == 409, (status, body)
    assert body["error"]["code"] == "exam_window_closed", body


def test_exam_grade_rejects_passed_with_failed_check(stack: Any) -> None:
    """否定路径：有未过项却给通过被拒（400 invalid_exam_grade）。"""
    seed_class(stack)
    exam = _create_exam(stack)
    checks = [
        {"criterion_id": CATALOG["gate_criterion_id"], "passed": True, "note": "客户验收通过"},
        {"criterion_id": CRITERION_IDS[1], "passed": False, "note": "未通过"},
    ]
    status, body = _grade(stack, exam["id"], checks, "passed")
    assert status == 400, (status, body)
    assert body["error"]["code"] == "invalid_exam_grade", body


def test_exam_entitlement_absent_before_grade(stack: Any) -> None:
    """否定路径：只提交未判定，该课程无资格（空列表）。"""
    _seed_with_slug(stack)
    exam = _create_exam(stack)
    _submit_step(stack, exam["id"], "提案")
    status, entitlements = stack.http("GET", f"/learners/{LEARNER_SLUG}/entitlements?course={COURSE_ID}", None)
    assert status == 200, (status, entitlements)
    assert entitlements == [], entitlements


def test_exam_retake_overwrites_entitlement(stack: Any) -> None:
    """重考覆盖：同 learner 同课程再次通过覆盖前一条；按实现只保留最新一条、无资格历史。"""
    _seed_with_slug(stack)
    first_exam = _create_exam(stack)
    status, body = _grade(stack, first_exam["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)
    status, first_list = stack.http("GET", f"/entitlements?course={COURSE_ID}", None)
    assert status == 200 and len(first_list) == 1, (status, first_list)
    first_granted_at = first_list[0]["granted_at"]

    time.sleep(1.1)  # granted_at 为秒级 RFC3339，等一秒确保覆盖后可观察到新时间
    second_exam = _create_exam(stack, attempts_limit=1)
    status, body = _grade(stack, second_exam["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)

    status, current = stack.http("GET", f"/entitlements?course={COURSE_ID}", None)
    assert status == 200, (status, current)
    assert len(current) == 1, current
    ent = current[0]
    assert ent["exam_id"] == second_exam["id"], ent
    assert ent["granted_at"] > first_granted_at, (ent, first_granted_at)


def test_exam_window_boundary(stack: Any) -> None:
    """窗口边界：now-60s 开、now+2s 关，窗口内先成功；sleep 3s 后同 step 再交被窗口拒绝。"""
    seed_class(stack)
    exam = _create_exam(stack, window=_window_seconds(-60, 2), attempts_limit=1)
    first = _submit_step(stack, exam["id"], "提案")
    assert first["round"] == 1, first

    time.sleep(3)
    status, body = stack.http(
        "POST",
        f"/exams/{exam['id']}/submissions",
        STUDENT,
        {"step": "提案", "payload": {"url": "https://example.com/exam/late", "note": "关窗后"}},
    )
    # 实现先查窗口再查轮次，关窗后返回 exam_window_closed。
    assert status == 409, (status, body)
    assert body["error"]["code"] == "exam_window_closed", body


def test_exam_concurrent_same_step(stack: Any) -> None:
    """并发：两线程同时提交同一 step（attempts_limit=1），一次 201、一次 409，轮次无重复。"""
    seed_class(stack)
    exam = _create_exam(stack, attempts_limit=1)
    barrier = threading.Barrier(2)
    results: list[tuple[int, Any]] = []

    def worker(index: int) -> None:
        barrier.wait()
        status, body = stack.http(
            "POST",
            f"/exams/{exam['id']}/submissions",
            STUDENT,
            {"step": "提案", "payload": {"url": f"https://example.com/exam/concurrent-{index}", "note": "并发"}},
        )
        results.append((status, body))

    threads = [threading.Thread(target=worker, args=(i,)) for i in range(2)]
    for t in threads:
        t.start()
    for t in threads:
        t.join()

    assert len(results) == 2, results
    statuses = sorted(status for status, _ in results)
    assert statuses == [201, 409], results
    conflict = next(body for status, body in results if status == 409)
    assert conflict["error"]["code"] == "exam_attempts_exhausted", conflict
    status, rows = stack.http("GET", f"/exams/{exam['id']}/submissions", MONITOR)
    assert status == 200, (status, rows)
    rounds = [row["round"] for row in rows if row["step"] == "提案"]
    assert len(rows) == 1, rows
    assert rounds == [1], f"并发轮次重复：{rows}"


def test_exam_course_version_supersedes_entitlement(stack: Any) -> None:
    """课程版本：v1 通过得资格；v2 建考把旧资格标过期，v2 判定通过后由新资格取代。"""
    _seed_with_slug(stack)
    v1_exam = _create_exam(stack, course_version="v1")
    status, body = _grade(stack, v1_exam["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)
    status, rows = stack.http("GET", f"/entitlements?course={COURSE_ID}", None)
    assert status == 200 and len(rows) == 1, (status, rows)
    assert rows[0]["course_version"] == "v1", rows

    v2_exam = _create_exam(stack, course_version="v2")
    # 课程版本变更写 expire 事件；对外只返回当前有效一条，旧资格不再出现在当前视图。
    status, expired = stack.http("GET", f"/entitlements?course={COURSE_ID}", None)
    assert status == 200 and expired == [], (status, expired)
    status, history = stack.http(
        "GET", f"/learners/{LEARNER_SLUG}/entitlements/history?course={COURSE_ID}", None
    )
    assert status == 200 and [event["kind"] for event in history] == ["grant", "expire"], (status, history)

    status, body = _grade(stack, v2_exam["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)
    status, current = stack.http("GET", f"/entitlements?course={COURSE_ID}", None)
    assert status == 200 and len(current) == 1, (status, current)
    ent = current[0]
    assert ent["course_version"] == "v2", ent
    assert ent["exam_id"] == v2_exam["id"], ent
    assert not ent.get("expires_at"), ent


def test_exam_entitlement_history_grant_supersede_revoke(stack: Any) -> None:
    """资格历史：grant → supersede（旧）+ grant（新）→ revoke；三种事件可查，撤回后当前有效为空。"""
    _seed_with_slug(stack)
    exam1 = _create_exam(stack, course_version="v1")
    status, body = _grade(stack, exam1["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)

    exam2 = _create_exam(stack, course_version="v1")
    status, body = _grade(stack, exam2["id"], _all_passed_checks(), "passed")
    assert status == 201, (status, body)

    status, current = stack.http("GET", f"/learners/{LEARNER_SLUG}/entitlements?course={COURSE_ID}", None)
    assert status == 200 and len(current) == 1, (status, current)
    assert current[0]["exam_id"] == exam2["id"], current

    status, events = stack.http(
        "GET", f"/learners/{LEARNER_SLUG}/entitlements/history?course={COURSE_ID}", None
    )
    assert status == 200, (status, events)
    kinds = [event["kind"] for event in events]
    # 写入口径：同课程再次通过写 supersede（旧一条）+ grant（新一条），故二次通过后共 3 条事件。
    assert kinds == ["grant", "supersede", "grant"], events
    for event in events:
        assert event["id"] and event["learner_id"] == "l-stu", event
        assert event["course_id"] == COURSE_ID and event["course_version"] == "v1", event
        assert event["exam_id"] and event["conclusion"] == "passed", event
        assert event["at"] and event["by"] == "admin", event

    active_grant_id = [event["id"] for event in events if event["kind"] == "grant"][-1]
    status, body = stack.http("POST", f"/entitlements/{active_grant_id}/revoke", ADMIN, {"reason": "  "})
    assert status == 400 and body["error"]["code"] == "reason_required", (status, body)

    status, revoked = stack.http(
        "POST", f"/entitlements/{active_grant_id}/revoke", ADMIN, {"reason": "材料造假"}
    )
    assert status == 200, (status, revoked)
    assert revoked["kind"] == "revoke" and revoked["reason"] == "材料造假", revoked

    status, current = stack.http("GET", f"/learners/{LEARNER_SLUG}/entitlements?course={COURSE_ID}", None)
    assert status == 200 and current == [], (status, current)
    status, events = stack.http(
        "GET", f"/learners/{LEARNER_SLUG}/entitlements/history?course={COURSE_ID}", None
    )
    assert status == 200, (status, events)
    kinds = [event["kind"] for event in events]
    assert kinds == ["grant", "supersede", "grant", "revoke"], events
    assert kinds.index("grant") < kinds.index("supersede") < kinds.index("revoke")
    assert {"grant", "supersede", "revoke"} <= set(kinds)
