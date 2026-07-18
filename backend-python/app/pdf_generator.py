"""HTML 转 PDF：多通道可回退渲染服务。

渲染通道优先级（首选 -> 回退）:
    1. weasyprint  (若已安装)    - 首选，对 CSS @page / 表格 / 中文支持最完善
    2. xhtml2pdf   (基础方案)    - 始终可用
    3. chromium    (可选)        - playwright 或 selenium + 本地 chromium
"""

from __future__ import annotations

import logging
import os
from io import BytesIO
from typing import Any, Optional

logger = logging.getLogger(__name__)

# ---------------------------------------------------------------------------
# 引擎探测（在导入时完成一次，避免每次渲染都重复探测）
# ---------------------------------------------------------------------------

_ENGINES: dict[str, bool] = {}


def _probe_weasyprint() -> bool:
    try:
        import weasyprint  # noqa: F401

        return True
    except Exception:
        return False


def _probe_xhtml2pdf() -> bool:
    try:
        from xhtml2pdf import pisa  # noqa: F401

        return True
    except Exception:
        return False


def _probe_chromium() -> bool:
    # playwright
    try:
        from playwright.sync_api import sync_playwright  # noqa: F401

        return True
    except Exception:
        pass
    # selenium
    try:
        from selenium import webdriver  # noqa: F401

        return True
    except Exception:
        return False


def engines_available() -> list[str]:
    """返回当前 Python 环境中可用的渲染引擎名称列表。"""
    names = []
    if _ENGINES.get("weasyprint"):
        names.append("weasyprint")
    if _ENGINES.get("xhtml2pdf"):
        names.append("xhtml2pdf")
    if _ENGINES.get("chromium"):
        names.append("chromium")
    return names


_ENGINES["weasyprint"] = _probe_weasyprint()
_ENGINES["xhtml2pdf"] = _probe_xhtml2pdf()
_ENGINES["chromium"] = _probe_chromium()


# ---------------------------------------------------------------------------
# 主题 / 品牌化 CSS 注入
# ---------------------------------------------------------------------------

DEFAULT_THEME: dict[str, str] = {
    "theme_color": "#165DFF",
    "brand": "",
    "title": "报告",
    "subtitle": "",
}


def _normalize_theme(options: Optional[dict[str, Any]]) -> dict[str, str]:
    theme = dict(DEFAULT_THEME)
    if options:
        for key in ("theme_color", "brand", "title", "subtitle"):
            if key in options and options[key] is not None:
                theme[key] = str(options[key])
    return theme


def inject_theme_css(html: str, theme: Optional[dict[str, Any]] = None) -> str:
    """在 HTML <head> 中注入品牌化 / 主题色 CSS。"""
    t = _normalize_theme(theme)
    color = t["theme_color"] or "#165DFF"
    brand = (t["brand"] or "").strip()
    title = (t["title"] or "").strip()
    subtitle = (t["subtitle"] or "").strip()

    header_html = ""
    if title or brand:
        parts = []
        if brand:
            parts.append(f'<span class="report-brand">{_html_escape(brand)}</span>')
        if title:
            parts.append(f'<span class="report-title">{_html_escape(title)}</span>')
        if subtitle:
            parts.append(f'<span class="report-subtitle">{_html_escape(subtitle)}</span>')
        header_html = (
            '<div class="report-header">' + " &middot; ".join(parts) + "</div>"
        )

    css = f"""
    <style type="text/css">
      :root {{ --theme-color: {color}; }}
      body {{ font-family: "SimSun", "Microsoft YaHei", "Noto Sans CJK SC", serif;
              color: #1f2937; line-height: 1.55; }}
      h1, h2, h3 {{ color: {color}; }}
      table {{ border-collapse: collapse; width: 100%; }}
      th, td {{ border: 1px solid #d1d5db; padding: 6px 10px; font-size: 12px; }}
      th {{ background: {color}; color: #ffffff; }}
      tr:nth-child(even) td {{ background: #f8fafc; }}
      .report-header {{
        border-bottom: 2px solid {color};
        padding-bottom: 8px;
        margin-bottom: 16px;
        font-size: 14px;
      }}
      .report-brand {{ color: {color}; font-weight: 700; margin-right: 8px; }}
      .report-title {{ font-weight: 700; margin-right: 8px; }}
      .report-subtitle {{ color: #6b7280; font-size: 12px; }}
      @page {{ size: A4; margin: 2cm; }}
    </style>
    """

    # 注入 <head>
    if "</head>" in html:
        html = html.replace("</head>", css + "</head>", 1)
    elif "<head>" in html:
        html = html.replace("<head>", "<head>" + css, 1)
    else:
        html = "<!DOCTYPE html><html><head><meta charset='utf-8'/>" + css + "</head><body>" + html + "</body></html>"

    # 注入报告头部（body 起始处）
    if header_html and "<body>" in html:
        html = html.replace("<body>", "<body>" + header_html, 1)

    return html


def _html_escape(s: str) -> str:
    return (
        s.replace("&", "&amp;")
        .replace("<", "&lt;")
        .replace(">", "&gt;")
        .replace('"', "&quot;")
        .replace("'", "&#39;")
    )


# ---------------------------------------------------------------------------
# 水印
# ---------------------------------------------------------------------------

def add_watermark(html: str, text: str = "草稿", opacity: float = 0.12,
                  color: str = "#9CA3AF") -> str:
    """在报告背景注入重复文本水印（CSS 实现，无需外部依赖）。"""
    if not text:
        return html
    safe = _html_escape(text)
    watermark_css = f"""
    <style type="text/css">
      body {{ position: relative; }}
      body::before {{
        content: "{safe}";
        position: fixed;
        top: 0; left: 0; right: 0; bottom: 0;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 120px;
        color: {color};
        opacity: {opacity};
        transform: rotate(-30deg);
        pointer-events: none;
        z-index: -1;
        white-space: pre;
        letter-spacing: 20px;
      }}
    </style>
    """
    if "</head>" in html:
        html = html.replace("</head>", watermark_css + "</head>", 1)
    else:
        html = watermark_css + html
    return html


# ---------------------------------------------------------------------------
# HTML 规范化
# ---------------------------------------------------------------------------

def _ensure_html_document(html: str) -> str:
    low = html.lower()
    if "<html" in low and "<body" in low:
        return html
    return (
        "<!DOCTYPE html><html><head><meta charset='utf-8'/></head><body>"
        + html
        + "</body></html>"
    )


# ---------------------------------------------------------------------------
# 各通道实现
# ---------------------------------------------------------------------------

def _render_weasyprint(html: str) -> bytes:
    from weasyprint import HTML  # type: ignore

    buf = BytesIO()
    HTML(string=html).write_pdf(buf)
    return buf.getvalue()


def _render_xhtml2pdf(html: str) -> bytes:
    from xhtml2pdf import pisa  # type: ignore

    buf = BytesIO()
    result = pisa.CreatePDF(html, dest=buf, encoding="utf-8")
    if result.err:
        raise RuntimeError("xhtml2pdf 渲染失败")
    return buf.getvalue()


def _is_running_in_container() -> bool:
    try:
        return (
            os.path.exists("/.dockerenv")
            or os.path.exists("/run/.containerenv")
            or "container" in os.environ
        )
    except Exception:
        return False


def _get_chromium_args() -> list[str]:
    args = [
        "--headless=new",
        "--disable-gpu",
        "--disable-dev-shm-usage",
        "--disable-extensions",
        "--disable-software-rasterizer",
    ]
    if _is_running_in_container():
        args.append("--no-sandbox")
    return args


def _render_chromium(html: str) -> bytes:
    chromium_args = _get_chromium_args()
    try:
        from playwright.sync_api import sync_playwright  # type: ignore

        with sync_playwright() as p:
            browser = p.chromium.launch(args=chromium_args)
            try:
                page = browser.new_page()
                page.set_content(html, wait_until="networkidle")
                pdf_bytes = page.pdf(format="A4", print_background=True)
            finally:
                browser.close()
        return pdf_bytes
    except Exception as exc:
        logger.debug("playwright chromium 渲染失败: %s", exc)

    try:
        import base64
        import tempfile

        from selenium import webdriver  # type: ignore
        from selenium.webdriver.chrome.options import Options  # type: ignore

        opts = Options()
        for arg in chromium_args:
            opts.add_argument(arg)
        driver = webdriver.Chrome(options=opts)
        try:
            with tempfile.NamedTemporaryFile(
                "w", suffix=".html", delete=False, encoding="utf-8"
            ) as tmp:
                tmp.write(html)
                tmp_path = tmp.name
            driver.get("file://" + tmp_path.replace(os.sep, "/"))
            result = driver.execute_cdp_cmd(
                "Page.printToPDF",
                {"printBackground": True, "paperWidth": 8.27, "paperHeight": 11.69},
            )
            data = base64.b64decode(result["data"])
            try:
                os.unlink(tmp_path)
            except OSError:
                pass
            return data
        finally:
            driver.quit()
    except Exception as exc:
        logger.debug("selenium chromium 渲染失败: %s", exc)
        raise RuntimeError("chromium 渲染失败") from exc


# ---------------------------------------------------------------------------
# 主入口
# ---------------------------------------------------------------------------

def html_to_pdf(html: str, options: Optional[dict[str, Any]] = None) -> bytes:
    """将 HTML 渲染为 PDF 字节流，按 weasyprint -> xhtml2pdf -> chromium 顺序回退。

    options 支持:
        theme: { theme_color, brand, title, subtitle }
        watermark: str  (默认不添加)
        engine: "weasyprint" | "xhtml2pdf" | "chromium" | None (自动)
    """
    options = options or {}
    theme = options.get("theme")
    html = inject_theme_css(html, theme)
    watermark = options.get("watermark")
    if watermark:
        html = add_watermark(html, text=str(watermark))
    html = _ensure_html_document(html)

    requested = options.get("engine")
    chain: list[str]
    if requested:
        chain = [str(requested)]
    else:
        chain = []
        if _ENGINES["weasyprint"]:
            chain.append("weasyprint")
        if _ENGINES["xhtml2pdf"]:
            chain.append("xhtml2pdf")
        if _ENGINES["chromium"]:
            chain.append("chromium")

    if not chain:
        raise RuntimeError(
            "未检测到任何可用 PDF 渲染引擎，请至少安装 weasyprint 或 xhtml2pdf"
        )

    last_err: Optional[Exception] = None
    for engine in chain:
        try:
            if engine == "weasyprint":
                logger.info("使用 weasyprint 通道渲染 PDF")
                return _render_weasyprint(html)
            if engine == "xhtml2pdf":
                logger.info("使用 xhtml2pdf 通道渲染 PDF")
                return _render_xhtml2pdf(html)
            if engine == "chromium":
                logger.info("使用 chromium 通道渲染 PDF")
                return _render_chromium(html)
        except Exception as exc:
            last_err = exc
            logger.warning("通道 %s 渲染失败，尝试下一通道: %s", engine, exc)

    raise RuntimeError(f"所有 PDF 渲染通道均失败: {last_err}") from last_err
