import os
import re
import sys

def build_word_dict(root_dir):
    """从好的文件中建立中文词库"""
    word2_count = {}  # 双字词
    for dirpath, dirnames, filenames in os.walk(root_dir):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts') or fn.endswith('.js'):
                fp = os.path.join(dirpath, fn)
                f = open(fp, 'rb')
                data = f.read()
                f.close()
                # 检查是否是好的文件（不含 \ufffd）
                try:
                    text = data.decode('utf-8')
                except:
                    continue
                if '\ufffd' in text:
                    continue
                # 提取中文字符串
                chinese_parts = re.findall(r'[\u4e00-\u9fff]{2,}', text)
                for phrase in chinese_parts:
                    for i in range(len(phrase)-1):
                        word = phrase[i:i+2]
                        word2_count[word] = word2_count.get(word, 0) + 1
    return word2_count

def fix_chinese_text(text, word2_count):
    """修复文本中的中文错误
    
    当前状态：被破坏的字被替换成了一个错误的字 + '?'
    比如 "计划中?" 应该是 "计划中"
         "进行账?" 应该是 "进行中"
    
    策略：找到 "X?" 模式，其中X是中文字符，尝试用前面的字组成双字词
    """
    result = list(text)
    fixes = 0
    i = 0
    
    while i < len(result):
        # 找模式: 中文字符 + '?'
        if (result[i] == '?' and i > 0 and 
            '\u4e00' <= result[i-1] <= '\u9fff'):
            # 这可能是一个被破坏的字
            # result[i-1] 是算法猜的（可能错了），result[i] 是原来的 ?
            # 我们需要根据前前字和这个位置来猜正确的字
            
            prev_char = result[i-2] if i > 1 else ''
            
            if prev_char and '\u4e00' <= prev_char <= '\u9fff':
                # 找 prev_char + ? 的双字词
                best_char = None
                best_count = 0
                for word, count in word2_count.items():
                    if word[0] == prev_char and count > best_count:
                        best_char = word[1]
                        best_count = count
                
                if best_char and best_count > 3:
                    # 替换 result[i-1]（猜错的字）为正确的字
                    # 并移除 result[i]（多余的 ?）
                    result[i-1] = best_char
                    result[i] = ''  # 标记删除
                    fixes += 1
                    i += 1
                    continue
            
            # 如果猜不出来，就直接去掉 ?
            result[i] = ''
            fixes += 1
        i += 1
    
    return ''.join(result), fixes

def fix_file(filepath, word2_count):
    """修复单个文件"""
    f = open(filepath, 'r', encoding='utf-8')
    text = f.read()
    f.close()
    
    # 检查是否包含 ? 紧跟中文字符的模式
    if not re.search(r'[\u4e00-\u9fff]\?', text):
        return 0
    
    fixed_text, fixes = fix_chinese_text(text, word2_count)
    
    f = open(filepath, 'w', encoding='utf-8')
    f.write(fixed_text)
    f.close()
    
    return fixes

def main():
    root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
    
    print('Building word dictionary...')
    word2_count = build_word_dict(root)
    print(f'Word2 dict size: {len(word2_count)}')
    
    # 找所有包含 "中文?" 模式的文件
    bad_files = []
    for dirpath, dirnames, filenames in os.walk(root):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts'):
                fp = os.path.join(dirpath, fn)
                try:
                    f = open(fp, 'r', encoding='utf-8')
                    text = f.read()
                    f.close()
                    if re.search(r'[\u4e00-\u9fff]\?', text):
                        bad_files.append(fp)
                except:
                    pass
    
    print(f'\nFound {len(bad_files)} files with Chinese+? pattern')
    
    total_fixes = 0
    for fp in bad_files:
        fixes = fix_file(fp, word2_count)
        total_fixes += fixes
        rel_path = os.path.relpath(fp, root)
        print(f'  Fixed {fixes} issues in {rel_path}')
    
    print(f'\nTotal fixes: {total_fixes}')
    
    # 再次检查
    remaining = 0
    for fp in bad_files:
        try:
            f = open(fp, 'r', encoding='utf-8')
            text = f.read()
            f.close()
            remaining += len(list(re.finditer(r'[\u4e00-\u9fff]\?', text)))
        except:
            pass
    print(f'Remaining Chinese+? patterns: {remaining}')

if __name__ == '__main__':
    main()
