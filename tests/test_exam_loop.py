"""考试链路端到端验收（契约级）：考试对象、四步提交、逐条判定与资格。

真实 provider + 假身份云，不碰界面；断言只写真实返回值。
"""

from __future__ import annotations

import time
from datetime import datetime, timedelta, timezone
from typing import Any

from support import ADMIN, MONITOR, STUDENT, seed_class

COURSE_ID = "production-internship"
LESSON_IDS = [
    "production-internship-exam-proposal",
    "production-internship-exam-midterm",
    "production-internship-exam-delivery",
    "production-internship-exam-retrospective",
]
CRITERIA = ["cri-294", "cri-295", "cri-296", "cri-297", "cri-298", "cri-299"]
STEPS = ["提案", "中期", "交付", "复盘"]
LEARNER_SLUG = "stu-jia"


def _window(open_offset_hours: float, close_offset_hours: float) -> dict[str, str]:
    now = datetime.now(timezone.utc)
    fmt = "%Y-%m-%dT%H:%M:%SZ"
    return {
        "open": (now + timedelta(hours=open_offset_hours)).strftime(fmt),
        "close": (now + timedelta(hours=close_offset_hours)).strftime(fmt),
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
    for index, criterion_id in enumerate(CRITERIA):
        checks.append(
            {
                "criterion_id": criterion_id,
                "passed": True,
                "note": "客户验收通过" if index == 0 else f"逐条通过 {criterion_id}",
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

    status, grade = _grade(stack, exam_id, _all_passed_checks(), "passed")
    assert status == 201, (status, grade)
    assert grade["conclusion"] == "passed", grade
    assert len(grade["checks"]) == 6, grade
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
        {"criterion_id": "cri-294", "passed": True, "note": "客户验收通过"},
        {"criterion_id": "cri-295", "passed": False, "note": "未通过"},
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
