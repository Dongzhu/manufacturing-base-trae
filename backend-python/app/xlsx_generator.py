"""结构化数据 -> Excel 报告（带样式：主题色、冻结表头、合并标题行、数字右对齐）。

数据约定（支持多 sheet）:
    {
        "meta": { "项目名称": "...", "作者": "...", ... },
        "measurements": [ {"编号": 1, "测量值": 123.45, ...}, ... ],
        "details": [ ... ],
        "notes": [ {"备注": "..."}, ... ]
    }
每个顶级 key 对应一个 sheet。值为 dict -> 键值表；值为 list[dict] -> 明细表。
"""

from __future__ import annotations

import logging
from io import BytesIO
from typing import Any, Iterable, Mapping, Optional, Sequence

logger = logging.getLogger(__name__)

# ---------------------------------------------------------------------------
# 样式工具
# ---------------------------------------------------------------------------

def _normalize_theme(color: str) -> str:
    c = (color or "").strip().lstrip("#")
    if len(c) == 3:
        c = "".join(ch * 2 for ch in c)
    if len(c) != 6 or any(ch not in "0123456789abcdefABCDEF" for ch in c):
        c = "165DFF"
    return c.upper()


def _looks_numeric(value: Any) -> bool:
    if isinstance(value, bool):
        return False
    if isinstance(value, (int, float)):
        return True
    if isinstance(value, str):
        s = value.strip()
        if not s:
            return False
        try:
            float(s.replace(",", ""))
            return True
        except ValueError:
            return False
    return False


def _as_number(value: Any) -> Optional[float]:
    try:
        if isinstance(value, bool):
            return None
        if isinstance(value, (int, float)):
            return float(value)
        if isinstance(value, str):
            s = value.strip().replace(",", "")
            if not s:
                return None
            return float(s)
    except (TypeError, ValueError):
        return None
    return None


def _title_for(key: str, sheet_titles: Optional[dict[str, str]]) -> str:
    if sheet_titles and key in sheet_titles:
        return str(sheet_titles[key])
    mapping = {
        "meta": "元数据",
        "metadata": "元数据",
        "measurements": "测量数据",
        "details": "明细",
        "notes": "备注",
    }
    return mapping.get(key, key)


# ---------------------------------------------------------------------------
# Workbook / 样式初始化
# ---------------------------------------------------------------------------

def _build_styles(wb, theme_hex: str):
    from openpyxl.styles import (
        Alignment, Border, Font, PatternFill, Side,
    )

    thin = Side(border_style="thin", color="BFBFBF")
    border = Border(left=thin, right=thin, top=thin, bottom=thin)

    title_font = Font(name="微软雅黑", size=16, bold=True, color="FFFFFF")
    title_fill = PatternFill("solid", fgColor=theme_hex)
    title_align = Alignment(horizontal="center", vertical="center")

    header_font = Font(name="微软雅黑", size=11, bold=True, color="FFFFFF")
    header_fill = PatternFill("solid", fgColor=theme_hex)
    header_align = Alignment(horizontal="center", vertical="center", wrap_text=True)

    cell_font = Font(name="微软雅黑", size=11)
    alt_fill = PatternFill("solid", fgColor="F5F7FA")
    cell_align = Alignment(horizontal="left", vertical="center", wrap_text=True)
    num_align = Alignment(horizontal="right", vertical="center")

    key_font = Font(name="微软雅黑", size=11, bold=True)

    return {
        "title_font": title_font, "title_fill": title_fill, "title_align": title_align,
        "header_font": header_font, "header_fill": header_fill,
        "header_align": header_align,
        "cell_font": cell_font, "alt_fill": alt_fill,
        "cell_align": cell_align, "num_align": num_align,
        "key_font": key_font,
        "border": border,
    }


# ---------------------------------------------------------------------------
# Sheet 写入
# ---------------------------------------------------------------------------

def _write_metadata_sheet(ws, sheet_title: str, data: Mapping[str, Any], styles,
                          theme_hex: str) -> None:
    from openpyxl.utils import get_column_letter
    from openpyxl.styles import Alignment

    # 标题行：合并 A:B
    ws.cell(row=1, column=1, value=sheet_title)
    ws.merge_cells(start_row=1, start_column=1, end_row=1, end_column=2)
    c = ws.cell(row=1, column=1)
    c.font = styles["title_font"]
    c.fill = styles["title_fill"]
    c.alignment = styles["title_align"]
    c.border = styles["border"]
    ws.row_dimensions[1].height = 32

    # 键值对
    row = 3
    items = list(data.items()) if isinstance(data, Mapping) else []
    for k, v in items:
        k_cell = ws.cell(row=row, column=1, value=str(k))
        k_cell.font = styles["key_font"]
        k_cell.alignment = Alignment(horizontal="left", vertical="center")
        k_cell.border = styles["border"]

        v_text = ""
        if isinstance(v, (list, tuple, set)):
            v_text = ", ".join(str(x) for x in v)
        elif isinstance(v, Mapping):
            v_text = "; ".join(f"{kk}={vv}" for kk, vv in v.items())
        elif v is None:
            v_text = ""
        else:
            v_text = str(v)
        v_cell = ws.cell(row=row, column=2, value=v_text)
        v_cell.font = styles["cell_font"]
        v_cell.alignment = styles["cell_align"]
        v_cell.border = styles["border"]
        row += 1

    ws.column_dimensions["A"].width = 24
    ws.column_dimensions["B"].width = 60
    ws.freeze_panes = "A2"


def _write_table_sheet(ws, sheet_title: str,
                       rows: Sequence[Mapping[str, Any]], styles,
                       theme_hex: str) -> None:
    from openpyxl.utils import get_column_letter

    if not rows:
        ws.cell(row=1, column=1, value=sheet_title + "（无数据）")
        ws.cell(row=1, column=1).font = styles["title_font"]
        return

    # 合并列名（保持插入顺序；使用第一个出现的 key 集合的并集）
    columns: list[str] = []
    seen: set[str] = set()
    for r in rows:
        if isinstance(r, Mapping):
            for k in r.keys():
                ks = str(k)
                if ks not in seen:
                    seen.add(ks)
                    columns.append(ks)

    ncols = max(len(columns), 1)
    # 标题行：合并 1..ncols
    ws.cell(row=1, column=1, value=sheet_title)
    if ncols > 1:
        ws.merge_cells(start_row=1, start_column=1, end_row=1, end_column=ncols)
    title = ws.cell(row=1, column=1)
    title.font = styles["title_font"]
    title.fill = styles["title_fill"]
    title.alignment = styles["title_align"]
    title.border = styles["border"]
    for col in range(2, ncols + 1):
        c = ws.cell(row=1, column=col)
        c.fill = styles["title_fill"]
        c.border = styles["border"]
    ws.row_dimensions[1].height = 32

    # 表头
    header_row = 2
    for idx, name in enumerate(columns, start=1):
        cell = ws.cell(row=header_row, column=idx, value=name)
        cell.font = styles["header_font"]
        cell.fill = styles["header_fill"]
        cell.alignment = styles["header_align"]
        cell.border = styles["border"]
    ws.row_dimensions[header_row].height = 22

    # 数字列探测：如果某列 70% 以上的值可解析为数字，则该列右对齐
    numeric_flags: list[bool] = [False] * len(columns)
    if rows:
        for ci, col in enumerate(columns):
            total = 0
            numeric = 0
            for r in rows:
                if isinstance(r, Mapping) and col in r and r[col] is not None and r[col] != "":
                    total += 1
                    if _looks_numeric(r[col]):
                        numeric += 1
            if total > 0 and numeric / max(total, 1) >= 0.7:
                numeric_flags[ci] = True

    # 数据行
    for ri, row_data in enumerate(rows, start=header_row + 1):
        for ci, col in enumerate(columns, start=1):
            raw = row_data.get(col) if isinstance(row_data, Mapping) else None
            cell = ws.cell(row=ri, column=ci)
            if numeric_flags[ci] and _looks_numeric(raw):
                num = _as_number(raw)
                if num is not None:
                    cell.value = num
                    if num == int(num):
                        cell.number_format = "#,##0"
                    else:
                        cell.number_format = "#,##0.00"
                else:
                    cell.value = "" if raw is None else str(raw)
            elif raw is None:
                cell.value = ""
            else:
                cell.value = raw
            cell.font = styles["cell_font"]
            cell.border = styles["border"]
            if numeric_flags[ci]:
                cell.alignment = styles["num_align"]
            else:
                cell.alignment = styles["cell_align"]
            if (ri - header_row - 1) % 2 == 1:
                cell.fill = styles["alt_fill"]

    # 列宽自适应（简单策略）
    for ci, col in enumerate(columns, start=1):
        max_len = max(
            [len(str(col))]
            + [
                len(str(row_data.get(col, "")))
                for row_data in rows
                if isinstance(row_data, Mapping)
            ]
        )
        width = min(max(max_len * 1.5 + 4, 10), 50)
        ws.column_dimensions[get_column_letter(ci)].width = width

    ws.freeze_panes = f"A{header_row + 1}"


# ---------------------------------------------------------------------------
# 公共 API
# ---------------------------------------------------------------------------

def data_to_xlsx(data: dict, sheet_titles: Optional[dict[str, str]] = None,
                 theme_color: str = "165DFF",
                 global_title: Optional[str] = None) -> bytes:
    """将结构化 dict 写入带样式的 .xlsx 并返回 bytes。

    参数:
        data: { sheet_key1: {...}, sheet_key2: [ {...}, ... ] }
              Mapping -> 元数据键值表； list[Mapping] -> 明细表。
        sheet_titles: 可选 { sheet_key: 展示标题 }。默认按约定中文映射。
        theme_color: 十六进制颜色字符串（可带 #）。
        global_title: 可选，若提供，则在第一个 sheet 之前再添加一个「报告封面」。
    """
    from openpyxl import Workbook

    if not isinstance(data, Mapping) or not data:
        data = {"数据": {}}

    theme_hex = _normalize_theme(theme_color)

    wb = Workbook()
    # 删除默认 sheet，按需创建
    default = wb.active
    wb.remove(default)

    styles = _build_styles(wb, theme_hex)

    if global_title:
        ws = wb.create_sheet(title="报告封面")
        _write_metadata_sheet(
            ws, global_title,
            {"生成时间": "", "数据章节数": str(len(data))},
            styles, theme_hex,
        )

    for key in data.keys():
        payload = data[key]
        title = _title_for(key, sheet_titles)
        ws = wb.create_sheet(title=title[:31] or "Sheet")
        if isinstance(payload, Mapping):
            _write_metadata_sheet(ws, title, payload, styles, theme_hex)
        elif isinstance(payload, (list, tuple)):
            # 可能 list 内不是 dict（例如字符串列表）：标准化
            normalized: list[dict[str, Any]] = []
            for item in payload:
                if isinstance(item, Mapping):
                    normalized.append(dict(item))  # type: ignore[arg-type]
                else:
                    normalized.append({"值": item})
            _write_table_sheet(ws, title, normalized, styles, theme_hex)
        else:
            _write_metadata_sheet(ws, title, {"值": payload}, styles, theme_hex)

    buf = BytesIO()
    wb.save(buf)
    return buf.getvalue()
