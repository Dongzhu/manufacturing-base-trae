import re

filepath = r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\seed-data.ts'

with open(filepath, 'r', encoding='utf-8') as f:
    lines = f.readlines()

fixed_lines = []
fixes = 0

for line in lines:
    original = line
    # 匹配 tags: 'xxx',yyy,zzz'  这种模式
    # 应该是 tags: ['xxx', 'yyy', 'zzz'],
    if 'tags:' in line and "[" not in line and "'" in line:
        # 提取 tags: 后面的内容
        match = re.search(r"tags:\s*(.+?),?\s*$", line)
        if match:
            tags_content = match.group(1).strip()
            # 把所有单引号中的内容提取出来
            parts = re.findall(r"'([^']*)'", tags_content)
            if parts and len(parts) >= 1:
                # 重新格式化为数组
                new_tags = "tags: [" + ", ".join(f"'{p}'" for p in parts) + "],"
                line = line.replace(match.group(0), new_tags)
                if line != original:
                    fixes += 1
    fixed_lines.append(line)

with open(filepath, 'w', encoding='utf-8') as f:
    f.writelines(fixed_lines)

print(f'Fixed {fixes} tags in seed-data.ts')
