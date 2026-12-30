"""跨端验收套件的公共夹具：身份云替身、本地真实 provider、CLI 与 HTTP 客户端。

每个用例自备前置并拿到一套全新的栈（内存存储、随机端口），互不依赖执行顺序；
外部依赖（身份云）用替身，被测链路（provider / CLI / HTTP）全部是真的。
"""

from __future__ import annotations

import json
import os
import socket
import subprocess
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any

import pytest

ROOT = Path(__file__).resolve().parent.parent

# 合成账号：用户名/密码换 token，token 决定身份（平台管理员与普通账号）。
USERS = {
    "admin": {
        "password": "admin-pass",
        "token": "admin-token",
        "sub": "u-admin",
        "username": "admin",
        "role": "admin",
    },
    "monitor": {
        "password": "monitor-pass",
        "token": "monitor-token",
        "sub": "u-monitor",
        "username": "monitor",
        "role": "user",
    },
    "student": {
        "password": "student-pass",
        "token": "student-token",
        "sub": "u-student",
        "username": "student",
        "role": "user",
    },
    "student2": {
        "password": "student2-pass",
        "token": "student2-token",
        "sub": "u-student2",
        "username": "student2",
        "role": "user",
    },
}
TOKENS = {u["token"]: u for u in USERS.values()}


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


class _IdentityHandler(BaseHTTPRequestHandler):
    """本机身份云替身：/qtcloud-auth/userinfo 与 /qtcloud-auth/oauth/token。"""

    def _json(self, status: int, body: Any) -> None:
        raw = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self) -> None:  # noqa: N802
        if self.path != "/qtcloud-auth/userinfo":
            self._json(404, {"error": {"code": "not_found"}})
            return
        token = self.headers.get("Authorization", "").removeprefix("Bearer ").strip()
        user = TOKENS.get(token)
        if not user:
            self._json(401, {"error": {"code": "unauthorized"}})
            return
        self._json(200, {"sub": user["sub"], "username": user["username"], "role": user["role"]})

    def do_POST(self) -> None:  # noqa: N802
        if self.path != "/qtcloud-auth/oauth/token":
            self._json(404, {"error": {"code": "not_found"}})
            return
        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length).decode()
        form = dict(part.split("=", 1) for part in raw.split("&") if "=" in part)
        username = urllib.parse.unquote(form.get("username", ""))
        password = urllib.parse.unquote(form.get("password", ""))
        user = USERS.get(username)
        if not user or user["password"] != password:
            self._json(400, {"error": "invalid_grant", "error_description": "账号或密码不正确"})
            return
        self._json(200, {"access_token": user["token"], "token_type": "bearer"})

    def log_message(self, *args: Any) -> None:  # 压掉测试输出
        pass


@dataclass
class Stack:
    base: str
    cli_bin: Path
    workdir: Path

    def cli(self, token: str | None, *args: str) -> tuple[int, Any, str]:
        """用真实 CLI 调本地 provider；返回（退出码，解析后的 JSON 或 None，原始输出）。"""
        cmd = [str(self.cli_bin), "--base-url", self.base]
        if token:
            cmd += ["--token", token]
        cmd += list(args)
        proc = subprocess.run(cmd, capture_output=True, text=True, timeout=60, check=False)
        payload: Any = None
        if "--json" in args and proc.stdout.strip():
            try:
                payload = json.loads(proc.stdout)
            except json.JSONDecodeError:
                payload = None
        return proc.returncode, payload, proc.stdout + proc.stderr

    def http(
        self,
        method: str,
        path: str,
        token: str | None = None,
        body: Any = None,
    ) -> tuple[int, Any]:
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base + path, data=data, method=method)
        if data is not None:
            req.add_header("Content-Type", "application/json")
        if token:
            req.add_header("Authorization", f"Bearer {token}")
        try:
            with urllib.request.urlopen(req, timeout=15) as resp:
                raw = resp.read().decode()
                status = resp.status
        except urllib.error.HTTPError as err:
            raw = err.read().decode()
            status = err.code
        try:
            return status, json.loads(raw) if raw else None
        except json.JSONDecodeError:
            return status, raw


@pytest.fixture(scope="session")
def provider_bin(tmp_path_factory: pytest.TempPathFactory) -> Path:
    out = tmp_path_factory.mktemp("bin") / "provider-server"
    subprocess.run(
        ["go", "build", "-o", str(out), "./cmd/server"],
        cwd=ROOT / "src/provider",
        check=True,
    )
    return out


@pytest.fixture(scope="session")
def cli_bin() -> Path:
    subprocess.run(
        ["cargo", "build", "--quiet"],
        cwd=ROOT / "src/cli",
        check=True,
    )
    return ROOT / "src/cli/target/debug/qtcloud-learn"


@pytest.fixture
def stack(provider_bin: Path, cli_bin: Path, tmp_path: Path):
    """一套全新的本地栈：身份替身 + 真实 provider（内存存储、随机端口）。"""
    id_port = free_port()
    identity = ThreadingHTTPServer(("127.0.0.1", id_port), _IdentityHandler)
    threading.Thread(target=identity.serve_forever, daemon=True).start()

    api_port = free_port()
    env = {
        **os.environ,
        "QTCLOUD_LEARN_API_BASE_URL": f"http://127.0.0.1:{id_port}",
        "PORT": str(api_port),
    }
    log = open(tmp_path / "provider.log", "wb")
    proc = subprocess.Popen([str(provider_bin)], env=env, stdout=log, stderr=subprocess.STDOUT)
    base = f"http://127.0.0.1:{api_port}"
    try:
        deadline = time.time() + 30
        ready = False
        while time.time() < deadline:
            try:
                with urllib.request.urlopen(base + "/healthz", timeout=2) as resp:
                    if resp.status == 200:
                        ready = True
                        break
            except Exception:
                time.sleep(0.3)
        if not ready:
            log.flush()
            raise RuntimeError(
                "provider 未就绪：\n" + (tmp_path / "provider.log").read_text(errors="replace")
            )
        yield Stack(base=base, cli_bin=cli_bin, workdir=tmp_path)
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
        log.close()
        identity.shutdown()
        identity.server_close()
