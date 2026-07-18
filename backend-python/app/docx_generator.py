"""简化 HTML 解析并渲染为 Word 文档（.docx）。

使用标准库 html.parser 解析 HTML，再通过 python-docx 写入 docx，
支持主题色、标题、页眉、页脚页码、水印。
"""

from __future__ import annotations

import logging
from io import BytesIO
from html.parser import HTMLParser
from typing import Any, Optional

logger = logging.getLogger(__name__)


# ---------------------------------------------------------------------------
# HTML -> 抽象节点 解析器
# ---------------------------------------------------------------------------

class _Node:
    __slots__ = ("kind", "text", "children", "attrs", "bold", "italic")

    def __init__(self, kind: str, text: str = "", attrs: Optional[dict] = None,
                 bold: bool = False, italic: bool = False) -> None:
        self.kind = kind            # document / h1-h6 / p / table / tr / th / td / ul / li / img / br / text
        self.text = text
        self.children: list["_Node"] = []
        self.attrs = attrs or {}
        self.bold = bold
        self.italic = italic

    def __repr__(self) -> str:  # pragma: no cover - debug helper
        return f"<_Node:{self.kind} text={self.text[:20]!r} children={len(self.children)}>"


class _Html2Nodes(HTMLParser):
    """将 HTML 扁平化为嵌套的 _Node 树。"""

    _BLOCK_TAGS = {"h1", "h2", "h3", "h4", "h5", "h6",
                   "p", "div", "li", "th", "td",
                   "table", "thead", "tbody", "tr", "ul", "ol",
                   "title", "header", "footer", "section", "article"}

    _INLINE_TAGS = {"b", "strong", "i", "em", "u", "span", "a", "br", "img"}

    _SKIP_TAGS = {"script", "style", "meta", "link", "head", "input", "form", "nav"}

    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.root = _Node("document")
        self._stack: list[_Node] = [self.root]
        self._skip = 0

    def handle_starttag(self, tag: str, attrs) -> None:
        tag = tag.lower()
        if self._skip > 0:
            return
        if tag in self._SKIP_TAGS:
            self._skip += 1
            return
        attr_dict = dict((k, v) for k, v in (attrs or []))
        parent = self._stack[-1]
        node = _Node(tag, attrs=attr_dict)
        parent.children.append(node)
        if tag in self._BLOCK_TAGS or tag in self._INLINE_TAGS:
            self._stack.append(node)

    def handle_endtag(self, tag: str) -> None:
        tag = tag.lower()
        if tag in self._SKIP_TAGS:
            self._skip = max(0, self._skip - 1)
            return
        if self._skip > 0:
            return
        if tag in (self._BLOCK_TAGS | self._INLINE_TAGS):
            # 弹出与当前 tag 匹配的最近节点（容错：未闭合标签）
            for i in range(len(self._stack) - 1, 0, -1):
                if self._stack[i].kind == tag:
                    del self._stack[i:]
                    break

    def handle_startendtag(self, tag: str, attrs) -> None:
        tag = tag.lower()
        if self._skip > 0:
            return
        attr_dict = dict((k, v) for k, v in (attrs or []))
        if tag == "br":
            self._stack[-1].children.append(_Node("br"))
        elif tag == "img":
            self._stack[-1].children.append(_Node("img", attrs=attr_dict))
        else:
            # 作为空块
            self._stack[-1].children.append(_Node(tag, attrs=attr_dict))

    def handle_data(self, data: str) -> None:
        if not data or self._skip > 0:
            return
        parent = self._stack[-1]
        # 空白合并
        text = " ".join(data.split())
        if not text:
            return
        # 粗体 / 斜体标记通过父级 inline 节点的存在传递
        bold = any(n.kind in ("b", "strong") for n in self._stack)
        italic = any(n.kind in ("i", "em") for n in self._stack)
        parent.children.append(_Node("text", text=text, bold=bold, italic=italic))


# ---------------------------------------------------------------------------
# docx 渲染
# ---------------------------------------------------------------------------

def _hex_to_rgb(color: str) -> tuple[int, int, int]:
    color = (color or "").strip().lstrip("#")
    if len(color) == 3:
        color = "".join(ch * 2 for ch in color)
    if len(color) != 6:
        color = "165DFF"
    try:
        return (int(color[0:2], 16), int(color[2:4], 16), int(color[4:6], 16))
    except ValueError:
        return (22, 93, 255)


def _get_title_from_html(root: _Node) -> str:
    """在节点树中查找 <h1> 或 <title> 作为文档标题。"""
    def walk(node: _Node, depth: int) -> Optional[str]:
        if node.kind in ("h1", "title"):
            return " ".join(c.text for c in node.children if c.kind == "text").strip()
        if depth > 6:
            return None
        for child in node.children:
            t = walk(child, depth + 1)
            if t:
                return t
        return None
    return walk(root, 0) or ""


def _render_inline(paragraph, node: _Node, theme_hex: str) -> None:
    """将节点的内联子节点渲染到同一个 paragraph 中（共享粗体 / 斜体样式）。"""
    from docx.shared import RGBColor

    r, g, b = _hex_to_rgb(theme_hex)
    for child in node.children:
        if child.kind == "text":
            run = paragraph.add_run(child.text)
            run.bold = bool(child.bold)
            run.italic = bool(child.italic)
            if node.kind in ("h1", "h2", "h3"):
                run.font.color.rgb = RGBColor(r, g, b)
        elif child.kind == "br":
            paragraph.add_run().add_break()
        # 嵌套块（如 <li><p>xxx</p></li>）：递归展开
        elif child.kind in ("p", "div", "span", "li"):
            _render_inline(paragraph, child, theme_hex)


def _render_table(doc, table_node: _Node, theme_hex: str) -> None:
    from docx.shared import Pt, RGBColor
    from docx.oxml.ns import qn
    from docx.oxml import OxmlElement

    # 收集 <tr>
    rows: list[list[str]] = []

    def walk_tr(n: _Node) -> None:
        if n.kind == "tr":
            cells: list[str] = []
            for c in n.children:
                if c.kind in ("th", "td"):
                    cells.append(_collect_text(c))
            rows.append(cells)
            return
        for c in n.children:
            walk_tr(c)

    walk_tr(table_node)

    if not rows:
        return
    cols = max(len(r) for r in rows)
    table = doc.add_table(rows=len(rows), cols=cols)
    table.style = "Table Grid"
    r, g, b = _hex_to_rgb(theme_hex)

    for ri, row in enumerate(rows):
        row_cells = table.rows[ri].cells
        for ci in range(cols):
            cell_text = row[ci] if ci < len(row) else ""
            cell = row_cells[ci]
            cell.text = ""
            paragraph = cell.paragraphs[0]
            run = paragraph.add_run(cell_text)
            run.font.size = Pt(10)
            if ri == 0:
                run.bold = True
                run.font.color.rgb = RGBColor(255, 255, 255)
                shading = OxmlElement("w:shd")
                shading.set(qn("w:val"), "clear")
                shading.set(qn("w:color"), "auto")
                shading.set(qn("w:fill"), f"{r:02X}{g:02X}{b:02X}")
                cell._tc.get_or_add_tcPr().append(shading)
                for p in cell.paragraphs:
                    pPr = p._p.get_or_add_pPr()
                    jc = OxmlElement("w:jc")
                    jc.set(qn("w:val"), "left")
                    pPr.append(jc)


def _collect_text(node: _Node) -> str:
    parts: list[str] = []

    def walk(n: _Node) -> None:
        if n.kind == "text":
            parts.append(n.text)
        else:
            for c in n.children:
                walk(c)

    walk(node)
    return " ".join(parts).strip()


def _render_list(doc, list_node: _Node, theme_hex: str, ordered: bool) -> None:
    idx = 0
    for child in list_node.children:
        if child.kind == "li":
            idx += 1
            prefix = f"{idx}. " if ordered else "\u2022  "
            paragraph = doc.add_paragraph()
            paragraph.add_run(prefix).bold = False
            _render_inline(paragraph, child, theme_hex)


def _render_block(doc, node: _Node, theme_hex: str) -> None:
    from docx.shared import Pt

    kind = node.kind
    if kind in ("h1", "h2", "h3", "h4", "h5", "h6"):
        level = int(kind[1])
        # 使用标准标题样式
        try:
            style = doc.styles[f"Heading {level}"]
        except KeyError:
            style = "Normal"
        paragraph = doc.add_paragraph(style=style)
        for child in node.children:
            if child.kind == "text":
                paragraph.add_run(child.text).bold = level <= 3
        paragraph.paragraph_format.space_after = Pt(6)
    elif kind in ("p", "div"):
        paragraph = doc.add_paragraph()
        _render_inline(paragraph, node, theme_hex)
    elif kind == "table":
        _render_table(doc, node, theme_hex)
    elif kind == "ul":
        _render_list(doc, node, theme_hex, ordered=False)
    elif kind == "ol":
        _render_list(doc, node, theme_hex, ordered=True)
    else:
        # 递归进入未识别容器
        for child in node.children:
            _render_block(doc, child, theme_hex)


def _apply_header_footer(doc, title: str, subtitle: str, theme_hex: str,
                         watermark: Optional[str]) -> None:
    from docx.oxml.ns import qn
    from docx.oxml import OxmlElement
    from docx.shared import Pt, RGBColor

    r, g, b = _hex_to_rgb(theme_hex)

    for section in doc.sections:
        # 页眉
        header = section.header
        hp = header.paragraphs[0]
        hp.text = ""
        run = hp.add_run(title)
        run.bold = True
        run.font.size = Pt(14)
        run.font.color.rgb = RGBColor(r, g, b)
        if subtitle:
            hp.add_run("  |  " + subtitle).font.size = Pt(10)

        # 页脚（页码）
        footer = section.footer
        fp = footer.paragraphs[0]
        fp.text = ""
        run = fp.add_run("第 ")
        run.font.size = Pt(9)
        # 页码字段（Word 自动更新）
        fld_begin = OxmlElement("w:fldChar")
        fld_begin.set(qn("w:fldCharType"), "begin")
        run._r.append(fld_begin)
        instr = OxmlElement("w:instrText")
        instr.set(qn("xml:space"), "preserve")
        instr.text = "PAGE"
        run._r.append(instr)
        fld_sep = OxmlElement("w:fldChar")
        fld_sep.set(qn("w:fldCharType"), "separate")
        run._r.append(fld_sep)
        fld_end = OxmlElement("w:fldChar")
        fld_end.set(qn("w:fldCharType"), "end")
        run._r.append(fld_end)
        # 静态字
        run2 = fp.add_run(" / 共 ")
        run2.font.size = Pt(9)
        total_begin = OxmlElement("w:fldChar")
        total_begin.set(qn("w:fldCharType"), "begin")
        run2._r.append(total_begin)
        total_instr = OxmlElement("w:instrText")
        total_instr.set(qn("xml:space"), "preserve")
        total_instr.text = "NUMPAGES"
        run2._r.append(total_instr)
        total_sep = OxmlElement("w:fldChar")
        total_sep.set(qn("w:fldCharType"), "separate")
        run2._r.append(total_sep)
        total_end = OxmlElement("w:fldChar")
        total_end.set(qn("w:fldCharType"), "end")
        run2._r.append(total_end)

        run3 = fp.add_run(" 页")
        run3.font.size = Pt(9)

        # 居中对齐
        pPr = fp._p.get_or_add_pPr()
        jc = OxmlElement("w:jc")
        jc.set(qn("w:val"), "center")
        pPr.append(jc)

    # 水印（通过 section 1 的 header 注入 VML 形状）
    if watermark:
        _inject_watermark_vml(doc, watermark, theme_hex)


def _inject_watermark_vml(doc, text: str, theme_hex: str) -> None:
    """向文档第一节的 header 注入 VML 文本框水印。"""
    from docx.oxml.ns import qn
    from docx.oxml import OxmlElement

    section = doc.sections[0]
    header = section.header
    paragraph = header.add_paragraph()
    # 段落属性：水印层
    pPr = paragraph._p.get_or_add_pPr()
    pStyle = OxmlElement("w:pStyle")
    pStyle.set(qn("w:val"), "Header")
    pPr.append(pStyle)

    # VML shape
    r = OxmlElement("w:r")
    rpr = OxmlElement("w:rPr")
    noProof = OxmlElement("w:noProof")
    rpr.append(noProof)
    r.append(rpr)

    drawing = OxmlElement("w:drawing")
    wp_anchor = OxmlElement("wp:anchor")
    for k, v in [
        ("distT", "0"), ("distB", "0"), ("distL", "0"), ("distR", "0"),
        ("simplePos", "0"), ("relativeHeight", "1000"), ("behindDoc", "1"),
        ("locked", "0"), ("layoutInCell", "0"), ("wrapCoords", "0"),
        ("allowOverlap", "1"),
    ]:
        wp_anchor.set(qn(f"wp:{k}"), v)
    simple_pos = OxmlElement("wp:simplePos")
    simple_pos.set("x", "0")
    simple_pos.set("y", "0")
    wp_anchor.append(simple_pos)

    h_pos = OxmlElement("wp:positionH")
    h_pos.set("relativeFrom", "page")
    align = OxmlElement("wp:align")
    align.text = "center"
    h_pos.append(align)
    wp_anchor.append(h_pos)

    v_pos = OxmlElement("wp:positionV")
    v_pos.set("relativeFrom", "page")
    valign = OxmlElement("wp:align")
    valign.text = "middle"
    v_pos.append(valign)
    wp_anchor.append(v_pos)

    extent = OxmlElement("wp:extent")
    extent.set("cx", "6000000")
    extent.set("cy", "1800000")
    wp_anchor.append(extent)

    effect_extent = OxmlElement("wp:effectExtent")
    for k, v in [("l", "0"), ("t", "0"), ("r", "85725"), ("b", "0")]:
        effect_extent.set(k, v)
    wp_anchor.append(effect_extent)

    rot = OxmlElement("wp:rotate")
    rot.text = "-30.00000"
    wp_anchor.append(rot)

    doc_pr = OxmlElement("wp:docPr")
    doc_pr.set("id", "1")
    doc_pr.set("name", "Watermark")
    wp_anchor.append(doc_pr)

    graphic = OxmlElement("a:graphic")
    graphic.set(qn("xmlns:a"), "http://schemas.openxmlformats.org/drawingml/2006/main")
    graphic_data = OxmlElement("a:graphicData")
    graphic_data.set("uri", "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing")

    # 构建 transform + shape
    shape = OxmlElement("wsp:shape")
    shape.set(qn("xmlns:wsp"), "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing")

    sp_pr = OxmlElement("wsp:spPr")
    xfrm = OxmlElement("a:xfrm")
    off = OxmlElement("a:off")
    off.set("x", "0"); off.set("y", "0")
    xfrm.append(off)
    ext = OxmlElement("a:ext")
    ext.set("cx", "6000000"); ext.set("cy", "1800000")
    xfrm.append(ext)
    sp_pr.append(xfrm)

    prst_geom = OxmlElement("a:prstGeom")
    prst_geom.set("prst", "rect")
    av_lst = OxmlElement("a:avLst")
    prst_geom.append(av_lst)
    sp_pr.append(prst_geom)

    no_fill = OxmlElement("a:noFill")
    sp_pr.append(no_fill)

    ln = OxmlElement("a:ln")
    no_fill_ln = OxmlElement("a:noFill")
    ln.append(no_fill_ln)
    sp_pr.append(ln)

    shape.append(sp_pr)

    # 文本体
    tx_body = OxmlElement("wsp:txBody")
    body_pr = OxmlElement("a:bodyPr")
    body_pr.set("wrap", "square"); body_pr.set("lIns", "0"); body_pr.set("tIns", "0")
    body_pr.set("rIns", "0"); body_pr.set("bIns", "0"); body_pr.set("anchor", "ctr")
    tx_body.append(body_pr)
    lst_style = OxmlElement("a:lstStyle")
    tx_body.append(lst_style)
    p = OxmlElement("a:p")
    pPr = OxmlElement("a:pPr")
    pPr.set("algn", "ctr"); pPr.set("defRPr", "1")
    def_rpr = OxmlElement("a:defRPr")
    def_rpr.set("sz", "8000")
    def_rpr.set("b", "0")
    def_rpr.set("i", "0")
    def_rpr.set("u", "none")
    def_rpr.set("strike", "noStrike")
    def_rpr.set("kern", "0")
    def_rpr.set("spc", "0")
    ln = OxmlElement("a:ln")
    no_fill_ln = OxmlElement("a:noFill")
    ln.append(no_fill_ln)
    def_rpr.append(ln)
    solid_fill = OxmlElement("a:solidFill")
    srgb = OxmlElement("a:srgbClr")
    srgb.set("val", theme_hex.lstrip("#")[:6] or "9CA3AF")
    alpha = OxmlElement("a:alpha")
    alpha.set("val", "20000")  # 20%
    srgb.append(alpha)
    solid_fill.append(srgb)
    def_rpr.append(solid_fill)
    latin = OxmlElement("a:latin")
    latin.set("typeface", "SimSun")
    def_rpr.append(latin)
    cs = OxmlElement("a:cs")
    cs.set("typeface", "SimSun")
    def_rpr.append(cs)
    pPr.append(def_rpr)
    p.append(pPr)
    r_text = OxmlElement("a:r")
    t = OxmlElement("a:t")
    t.text = text
    r_text.append(t)
    p.append(r_text)
    tx_body.append(p)
    shape.append(tx_body)

    graphic_data.append(shape)
    graphic.append(graphic_data)
    wp_anchor.append(graphic)
    drawing.append(wp_anchor)
    r.append(drawing)
    paragraph._p.append(r)


# ---------------------------------------------------------------------------
# 公共 API
# ---------------------------------------------------------------------------

def html_to_docx(html: str, title: str = "报告",
                 theme_color: str = "#165DFF",
                 subtitle: str = "",
                 watermark: Optional[str] = None) -> bytes:
    """将简化 HTML（div/table/h1-h6/p/b/i/ul/li/img）渲染为 docx 字节流。"""
    from docx import Document
    from docx.shared import Pt, RGBColor
    from docx.oxml.ns import qn
    from docx.oxml import OxmlElement

    parser = _Html2Nodes()
    parser.feed(html or "")
    parser.close()
    root = parser.root

    theme_hex = (theme_color or "#165DFF").lstrip("#")[:6].upper()
    if len(theme_hex) != 6 or any(c not in "0123456789ABCDEF" for c in theme_hex):
        theme_hex = "165DFF"

    doc_title = title or _get_title_from_html(root) or "报告"

    doc = Document()

    # 默认字体（中文友好）
    style = doc.styles["Normal"]
    style.font.name = "SimSun"
    style.font.size = Pt(11)
    rpr = style.element.get_or_add_rPr()
    rFonts = rpr.find(qn("w:rFonts"))
    if rFonts is None:
        rFonts = OxmlElement("w:rFonts")
        rpr.append(rFonts)
    rFonts.set(qn("w:eastAsia"), "SimSun")

    # 渲染正文：跳过 html/head/body 外壳
    def top_blocks(n: _Node) -> list[_Node]:
        if n.kind in ("html", "body", "document"):
            out: list[_Node] = []
            for c in n.children:
                out.extend(top_blocks(c))
            return out
        return [n]

    for block in top_blocks(root):
        _render_block(doc, block, theme_hex)

    _apply_header_footer(doc, doc_title, subtitle, theme_hex, watermark)

    buf = BytesIO()
    doc.save(buf)
    return buf.getvalue()
