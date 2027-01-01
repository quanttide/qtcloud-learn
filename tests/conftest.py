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

    def _cors(self) -> None:
        # 浏览器里 Lite 与身份云不同源：身份替身同样要放行跨源读写与预检。
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        self.send_header("Access-Control-Allow-Headers", "authorization, content-type")

    def _json(self, status: int, body: Any) -> None:
        raw = json.dumps(body).encode()
        self.send_response(status)
        self._cors()
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_OPTIONS(self) -> None:  # noqa: N802
        self.send_response(204)
        self._cors()
        self.end_headers()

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
    auth_base: str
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


@pytest.fixture(scope="session")
def stack_ports() -> dict[str, int]:
    """会话级固定端口：前端产物按基址编译一次，各用例在同一端口上重启真栈。"""
    return {"auth": free_port(), "api": free_port()}


@pytest.fixture
def stack(provider_bin: Path, cli_bin: Path, tmp_path: Path, stack_ports: dict[str, int]):
    """一套全新的本地栈：身份替身 + 真实 provider（内存存储、随机端口）。"""
    id_port = stack_ports["auth"]
    identity = ThreadingHTTPServer(("127.0.0.1", id_port), _IdentityHandler)
    threading.Thread(target=identity.serve_forever, daemon=True).start()

    api_port = stack_ports["api"]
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
        yield Stack(base=base, auth_base=f"http://127.0.0.1:{id_port}/qtcloud-auth", cli_bin=cli_bin, workdir=tmp_path)
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
        log.close()
        identity.shutdown()
        identity.server_close()


@pytest.fixture(scope="session")
def lite_dist(tmp_path_factory: pytest.TempPathFactory, stack_ports: dict[str, int]) -> Path:
    """按本地栈基址编译 Lite 前端产物（一次编译，会话内复用）。"""
    out = tmp_path_factory.mktemp("lite-web") / "dist"
    env = {
        **os.environ,
        "VITE_QTCLOUD_LEARN_API_BASE_URL": f"http://127.0.0.1:{stack_ports['api']}",
        "VITE_QTCLOUD_AUTH_API_BASE_URL": f"http://127.0.0.1:{stack_ports['auth']}/qtcloud-auth",
    }
    proc = subprocess.run(
        ["npm", "run", "build", "--", "--outDir", str(out), "--emptyOutDir"],
        cwd=ROOT / "src/lite",
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    if proc.returncode != 0:
        raise RuntimeError("Lite 构建失败：\n" + proc.stdout + proc.stderr)
    return out


@pytest.fixture(scope="session")
def studio_dist(tmp_path_factory: pytest.TempPathFactory, stack_ports: dict[str, int]) -> Path:
    """按本地栈基址编译 Studio 网页产物（一次编译，会话内复用）。"""
    out = tmp_path_factory.mktemp("studio-web") / "dist"
    proc = subprocess.run(
        [
            "flutter",
            "build",
            "web",
            "--release",
            "--target=lib/main_admin.dart",
            "--no-web-resources-cdn",
            f"--dart-define=QTCLOUD_LEARN_API_URL=http://127.0.0.1:{stack_ports['api']}",
            f"--dart-define=QTCLOUD_AUTH_API_BASE_URL=http://127.0.0.1:{stack_ports['auth']}/qtcloud-auth",
            "--output",
            str(out),
        ],
        cwd=ROOT / "src/studio",
        capture_output=True,
        text=True,
        check=False,
    )
    if proc.returncode != 0:
        raise RuntimeError("Studio 构建失败：\n" + proc.stdout + proc.stderr)
    return out


class _SiteHandler(BaseHTTPRequestHandler):
    """静态站：托管前端产物，未知路径回退 index.html（单页应用路由）。"""

    dist: Path = Path(".")

    def do_GET(self) -> None:  # noqa: N802
        path = urllib.parse.urlparse(self.path).path
        target = self.dist / path.lstrip("/")
        if path.endswith("/"):
            target = target / "index.html"
        if not target.is_file():
            target = self.dist / "index.html"
        raw = target.read_bytes()
        ctype = "text/html"
        suffix = target.suffix
        if suffix in (".js", ".mjs"):
            ctype = "text/javascript"
        elif suffix == ".css":
            ctype = "text/css"
        elif suffix == ".json":
            ctype = "application/json"
        elif suffix == ".svg":
            ctype = "image/svg+xml"
        elif suffix == ".wasm":
            ctype = "application/wasm"
        elif suffix == ".png":
            ctype = "image/png"
        elif suffix == ".ttf":
            ctype = "font/ttf"
        elif suffix == ".otf":
            ctype = "font/otf"
        elif suffix == ".woff2":
            ctype = "font/woff2"
        self.send_response(200)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, *args: Any) -> None:
        pass


def _serve_site(dist: Path):
    """在随机端口上托管前端产物，返回站点根地址。"""
    handler = type("_BoundSiteHandler", (_SiteHandler,), {"dist": dist})
    port = free_port()
    server = ThreadingHTTPServer(("127.0.0.1", port), handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server, f"http://127.0.0.1:{port}"


@pytest.fixture
def lite_site(lite_dist: Path):
    """在随机端口上托管 Lite 产物，返回站点根地址。"""
    server, base = _serve_site(lite_dist)
    try:
        yield base
    finally:
        server.shutdown()
        server.server_close()


@pytest.fixture
def studio_site(studio_dist: Path):
    """在随机端口上托管 Studio 产物，返回站点根地址。"""
    server, base = _serve_site(studio_dist)
    try:
        yield base
    finally:
        server.shutdown()
        server.server_close()


def _chromium_executable() -> Path | None:
    """本机已装的无头 Chromium：优先 Playwright 缓存里任意一份可用产物。"""
    cache = Path.home() / ".cache/ms-playwright"
    candidates = sorted(cache.glob("chromium_headless_shell-*/chrome-headless-shell-linux64/chrome-headless-shell"))
    for path in reversed(candidates):
        if path.is_file():
            return path
    chrome = Path("/usr/bin/google-chrome")
    if chrome.is_file():
        return chrome
    return None


@pytest.fixture
def browser_page(stack: Stack, tmp_path: Path):
    """真浏览器（无头 Chromium）；失败时留下截图与控制台日志，并报出浏览器不可用的原因。"""
    sync_api = pytest.importorskip("playwright.sync_api", reason="未安装 playwright：浏览器验收无法运行")
    exe = _chromium_executable()
    if exe is None:
        pytest.skip("本机没有可用的 Chromium（缺少 playwright install 的浏览器）：浏览器验收无法运行")
    with sync_api.sync_playwright() as p:
        try:
            browser = p.chromium.launch(executable_path=str(exe))
        except Exception as err:  # noqa: BLE001
            pytest.skip(f"无头 Chromium 启动失败，浏览器验收无法运行：{err}")
        context = browser.new_context(viewport={"width": 1280, "height": 800})
        page = context.new_page()
        console: list[str] = []
        page.on("console", lambda msg: console.append(f"{msg.type}: {msg.text}"))
        page.on("pageerror", lambda err: console.append(f"pageerror: {err}"))
        try:
            yield page
        except BaseException:
            shot = tmp_path / "failure.png"
            try:
                page.screenshot(path=str(shot), full_page=True)
            except Exception:  # noqa: BLE001
                pass
            print("\n浏览器截图：", shot)
            print("控制台：", "\n".join(console) or "（无）")
            print("页面文案：", page.inner_text("body")[:1200])
            raise
        finally:
            context.close()
            browser.close()
