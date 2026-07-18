import os
import re
import shutil

current_root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
old_root = r'd:\dev\manufacturing-base-trae\sync-work\manufacturing-base\frontend-vue\src'

def is_bad_file(filepath):
    """检查文件是否被破坏（UTF-8解码失败或包含E? ?? 3F模式）"""
    f = open(filepath, 'rb')
    data = f.read()
    f.close()
    
    # 检查 E? ?? 3F 模式
    pattern = rb'[\xe0-\xef][\x80-\xbf]\x3f'
    if re.search(pattern, data):
        return True
    
    # 尝试UTF-8解码
    try:
        data.decode('utf-8')
        return False
    except:
        return True

def find_bad_files(root):
    """找到所有被破坏的vue文件"""
    bad_files = []
    for dirpath, dirnames, filenames in os.walk(root):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts'):
                fp = os.path.join(dirpath, fn)
                if is_bad_file(fp):
                    rel = os.path.relpath(fp, root)
                    bad_files.append(rel.replace('\\', '/'))
    return bad_files

def main():
    bad_files = find_bad_files(current_root)
    print(f'Found {len(bad_files)} bad files in current')
    
    restored = 0
    skipped = []
    
    for rel in bad_files:
        old_path = os.path.join(old_root, rel)
        current_path = os.path.join(current_root, rel)
        
        if os.path.exists(old_path):
            # 用旧版本覆盖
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
    
    # 再次检查
    remaining_bad = find_bad_files(current_root)
    print(f'\nRemaining bad files: {len(remaining_bad)}')
    for f in remaining_bad:
        print(f'  {f}')

if __name__ == '__main__':
    main()
