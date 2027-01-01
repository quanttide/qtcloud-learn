"""课程云替身：生产实习期末考的课时目录与判据目录（纯数据）。"""

from __future__ import annotations

from typing import Any

COURSE_CATALOG: dict[str, Any] = {
    "course_id": "production-internship",
    "lessons": [
        {"step": "提案", "id": "production-internship-exam-proposal"},
        {"step": "中期", "id": "production-internship-exam-midterm"},
        {"step": "交付", "id": "production-internship-exam-delivery"},
        {"step": "复盘", "id": "production-internship-exam-retrospective"},
    ],
    "criteria": [
        {"id": "cri-294", "title": "客户验收", "gate": True},
        {"id": "cri-295", "title": "需求理解"},
        {"id": "cri-296", "title": "过程记录"},
        {"id": "cri-297", "title": "交付完整"},
        {"id": "cri-298", "title": "复盘质量"},
        {"id": "cri-299", "title": "可复现性"},
    ],
}
COURSE_CATALOG["lesson_ids"] = [lesson["id"] for lesson in COURSE_CATALOG["lessons"]]
COURSE_CATALOG["criterion_ids"] = [item["id"] for item in COURSE_CATALOG["criteria"]]
COURSE_CATALOG["gate_criterion_id"] = next(
    item["id"] for item in COURSE_CATALOG["criteria"] if item.get("gate")
)


def get_course_catalog() -> dict[str, Any]:
    """返回生产实习期末考的课程云替身目录（只读使用）。"""
    return COURSE_CATALOG
