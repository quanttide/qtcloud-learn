#!/usr/bin/env bash
# 用 CLI 真实接入验收 provider（v0.2.0 闭环）。
# 用法：bash tests/accept-provider.sh
#
# 链路：起身份替身与本地 provider（内存存储、随机/指定端口）→ 用 CLI 命令走完整轮
# 管理动作（建班、学籍、授权、布置作业、补录、名单、核对、例外、作品关联、共享资源与进度、收回授权）
# → 学员本人提交用 curl 带学员 token 调用（CLI 不代持学员身份）→ 断言来自真实返回与退出码。
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
ID_PORT=${ID_PORT:-18081}
API_PORT=${API_PORT:-18080}
WORK=$(mktemp -d)
CLI="$ROOT/src/cli/target/debug/qtcloud-learn"

cleanup() {
  [[ -n "${PROVIDER_PID:-}" ]] && kill "$PROVIDER_PID" 2>/dev/null || true
  [[ -n "${IDENTITY_PID:-}" ]] && kill "$IDENTITY_PID" 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT

fail() { echo "FAIL: $*" >&2; exit 1; }
expect() { # expect <desc> <haystack> <needle>
  local desc=$1 hay=$2 needle=$3
  [[ "$hay" == *"$needle"* ]] || fail "$desc：期望包含 [$needle]，实际：$hay"
}
expect_exit() { # expect_exit <desc> <want> <cmd...>
  local desc=$1 want=$2; shift 2
  local out code=0
  out=$("$@" 2>&1) || code=$?
  [[ $code -eq $want ]] || fail "$desc：期望退出码 $want，实际 $code，输出：$out"
}

# 1. 身份替身：按 Bearer token 返回账号与角色
python3 - "$ID_PORT" <<'PY' &
import json, sys
from http.server import BaseHTTPRequestHandler, HTTPServer

USERS = {
    "admin-token": {"sub": "u-admin", "username": "admin", "role": "admin"},
    "monitor-token": {"sub": "u-monitor", "username": "monitor", "role": "user"},
    "student-token": {"sub": "u-student", "username": "student", "role": "user"},
    "student2-token": {"sub": "u-student2", "username": "student2", "role": "user"},
}

class H(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != "/qtcloud-auth/userinfo":
            self.send_response(404); self.end_headers(); return
        token = self.headers.get("Authorization", "").removeprefix("Bearer ").strip()
        user = USERS.get(token)
        if not user:
            body = json.dumps({"error": {"code": "unauthorized"}}).encode()
            self.send_response(401)
        else:
            body = json.dumps(user).encode()
            self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a):
        pass

HTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
PY
IDENTITY_PID=$!

# 2. 本地 provider（内存存储，身份云指向身份替身；先编译成二进制，便于按 pid 干净收尾）
(cd "$ROOT/src/provider" && go build -o "$WORK/provider-server" ./cmd/server)
QTCLOUD_LEARN_API_BASE_URL="http://127.0.0.1:$ID_PORT" PORT="$API_PORT" \
  "$WORK/provider-server" >"$WORK/provider.log" 2>&1 &
PROVIDER_PID=$!

BASE="http://127.0.0.1:$API_PORT"
for _ in $(seq 1 60); do
  if curl -sf --max-time 2 "$BASE/healthz" >/dev/null 2>&1; then break; fi
  sleep 1
done
curl -sf --max-time 3 "$BASE/healthz" >/dev/null || { cat "$WORK/provider.log"; fail "provider 未就绪"; }

# 3. 构建 CLI
cargo build --quiet --manifest-path "$ROOT/src/cli/Cargo.toml"
[[ -x "$CLI" ]] || fail "CLI 未构建"

ADMIN=( "$CLI" --base-url "$BASE" --token admin-token )
MONITOR=( "$CLI" --base-url "$BASE" --token monitor-token )

# 4. 闭环：平台管理员建班、建学习者、导入学籍、授予班级管理员
"${ADMIN[@]}" --json class create --id accept-class --name 验收班 --status recruiting >/dev/null
"${ADMIN[@]}" --json learner create --id l-mon --user-id u-monitor --name 班级管理员 >/dev/null
"${ADMIN[@]}" --json learner create --id l-stu --user-id u-student --name 学员甲 >/dev/null
"${ADMIN[@]}" --json learner create --id l-stu2 --user-id u-student2 --name 学员乙 >/dev/null
for pair in "l-mon monitor" "l-stu student" "l-stu2 student2"; do
  set -- $pair
  "${ADMIN[@]}" --json enrollment import --class accept-class --learner "$1" --username "$2" >/dev/null
done
out=$("${ADMIN[@]}" --json admin grant --class accept-class --learner l-mon)
expect "授予班级管理员" "$out" '"status": "active"'

out=$("${MONITOR[@]}" --json admin me)
expect "我的被授权班级" "$out" 'accept-class'

# 5. 班级管理员布置作业、读名单、补录
out=$("${MONITOR[@]}" --json assignment create --class accept-class --title 第一次作业)
ASN=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])' <<<"$out")

out=$("${MONITOR[@]}" --json enrollment roster --class accept-class)
[[ $(python3 -c 'import json,sys; print(len(json.load(sys.stdin)["enrollments"]))' <<<"$out") == 3 ]] || fail "名单应为 3 人：$out"

# 6. 学员本人提交（学员 token 调 provider，不由 CLI 代持）
code=$(curl -s -o "$WORK/sub.json" -w '%{http_code}' --max-time 5 -X POST \
  -H 'Content-Type: application/json' -H 'Authorization: Bearer student-token' \
  -d '{"url":"https://example.com/stu","note":"我的说明"}' \
  "$BASE/assignments/$ASN/submissions")
[[ "$code" == 201 ]] || fail "学员本人提交应 201，实际 $code：$(cat "$WORK/sub.json")"
expect "本人提交来源" "$(cat "$WORK/sub.json")" '"source":"self"'

out=$("${MONITOR[@]}" --json submission backfill --assignment "$ASN" --learner l-stu2 --url https://example.com/stu2)
expect "补录来源" "$out" '"source": "admin"'

# 7. 核对与例外
out=$("${MONITOR[@]}" --json reconcile show --assignment "$ASN")
expect "核对计数" "$out" '"submitted": 2'
expect "核对未交" "$out" '"missing": 1'
out=$("${MONITOR[@]}" --json exception list --assignment "$ASN")
expect "例外含未交学员" "$out" '"learner_id": "l-mon"'
out=$("${MONITOR[@]}" --json exception handle --assignment "$ASN" --learner l-mon --resolution waived --note 已在群里确认)
expect "例外处理留痕" "$out" '"status": "handled"'

# 8. 作品关联、共享资源与班级进度
"${ADMIN[@]}" --json artifact create --id art-1 --learner l-stu --class accept-class \
  --title 作品甲 --note 说明 --state 已完成 --url https://example.com/art --assignment "$ASN" >/dev/null
out=$("${MONITOR[@]}" --json shared get --class accept-class)
expect "共享资源作品" "$out" '"id": "art-1"'
expect "共享资源进度" "$out" '"assignment_id": "'"$ASN"'"'
expect "进度已交计数" "$out" '"submitted_count": 2'
expect "进度名单计数" "$out" '"roster_count": 3'

# 9. 收回授权后再操作被拒（403 → 退出码 4）；匿名读共享资源被拒（401 → 3）
GRANT=$("${ADMIN[@]}" --json admin list --class accept-class | python3 -c 'import json,sys; print(next(g["id"] for g in json.load(sys.stdin) if g["status"]=="active"))')
"${ADMIN[@]}" --json admin revoke "$GRANT" --confirm >/dev/null
expect_exit "收回后再布置作业" 4 "${MONITOR[@]}" --json assignment create --class accept-class --title 收回后越权
expect_exit "匿名读共享资源" 3 "$CLI" --base-url "$BASE" --json shared get --class accept-class
"${ADMIN[@]}" --json class create --id other-class --name 外班 --status recruiting >/dev/null
expect_exit "跨班学员读共享资源" 4 "$CLI" --base-url "$BASE" --token student-token --json shared get --class other-class
expect_exit "读不存在的班级共享资源" 5 "$CLI" --base-url "$BASE" --token student-token --json shared get --class nope

# 10. 上一代契约路径 404
code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "$BASE/memberships")
[[ "$code" == 404 ]] || fail "/memberships 应 404，实际 $code"

echo "ACCEPT OK：provider v0.2.0 闭环经 CLI 真实接入通过"
