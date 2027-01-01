"""班级生命周期端到端验收：期次建班 → 登录入班 → 练习/考试作业 → 进度口径 → 结业记录 → 归档只读。"""

from __future__ import annotations

from typing import Any

from support import ADMIN, STUDENT


def test_class_lifecycle_term_enroll_progress_graduation_archive(stack: Any) -> None:
    # 建班带期次与阶段
    status, cls = stack.http(
        "POST",
        "/classes",
        ADMIN,
        {"id": "life-class", "name": "生命周期班", "status": "recruiting", "term": "2027-q1", "phase": "teaching"},
    )
    assert status == 201, (status, cls)
    assert cls["term"] == "2027-q1" and cls["phase"] == "teaching", cls

    # 入班只认登录：匿名 401；登录学员报名 = 课堂报名 / 学习中
    status, err = stack.http("POST", "/classes/life-class/enrollments", None, {})
    assert status == 401 and err["error"]["code"] == "authorization_required", (status, err)
    status, enrolled = stack.http("POST", "/classes/life-class/enrollments", STUDENT, {})
    assert status == 201, (status, enrolled)
    learner_id = enrolled["enrollment"]["learner_id"]
    assert enrolled["enrollment"]["source"] == "课堂报名", enrolled
    assert enrolled["enrollment"]["status"] == "学习中", enrolled

    # 练习与考试各一条作业
    status, practice = stack.http(
        "POST", "/classes/life-class/assignments", ADMIN, {"title": "练习一", "type": "练习"}
    )
    assert status == 201, (status, practice)
    status, exam_assignment = stack.http(
        "POST", "/classes/life-class/assignments", ADMIN, {"title": "期末考作业", "type": "考试"}
    )
    assert status == 201, (status, exam_assignment)

    # 学员提交练习与考试类作业；进度只算练习，考试类提交不进练习进度
    status, body = stack.http(
        "POST", f"/assignments/{practice['id']}/submissions", STUDENT, {"url": "https://example.com/practice", "note": "练习提交"}
    )
    assert status == 201, (status, body)
    status, body = stack.http(
        "POST", f"/assignments/{exam_assignment['id']}/submissions", STUDENT, {"url": "https://example.com/exam-assignment", "note": "考试作业提交"}
    )
    assert status == 201, (status, body)

    status, progress = stack.http("GET", "/classes/life-class/progress", ADMIN)
    assert status == 200, (status, progress)
    assert progress["class_id"] == "life-class", progress
    rows = progress["learners"]
    assert len(rows) == 1, rows
    row = rows[0]
    assert row["learner_id"] == learner_id, row
    assert row["practice_total"] == 1, row
    assert row["practice_submitted"] == 1, row
    assert row["last_submitted_at"], row
    assert row.get("exam_id", "") == "" and row.get("latest_step", "") == "", row

    # 结业记录单列写入
    status, graduation = stack.http(
        "POST",
        "/classes/life-class/graduations",
        ADMIN,
        {"learner_id": learner_id, "conclusion": "通过", "note": "全部考核完成"},
    )
    assert status == 201, (status, graduation)
    assert graduation["conclusion"] == "通过" and graduation["learner_id"] == learner_id, graduation
    status, graduations = stack.http("GET", "/classes/life-class/graduations", ADMIN)
    assert status == 200 and len(graduations) == 1, (status, graduations)

    # 归档后作业与提交写操作 409 class_archived，读不受影响
    status, archived = stack.http("PATCH", "/classes/life-class", ADMIN, {"phase": "archived"})
    assert status == 200 and archived["phase"] == "archived", (status, archived)
    status, body = stack.http(
        "POST", f"/assignments/{practice['id']}/submissions", STUDENT, {"url": "https://example.com/late"}
    )
    assert status == 409 and body["error"]["code"] == "class_archived", (status, body)
    status, body = stack.http("POST", "/classes/life-class/assignments", ADMIN, {"title": "归档后布置"})
    assert status == 409 and body["error"]["code"] == "class_archived", (status, body)
    status, cls = stack.http("GET", "/classes/life-class", None)
    assert status == 200 and cls["phase"] == "archived", (status, cls)
