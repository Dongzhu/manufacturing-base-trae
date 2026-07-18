"""多格式报告 OCR / 文本提取"""

from __future__ import annotations

import io
import json
import re
from typing import Any

NORMALIZE = {
    "关键尺寸": "dimension",
    "尺寸": "dimension",
    "外观": "appearance",
    "硬度": "hardness",
    "重量": "weight",
    "结论": "conclusion",
}


def detect_format(filename: str, mime: str) -> str:
    lower = filename.lower()
    if lower.endswith(".json"):
        return "json"
    if lower.endswith((".csv", ".tsv")):
        return "csv"
    if lower.endswith(".pdf"):
        return "pdf"
    if lower.endswith((".doc", ".docx")):
        return "word"
    if lower.endswith((".png", ".jpg", ".jpeg", ".webp", ".bmp")):
        return "image"
    if "json" in mime:
        return "json"
    if mime.startswith("text/"):
        return "text"
    if mime.startswith("image/"):
        return "image"
    return "binary"


def normalize_key(label: str) -> str:
    label = label.strip()
    for cn, en in NORMALIZE.items():
        if cn in label:
            return en
    return re.sub(r"\s+", "_", label.lower())


def parse_kv_text(text: str) -> tuple[dict[str, Any], list[dict[str, Any]]]:
    measurements: dict[str, Any] = {}
    blocks: list[dict[str, Any]] = []
    kv_re = re.compile(r"^[\s*]*(.+?)[\s:：]+(.+?)[\s*]*$")
    num_re = re.compile(r"^-?\d+(\.\d+)?$")
    for i, line in enumerate(text.splitlines()):
        line = line.strip()
        if not line:
            continue
        m = kv_re.match(line)
        if not m:
            continue
        label, val = m.group(1).strip(), m.group(2).strip()
        key = normalize_key(label)
        blocks.append({"label": label, "value": val, "row": i, "col": 0})
        if num_re.match(val):
            try:
                measurements[key] = float(val)
            except ValueError:
                measurements[key] = val
        else:
            measurements[key] = val
    return measurements, blocks


def extract_pdf(content: bytes) -> str:
    import fitz  # PyMuPDF

    with fitz.open(stream=content, filetype="pdf") as doc:
        parts = []
        for page in doc:
            parts.append(page.get_text())
        return "\n".join(parts)


def extract_docx(content: bytes) -> str:
    from docx import Document

    doc = Document(io.BytesIO(content))
    return "\n".join(p.text for p in doc.paragraphs if p.text.strip())


def extract_image(content: bytes) -> str:
    from PIL import Image
    import pytesseract

    img = Image.open(io.BytesIO(content))
    return pytesseract.image_to_string(img, lang="chi_sim+eng")


def extract_from_bytes(filename: str, mime: str, content: bytes) -> dict[str, Any]:
    fmt = detect_format(filename, mime)

    if fmt == "json":
        data = json.loads(content.decode("utf-8"))
        if isinstance(data, dict) and "measurements" in data:
            measurements = data["measurements"]
        elif isinstance(data, dict):
            measurements = {k: v for k, v in data.items() if k not in ("confidence", "raw_text")}
        else:
            measurements = {"value": data}
        return {
            "confidence": 0.95,
            "raw_text": json.dumps(data, ensure_ascii=False),
            "measurements": measurements,
            "layout_hints": [],
            "source_format": fmt,
        }

    text = ""
    confidence = 0.75

    if fmt == "pdf":
        text = extract_pdf(content)
        confidence = 0.88
    elif fmt == "word":
        text = extract_docx(content)
        confidence = 0.86
    elif fmt == "image":
        try:
            text = extract_image(content)
            confidence = 0.82
        except Exception:
            text = ""
            confidence = 0.3
    elif fmt in ("text", "csv"):
        text = content.decode("utf-8", errors="replace")
        confidence = 0.8
    else:
        raise ValueError(f"不支持的文件格式: {filename}")

    measurements, blocks = parse_kv_text(text)
    if measurements:
        confidence = max(confidence, 0.85)

    return {
        "confidence": confidence,
        "raw_text": text,
        "measurements": measurements,
        "layout_hints": blocks,
        "source_format": fmt,
    }
