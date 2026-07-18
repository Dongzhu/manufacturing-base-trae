"""多格式报告渲染服务（FastAPI）。

端点:
    POST /render   -> 将 HTML / 结构化数据渲染为 pdf / docx / xlsx / html
    GET  /health   -> 健康检查（含可用渲染引擎列表）
"""

from __future__ import annotations

import logging
import os
from typing import Any, Optional

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import Response
from pydantic import BaseModel, Field

from . import pdf_generator as _pdf
from . import docx_generator as _docx
from . import xlsx_generator as _xlsx

# ---------------------------------------------------------------------------
# 日志
# ---------------------------------------------------------------------------

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s | %(message)s",
)
logger = logging.getLogger("render-server")

# ---------------------------------------------------------------------------
# FastAPI 应用
# ---------------------------------------------------------------------------

app = FastAPI(
    title="多格式报告渲染服务",
    version="1.0.0",
    description="支持 PDF / DOCX / XLSX / HTML 四种输出格式，"
                "HTML 输入通过 html_to_pdf/html_to_docx 渲染，"
                "结构化数据通过 data_to_xlsx 渲染为 Excel。",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=[o.strip() for o in os.environ.get("CORS_ALLOWED_ORIGINS", "").split(",") if o.strip()]
    or (["*"] if os.environ.get("DEBUG", "").lower() in ("1", "true", "yes") else []),
    allow_credentials=bool(os.environ.get("CORS_ALLOWED_ORIGINS", "").strip()),
    allow_methods=["GET", "POST"],
    allow_headers=["*"],
)


# ---------------------------------------------------------------------------
# 请求 / 响应模型
# ---------------------------------------------------------------------------

class ThemeOptions(BaseModel):
    theme_color: Optional[str] = Field(default="#165DFF", description="十六进制主题色")
    brand: Optional[str] = Field(default=None, description="品牌/公司名称")
    title: Optional[str] = Field(default="报告", description="报告标题")
    subtitle: Optional[str] = Field(default=None, description="副标题")


class RenderOptions(BaseModel):
    theme: Optional[ThemeOptions] = Field(default=None)
    watermark: Optional[str] = Field(default=None, description="水印文本，例如 '草稿'")
    engine: Optional[str] = Field(default=None, description="仅 PDF 有效: weasyprint/xhtml2pdf/chromium")
    filename: Optional[str] = Field(default=None, description="响应 Content-Disposition 文件名")


class RenderRequest(BaseModel):
    html: Optional[str] = Field(default=None, description="HTML 源字符串；format=pdf/docx/html 时需要")
    format: str = Field(default="pdf", description="输出格式: pdf/docx/xlsx/html")
    data: Optional[dict] = Field(default=None, description="结构化数据；format=xlsx 时需要")
    options: Optional[RenderOptions] = Field(default=None)


# ---------------------------------------------------------------------------
# 健康检查
# ---------------------------------------------------------------------------

@app.get("/health", tags=["meta"])
def health() -> dict[str, Any]:
    engines = _pdf.engines_available()
    extra = []
    try:
        import docx  # noqa: F401
        extra.append("docx")
    except Exception:
        pass
    try:
        import openpyxl  # noqa: F401
        extra.append("xlsx")
    except Exception:
        pass
    return {
        "status": "ok",
        "service": "多格式报告渲染服务",
        "engines_available": engines + extra,
    }


# ---------------------------------------------------------------------------
# 渲染主入口
# ---------------------------------------------------------------------------

_MEDIA: dict[str, str] = {
    "pdf": "application/pdf",
    "docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    "xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    "html": "text/html; charset=utf-8",
}

_EXT: dict[str, str] = {
    "pdf": "pdf",
    "docx": "docx",
    "xlsx": "xlsx",
    "html": "html",
}


def _normalize_theme_dict(opt: Optional[ThemeOptions]) -> dict[str, Any]:
    if opt is None:
        return {}
    result: dict[str, Any] = {}
    if opt.theme_color is not None:
        result["theme_color"] = opt.theme_color
    if opt.brand is not None:
        result["brand"] = opt.brand
    if opt.title is not None:
        result["title"] = opt.title
    if opt.subtitle is not None:
        result["subtitle"] = opt.subtitle
    return result


def _build_filename(options: Optional[RenderOptions], fmt: str) -> str:
    base = (options and options.filename) or "report"
    # 清理潜在的路径字符
    base = "".join(ch for ch in base if ch.isalnum() or ch in "-_ ")
    ext = _EXT.get(fmt, fmt)
    return f"{base}.{ext}"


def _dispatch_render(req: RenderRequest) -> bytes:
    fmt = (req.format or "pdf").lower()
    options = req.options

    if fmt == "pdf":
        if not req.html:
            raise HTTPException(status_code=400, detail="format=pdf 需要提供 html 字段")
        pdf_options: dict[str, Any] = {}
        if options:
            pdf_options["theme"] = _normalize_theme_dict(options.theme)
            if options.watermark:
                pdf_options["watermark"] = options.watermark
            if options.engine:
                pdf_options["engine"] = options.engine
        try:
            return _pdf.html_to_pdf(req.html, options=pdf_options)
        except HTTPException:
            raise
        except Exception as exc:
            logger.warning("PDF 渲染失败: %s", exc)
            raise HTTPException(status_code=500, detail=f"PDF 渲染失败: {exc}")

    if fmt == "docx":
        if not req.html:
            raise HTTPException(status_code=400, detail="format=docx 需要提供 html 字段")
        theme = _normalize_theme_dict(options.theme if options else None)
        try:
            return _docx.html_to_docx(
                req.html,
                title=theme.get("title", "报告"),
                theme_color=theme.get("theme_color", "#165DFF"),
                subtitle=theme.get("subtitle", ""),
                watermark=options.watermark if options else None,
            )
        except HTTPException:
            raise
        except Exception as exc:
            logger.warning("DOCX 渲染失败: %s", exc)
            raise HTTPException(status_code=500, detail=f"DOCX 渲染失败: {exc}")

    if fmt == "xlsx":
        if not req.data:
            raise HTTPException(status_code=400, detail="format=xlsx 需要提供 data 字段")
        theme = _normalize_theme_dict(options.theme if options else None)
        try:
            return _xlsx.data_to_xlsx(
                req.data,
                sheet_titles=None,
                theme_color=theme.get("theme_color", "165DFF"),
                global_title=theme.get("title"),
            )
        except HTTPException:
            raise
        except Exception as exc:
            logger.warning("XLSX 渲染失败: %s", exc)
            raise HTTPException(status_code=500, detail=f"XLSX 渲染失败: {exc}")

    if fmt == "html":
        # HTML 直接返回（注入主题），便于前端调试 / 预览
        html = req.html or ""
        if options and options.theme:
            html = _pdf.inject_theme_css(html, _normalize_theme_dict(options.theme))
            if options.watermark:
                html = _pdf.add_watermark(html, text=options.watermark)
        return html.encode("utf-8")

    raise HTTPException(
        status_code=400,
        detail=f"不支持的 format: {req.format}。可选: pdf / docx / xlsx / html",
    )


@app.post("/render", tags=["render"])
def render(req: RenderRequest) -> Response:
    fmt = (req.format or "pdf").lower()
    if fmt not in _MEDIA:
        raise HTTPException(
            status_code=400,
            detail=f"不支持的 format: {req.format}。可选: pdf / docx / xlsx / html",
        )
    body = _dispatch_render(req)
    filename = _build_filename(req.options, fmt)
    headers = {
        "Content-Disposition": f"attachment; filename=\"{filename}\"",
    }
    return Response(content=body, media_type=_MEDIA[fmt], headers=headers)


# ---------------------------------------------------------------------------
# uvicorn 启动入口（便于开发： python -m app.server）
# ---------------------------------------------------------------------------

def _parse_bind(env: str, default_host: str, default_port: int) -> tuple[str, int]:
    raw = (os.environ.get(env) or "").strip()
    if not raw:
        return default_host, default_port
    if raw.startswith("http://") or raw.startswith("https://"):
        raw = raw.split("//", 1)[1]
    host, _, port = raw.rpartition(":")
    if not host:
        host = default_host
    try:
        return host, int(port)
    except ValueError:
        return host, default_port


if __name__ == "__main__":  # pragma: no cover
    import uvicorn

    host, port = _parse_bind("PYTHON_RENDER_URL", "0.0.0.0", 8001)
    logger.info("启动渲染服务于 http://%s:%d", host, port)
    uvicorn.run(app, host=host, port=port, log_level="info")
