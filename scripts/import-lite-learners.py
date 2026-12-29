#!/usr/bin/env python3
"""把 lite 的静态学员、作品与班级归属导入学习云（Learner / LearnArtifact / Enrollment）。

默认 dry-run（只打印动作）；加 --apply 才写入。脚本幂等，可重复运行核对。
数据源：src/lite/src/learners.seed.json（页面契约形状的静态快照）。
"""
import argparse
import json
import os
import sys
import urllib.error
import urllib.request
from pathlib import Path

CLASS_ID_BY_NAME = {
    "AI编程班": "vibe-coding",
    "AI创意班": "vibe-creating",
    "生产实习班": "production-internship",
}
ARTIFACT_FIELDS = (
    "id", "learner_id", "class_id", "class_name",
    "title", "note", "state", "url", "action",
)
LEARNER_FIELDS = ("id", "name", "badge", "note")


def load_token(args):
    if args.token:
        return args.token
    env = os.environ.get("QTCLOUD_LEARN_ADMIN_TOKEN")
    if env:
        return env
    path = os.path.expanduser("~/.config/quanttide/credentials.json")
    if os.path.exists(path):
        data = json.load(open(path))
        key = args.auth_base.rstrip("/") + "/qtcloud-auth"
        if key in data and data[key].get("token"):
            return data[key]["token"]
        for value in data.values():
            if isinstance(value, dict) and value.get("token"):
                return value["token"]
    raise SystemExit("未提供管理员 token：用 --token、QTCLOUD_LEARN_ADMIN_TOKEN 或 ~/.config/quanttide/credentials.json")


def request_json(method, url, token=None, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            raw = resp.read().decode()
            return resp.status, (json.loads(raw) if raw.strip() else None)
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode()
        raise RuntimeError(f"{method} {url} -> HTTP {exc.code}: {raw[:300]}")


def desired_learners(seed):
    rows = []
    for index, learner in enumerate(seed["learners"]):
        rows.append({
            "id": f"learner-{index + 1:02d}-{learner['id']}",
            "name": learner["name"],
            "badge": learner["badge"],
            "note": learner["note"],
        })
    return rows


def desired_artifacts(seed):
    rows = []
    for index, learner in enumerate(seed["learners"]):
        learner_id = f"learner-{index + 1:02d}-{learner['id']}"
        for work_index, work in enumerate(learner["works"]):
            class_name = work["className"]
            artifact = {
                "id": f"{learner_id}-{work_index + 1:02d}",
                "learner_id": learner_id,
                "class_id": CLASS_ID_BY_NAME.get(class_name, class_name),
                "class_name": class_name,
                "title": work["title"],
                "note": work["note"],
                "state": work["state"],
                "url": work["url"],
            }
            if work.get("action"):
                artifact["action"] = work["action"]
            rows.append(artifact)
    return rows


def desired_enrollments(seed):
    rows = []
    seen = set()
    for index, learner in enumerate(seed["learners"]):
        learner_id = f"learner-{index + 1:02d}-{learner['id']}"
        for work in learner["works"]:
            class_name = work["className"]
            class_id = CLASS_ID_BY_NAME.get(class_name, class_name)
            key = (class_id, learner_id)
            if key in seen:
                continue
            seen.add(key)
            rows.append({
                "class_id": class_id,
                "learner_id": learner_id,
                "username": learner["name"],
            })
    return rows


def diff_fields(current, desired, fields):
    out = {}
    for key in fields:
        if current.get(key, "") != desired.get(key, ""):
            out[key] = desired.get(key, "")
    return out


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--apply", action="store_true", help="写入学习云（默认 dry-run）")
    parser.add_argument("--api-base", default="https://api.quanttide.com/qtcloud-learn")
    parser.add_argument("--auth-base", default="https://api.quanttide.com")
    parser.add_argument("--token", default="")
    parser.add_argument("--seed", default="src/lite/src/learners.seed.json")
    parser.add_argument("--seed-file", default="")
    args = parser.parse_args()

    seed_path = args.seed_file or str(Path(__file__).resolve().parent.parent / args.seed)
    seed = json.load(open(seed_path))
    base = args.api_base.rstrip("/")
    token = load_token(args)

    _, existing_learners = request_json("GET", base + "/learners")
    existing_learners = {row["id"]: row for row in existing_learners or []}
    _, existing_artifacts = request_json("GET", base + "/artifacts")
    existing_artifacts = {row["id"]: row for row in existing_artifacts or []}

    learner_create = learner_update = learner_unchanged = 0
    for desired in desired_learners(seed):
        current = existing_learners.get(desired["id"])
        if current is None:
            learner_create += 1
            print(f"create learner {desired['id']} ({desired['name']})")
            if args.apply:
                _, saved = request_json("POST", base + "/learners", token, desired)
                existing_learners[saved["id"]] = saved
            continue
        patch = diff_fields(current, desired, LEARNER_FIELDS)
        patch.pop("id", None)
        if not patch:
            learner_unchanged += 1
            continue
        learner_update += 1
        print(f"update learner {desired['id']}: {json.dumps(patch, ensure_ascii=False)}")
        if args.apply:
            _, saved = request_json("PUT", base + "/learners/" + desired["id"], token, patch)
            existing_learners[saved["id"]] = saved

    artifact_create = artifact_update = artifact_unchanged = 0
    for desired in desired_artifacts(seed):
        current = existing_artifacts.get(desired["id"])
        if current is None:
            artifact_create += 1
            print(f"create artifact {desired['id']} ({desired['title']})")
            if args.apply:
                _, saved = request_json("POST", base + "/artifacts", token, desired)
                existing_artifacts[saved["id"]] = saved
            continue
        patch = diff_fields(current, desired, ARTIFACT_FIELDS)
        patch.pop("id", None)
        if not patch:
            artifact_unchanged += 1
            continue
        artifact_update += 1
        print(f"update artifact {desired['id']}: {json.dumps(patch, ensure_ascii=False)}")
        if args.apply:
            _, saved = request_json("PUT", base + "/artifacts/" + desired["id"], token, patch)
            existing_artifacts[saved["id"]] = saved

    _, existing_enrollments = request_json("GET", base + "/enrollments", token)
    existing_enrollments = {
        (row.get("class_id"), row.get("learner_id"))
        for row in (existing_enrollments or {}).get("enrollments", [])
    }
    enrollment_create = enrollment_unchanged = 0
    for desired in desired_enrollments(seed):
        key = (desired["class_id"], desired["learner_id"])
        if key in existing_enrollments:
            enrollment_unchanged += 1
            continue
        enrollment_create += 1
        print(f"enroll {desired['class_id']} <- {desired['learner_id']} ({desired['username']})")
        if args.apply:
            request_json("POST", base + "/admin/enrollments", token, desired)
            existing_enrollments.add(key)

    if args.apply:
        _, after_learners = request_json("GET", base + "/learners")
        after_learner_map = {row["id"]: row for row in after_learners or []}
        for desired in desired_learners(seed):
            current = after_learner_map.get(desired["id"])
            if current is None or diff_fields(current, desired, LEARNER_FIELDS):
                raise SystemExit(f"学习者核对失败：{desired['id']}")
        _, after_artifacts = request_json("GET", base + "/artifacts")
        after_artifact_map = {row["id"]: row for row in after_artifacts or []}
        for desired in desired_artifacts(seed):
            current = after_artifact_map.get(desired["id"])
            if current is None or diff_fields(current, desired, ARTIFACT_FIELDS):
                raise SystemExit(f"作品核对失败：{desired['id']}")
        _, after_enrollments = request_json("GET", base + "/enrollments", token)
        after_pairs = {
            (row.get("class_id"), row.get("learner_id"))
            for row in (after_enrollments or {}).get("enrollments", [])
        }
        for desired in desired_enrollments(seed):
            if (desired["class_id"], desired["learner_id"]) not in after_pairs:
                raise SystemExit(f"报名核对失败：{desired['class_id']} <- {desired['learner_id']}")
        print(
            f"verified: learners={len(desired_learners(seed))}, "
            f"artifacts={len(desired_artifacts(seed))}, "
            f"enrollments={len(desired_enrollments(seed))}"
        )

    mode = "apply" if args.apply else "dry-run"
    print(
        f"summary ({mode}): learners create={learner_create} update={learner_update} unchanged={learner_unchanged}; "
        f"artifacts create={artifact_create} update={artifact_update} unchanged={artifact_unchanged}; "
        f"enrollments create={enrollment_create} unchanged={enrollment_unchanged}"
    )


if __name__ == "__main__":
    try:
        main()
    except RuntimeError as exc:
        print(str(exc), file=sys.stderr)
        sys.exit(1)
