"""更精确地校验每个预置模板的 layout_config JSON 合法性。"""
import json
import re
from pathlib import Path

seed = Path(__file__).parent.parent / "database" / "seed_data" / "025_quality_preset_templates_seed.sql"
text = seed.read_text(encoding="utf-8")

# 找到每个 "preset" 字面值（模板类别标识），从中定位 schema_definition / layout_config / html_template 三列
# 策略: 逐行扫描，识别每个 INSERT 块，提取 schema_definition 后的两个 JSON/HTML 字符串
blocks = re.split(r"INSERT\s+INTO\s+quality_templates", text, flags=re.IGNORECASE)[1:]
print(f"发现 {len(blocks)} 个预置模板 INSERT 块")

template_pattern = re.compile(
    r"'([A-Z]+-[A-Z]+-[0-9]+)'\s*,\s*'([^']+)'",
)
failures = []
for idx, block in enumerate(blocks):
    # 找到 template_code 作为块标识
    code_match = template_pattern.search(block)
    code = code_match.group(1) if code_match else f"<未知-{idx+1}>"

    # 在 VALUES 行中定位 'preset', '{"fields":' 之后的两个字符串列
    # schema_definition 为字段 JSON，之后的逗号分隔列依次是 layout_config, html_template
    # 使用字符扫描定位
    pos = block.find("'preset'")
    if pos < 0:
        failures.append(f"{code}: 找不到 preset 标记")
        continue

    # 从 preset 后开始按逗号/单引号解析后续字段
    # schema_definition -> layout_config -> html_template
    cursor = pos + len("'preset'")
    # 跳过逗号空格
    while cursor < len(block) and block[cursor] in ", \t\r\n":
        cursor += 1

    # 1. 提取 schema_definition: 单引号或 NULL
    def extract_field(src, start):
        if src[start:start+4].upper() == "NULL":
            return None, start + 4
        if src[start] == "'":
            # 扫描到下一个非转义单引号
            i = start + 1
            out = []
            while i < len(src):
                ch = src[i]
                if ch == "'":
                    # 两个连续单引号是转义的一个单引号
                    if i + 1 < len(src) and src[i+1] == "'":
                        out.append("'")
                        i += 2
                        continue
                    break
                else:
                    out.append(ch)
                    i += 1
            return "".join(out), i + 1
        return None, start

    # 跳过字段 schema_definition
    _, cursor = extract_field(block, cursor) if block[cursor] == "'" else (None, cursor + (4 if block[cursor:cursor+4].upper() == "NULL" else 0))

    # 跳过逗号空格 -> layout_config
    while cursor < len(block) and block[cursor] in ", \t\r\n":
        cursor += 1
    layout_val, cursor = extract_field(block, cursor)

    # 跳过逗号空格 -> html_template
    while cursor < len(block) and block[cursor] in ", \t\r\n":
        cursor += 1
    html_val, cursor = extract_field(block, cursor)

    # 校验 layout_config JSON
    status = "OK"
    reasons = []
    if layout_val is None:
        status = "FAIL: layout_config is NULL"
    else:
        try:
            obj = json.loads(layout_val)
            if "components" not in obj or not isinstance(obj["components"], list):
                reasons.append("缺少 components 数组")
                status = "WARN"
        except Exception as e:
            status = f"FAIL: JSON parse error: {e}"

    # 校验 html_template 基本结构
    if html_val is None:
        status += " + FAIL html is NULL"
    else:
        if "<!DOCTYPE html>" not in html_val and "<html" not in html_val.lower():
            status += " + WARN html 无框架"
        if "{{ .InspectionNo }}" not in html_val and "{{.InspectionNo}}" not in html_val:
            status += " + WARN html 无 InspectionNo 变量"

    print(f"  [{code}] layout_json_len={len(layout_val or '')}  html_len={len(html_val or '')}  -> {status}")

print("✅ 完成逐个模板校验")
