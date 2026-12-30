"""用例共用的业务前置与断言辅助：全部走真实 CLI 与真实 HTTP，不使用任何替身数据。"""

from __future__ import annotations

from typing import Any

ADMIN = "admin-token"
MONITOR = "monitor-token"
STUDENT = "student-token"
STUDENT2 = "student2-token"

# 上一代契约路径与它被移除后应得的结果（404 无路由；405 同路径存在其它方法）。
LEGACY_ENDPOINTS: list[tuple[str, str]] = [
    ("GET", "/memberships"),
    ("GET", "/me/memberships"),
    ("POST", "/memberships"),
    ("PATCH", "/submissions/sub-1/review"),
    ("POST", "/submissions/sub-1/review"),
    ("GET", "/enrollments/accept-class:l-stu/progress"),
    ("POST", "/enrollments/accept-class:l-stu/progress"),
    ("POST", "/classes/accept-class/enrollments"),
    ("POST", "/classes/accept-class/assignments/reconcile"),
]

# 上一代 Class 字段与展示投影：v0.2.0 起不再出现。
LEGACY_CLASS_FIELDS = ("course", "signup", "note", "sections", "term", "cohort_name")


def seed_class(stack: Any, class_id: str = "accept-class") -> None:
    """前置：平台管理员建班、建学习者、导入学籍、授予班级管理员。"""
    code, _, out = stack.cli(
        ADMIN, "--json", "class", "create", "--id", class_id, "--name", "验收班", "--status", "recruiting"
    )
    assert code == 0, out
    for learner_id, user_id, name in [
        ("l-mon", "u-monitor", "班级管理员"),
        ("l-stu", "u-student", "学员甲"),
        ("l-stu2", "u-student2", "学员乙"),
    ]:
        code, _, out = stack.cli(
            ADMIN, "--json", "learner", "create", "--id", learner_id, "--user-id", user_id, "--name", name
        )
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


def submit_as_student(stack: Any, assignment_id: str, token: str = STUDENT, **body: Any) -> dict[str, Any]:
    payload = {"url": "https://example.com/work", **body}
    status, response = stack.http("POST", f"/assignments/{assignment_id}/submissions", token, payload)
    assert status == 201, response
    return response
