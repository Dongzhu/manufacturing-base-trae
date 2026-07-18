import os
import re

def fix_file(filepath):
    """修复单个文件中的字符串问题"""
    f = open(filepath, 'r', encoding='utf-8')
    text = f.read()
    f.close()
    
    original = text
    fixes = 0
    
    # 模式1: '中文,  ->  '中文',
    # 单引号开头的中文字符串，后面直接跟逗号，缺少结束单引号
    text = re.sub(r"'([\u4e00-\u9fff]+),", r"'\1',", text)
    
    # 模式2: '中文 }  ->  '中文' }
    text = re.sub(r"'([\u4e00-\u9fff]+)\s*\}", r"'\1' }", text)
    
    # 模式3: '中文 ]  ->  '中文' ]
    text = re.sub(r"'([\u4e00-\u9fff]+)\s*\]", r"'\1' ]", text)
    
    # 模式4: '中文$  ->  '中文' （行尾）
    text = re.sub(r"'([\u4e00-\u9fff]+)$", r"'\1'", text, flags=re.MULTILINE)
    
    # 模式5: '中文\n  ->  '中文'\n
    text = re.sub(r"'([\u4e00-\u9fff]+)\n", r"'\1'\n", text)
    
    # 模式6: 双引号情况
    text = re.sub(r'"([\u4e00-\u9fff]+),', r'"\1",', text)
    
    fixes = len(re.findall(r"'([\u4e00-\u9fff]+),", original))
    
    if text != original:
        f = open(filepath, 'w', encoding='utf-8')
        f.write(text)
        f.close()
    
    return fixes

def main():
    root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
    
    # 找所有vue/ts文件
    bad_files = []
    for dirpath, dirnames, filenames in os.walk(root):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts'):
                fp = os.path.join(dirpath, fn)
                try:
                    f = open(fp, 'r', encoding='utf-8')
                    text = f.read()
                    f.close()
                    # 检查是否有 '中文, 模式
                    if re.search(r"'[\u4e00-\u9fff]+,", text):
                        bad_files.append(fp)
                except:
                    pass
    
    print(f'Found {len(bad_files)} files to fix')
    
    total_fixes = 0
    for fp in bad_files:
        fixes = fix_file(fp)
        total_fixes += fixes
        rel_path = os.path.relpath(fp, root)
        print(f'  Fixed {fixes} issues in {rel_path}')
    
    print(f'\nTotal fixes: {total_fixes}')

if __name__ == '__main__':
    main()
