import re

files = [
    r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\seed-data.ts',
    r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\video-power-grid-data.ts',
]

for filepath in files:
    with open(filepath, 'r', encoding='utf-8') as f:
        lines = f.readlines()
    
    fixed_lines = []
    fixes = 0
    
    for line in lines:
        original = line
        if 'tags:' in line and "[" not in line and "'" in line:
            match = re.search(r"tags:\s*(.+?),?\s*$", line)
            if match:
                tags_content = match.group(1).strip()
                parts = re.findall(r"'([^']*)'", tags_content)
                if parts and len(parts) >= 1:
                    new_tags = "tags: [" + ", ".join(f"'{p}'" for p in parts) + "],"
                    line = line.replace(match.group(0), new_tags)
                    if line != original:
                        fixes += 1
        fixed_lines.append(line)
    
    with open(filepath, 'w', encoding='utf-8') as f:
        f.writelines(fixed_lines)
    
    print(f'Fixed {fixes} tags in {filepath.split(chr(92))[-1]}')
