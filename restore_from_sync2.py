import os
import re
import shutil

current_root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
old_root = r'd:\dev\manufacturing-base-trae\sync-work\manufacturing-base\frontend-vue\src'

def find_files_to_restore(root):
    """找到所有包含 '中文?' 模式的文件（说明中文被破坏过）"""
    bad_files = []
    for dirpath, dirnames, filenames in os.walk(root):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts'):
                fp = os.path.join(dirpath, fn)
                try:
                    f = open(fp, 'r', encoding='utf-8')
                    text = f.read()
                    f.close()
                    # 检查是否包含 \ufffd 或者 "中文?" 模式
                    if '\ufffd' in text or re.search(r'[\u4e00-\u9fff]\?[\'"]', text):
                        rel = os.path.relpath(fp, root)
                        bad_files.append(rel.replace('\\', '/'))
                except:
                    rel = os.path.relpath(fp, root)
                    bad_files.append(rel.replace('\\', '/'))
    return bad_files

def main():
    bad_files = find_files_to_restore(current_root)
    print(f'Found {len(bad_files)} files to restore')
    
    restored = 0
    skipped = []
    
    for rel in bad_files:
        old_path = os.path.join(old_root, rel)
        current_path = os.path.join(current_root, rel)
        
        if os.path.exists(old_path):
            shutil.copy2(old_path, current_path)
            print(f'  Restored: {rel}')
            restored += 1
        else:
            skipped.append(rel)
            print(f'  No old version: {rel}')
    
    print(f'\nRestored: {restored}')
    print(f'Skipped (no old version): {len(skipped)}')
    for s in skipped:
        print(f'  {s}')

if __name__ == '__main__':
    main()
