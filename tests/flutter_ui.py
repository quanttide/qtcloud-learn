"""Flutter 网页产物的浏览器操作辅助：开启语义树后按页面文案与输入框标签驱动页面。

Flutter 网页用画布绘制界面，文字不在普通 DOM 里；打开内置语义（无障碍）树后，
页面上看得见的文案与输入框才会以无障碍节点出现，这里只按那些节点操作。
"""

from __future__ import annotations

import time
from typing import Any


class FlutterUi:
    def __init__(self, page: Any, base: str) -> None:
        self.page = page
        self.base = base

    def open(self, path: str = "/") -> None:
        """打开页面并打开语义树。"""
        self.page.goto(self.base + path, wait_until="domcontentloaded")
        self.page.wait_for_selector("flt-semantics-placeholder", timeout=60000)
        self.page.evaluate("document.querySelector('flt-semantics-placeholder')?.click()")
        self.page.wait_for_selector("flt-semantics", timeout=20000)

    def labels(self) -> list[str]:
        return self.page.eval_on_selector_all(
            "flt-semantics",
            "els => els.map(e => (e.getAttribute('aria-label') || '') || (e.textContent || '').trim())"
            ".filter(Boolean)",
        )

    def text(self) -> str:
        return "\n".join(self.labels())

    def wait_text(self, text: str, timeout: float = 25.0) -> None:
        deadline = time.time() + timeout
        while time.time() < deadline:
            if text in self.text():
                return
            time.sleep(0.25)
        raise AssertionError(f"页面未出现「{text}」；页面文案：\n{self.text()[:1500]}")

    def wait_text_gone(self, text: str, timeout: float = 25.0) -> None:
        deadline = time.time() + timeout
        while time.time() < deadline:
            if text not in self.text():
                return
            time.sleep(0.25)
        raise AssertionError(f"页面仍出现「{text}」；页面文案：\n{self.text()[:1500]}")

    def wait_gone_text(self, text: str, timeout: float = 25.0) -> None:
        self.wait_text_gone(text, timeout)

    def tap(self, text: str, timeout: float = 15.0, exact: bool = True) -> None:
        """点最内层文案（或无障碍标签）等于 text 的语义节点。"""
        deadline = time.time() + timeout
        last = ""
        while time.time() < deadline:
            handle = self.page.evaluate_handle(
                """(args) => {
                    const [text, exact] = args;
                    const nodes = [...document.querySelectorAll('flt-semantics')];
                    const label = (n) => ((n.getAttribute('aria-label') || '') || (n.textContent || '')).trim();
                    const lines = (n) => label(n).split('\\n').map((s) => s.trim()).filter(Boolean);
                    const leaves = nodes.filter((n) => n.querySelectorAll('flt-semantics').length === 0);
                    const pool = leaves.length ? leaves : nodes;
                    const hits = pool.filter((n) => exact ? lines(n).includes(text) : label(n).includes(text));
                    return hits.length ? hits[hits.length - 1] : null;
                }""",
                [text, exact],
            )
            element = handle.as_element()
            if element is not None:
                try:
                    element.click(timeout=3000)
                    return
                except Exception:  # noqa: BLE001
                    # Flutter 会随状态重建语义节点，节点失效时重找重试。
                    pass
            time.sleep(0.25)
            last = self.text()[:800]
        raise AssertionError(f"找不到可点的节点「{text}」；页面文案：\n{last}")

    def _find_input(self, aria_label: str) -> Any:
        """按无障碍标签找输入框；Flutter 窄屏会把外层标题并进 aria-label，按行匹配。"""
        handle = self.page.evaluate_handle(
            """(text) => {
                const fields = [...document.querySelectorAll('input')];
                const match = fields.filter((f) => {
                    const label = f.getAttribute('aria-label') || '';
                    return label === text || label.split('\\n').map((s) => s.trim()).includes(text);
                });
                return match.length ? match[0] : null;
            }""",
            aria_label,
        )
        return handle.as_element()

    def type_into(self, aria_label: str, value: str) -> None:
        """在带无障碍标签的输入框里输入：先聚焦，再逐字输入（Flutter 输入框会随输入重建）。"""
        deadline = time.time() + 15.0
        field = None
        while time.time() < deadline:
            field = self._find_input(aria_label)
            if field is not None:
                break
            time.sleep(0.25)
        if field is None:
            raise AssertionError(f"找不到输入框「{aria_label}」；页面文案：\n{self.text()[:800]}")
        try:
            field.click(timeout=3000)
        except Exception:  # noqa: BLE001
            field = self._find_input(aria_label)
            if field is None:
                raise AssertionError(f"输入框「{aria_label}」在聚焦前失效")
            field.click(timeout=3000)
        time.sleep(0.4)
        self.page.keyboard.type(value, delay=70)
        time.sleep(0.3)

    def fill(self, aria_label: str, value: str) -> None:
        self.type_into(aria_label, value)

    def login(self, username: str, password: str, auth_base: str) -> None:
        """在登录页用账号密码登录（Studio 与 Lite 的登录表单都吃这一套）。"""
        self.type_into("用户名", username)
        self.type_into("密码", password)
        self.tap("登录", exact=True)
