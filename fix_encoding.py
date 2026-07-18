import os
import re
import sys

def build_word_dict(root_dir):
    """从好的文件中建立中文词库"""
    word_count = {}
    char_count = {}
    for dirpath, dirnames, filenames in os.walk(root_dir):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts') or fn.endswith('.js'):
                fp = os.path.join(dirpath, fn)
                f = open(fp, 'rb')
                data = f.read()
                f.close()
                # 检查是否被破坏
                pattern = rb'[\xe0-\xef][\x80-\xbf]\x3f'
                if re.search(pattern, data):
                    continue
                try:
                    text = data.decode('utf-8')
                except:
                    continue
                # 统计单字
                for ch in text:
                    if '\u4e00' <= ch <= '\u9fff':
                        char_count[ch] = char_count.get(ch, 0) + 1
                # 统计双字词
                chinese_parts = re.findall(r'[\u4e00-\u9fff]{2,}', text)
                for phrase in chinese_parts:
                    for i in range(len(phrase)-1):
                        word = phrase[i:i+2]
                        word_count[word] = word_count.get(word, 0) + 1
    return word_count, char_count

def fix_file(filepath, word_count, char_count):
    """修复单个文件"""
    f = open(filepath, 'rb')
    data = f.read()
    f.close()
    
    # 先检查是否被破坏
    bad_pattern = rb'([\xe0-\xef][\x80-\xbf])\x3f'
    if not re.search(bad_pattern, data):
        return 0  # 没有被破坏
    
    # 解码文件（用 replace 模式）
    text = data.decode('utf-8', errors='replace')
    
    # 找到所有被破坏的字符（用 \ufffd 表示）
    # 策略：看每个 \ufffd 前后的中文字符，尝试组成双字词
    result = list(text)
    fixes = 0
    i = 0
    while i < len(result):
        if result[i] == '\ufffd':
            # 尝试根据前一个字符猜测
            prev_char = result[i-1] if i > 0 else ''
            next_char = result[i+1] if i < len(result)-1 else ''
            
            guessed = None
            
            # 优先用前一个字符组成双字词
            if prev_char and '\u4e00' <= prev_char <= '\u9fff':
                best_word = None
                best_count = 0
                for word, count in word_count.items():
                    if word[0] == prev_char and count > best_count:
                        best_word = word
                        best_count = count
                if best_word and best_count > 5:  # 至少出现5次才可信
                    guessed = best_word[1]
            
            # 如果前面不行，试试后面
            if not guessed and next_char and '\u4e00' <= next_char <= '\u9fff':
                best_word = None
                best_count = 0
                for word, count in word_count.items():
                    if word[1] == next_char and count > best_count:
                        best_word = word
                        best_count = count
                if best_word and best_count > 5:
                    guessed = best_word[0]
            
            if guessed:
                result[i] = guessed
                fixes += 1
        
        i += 1
    
    # 重新编码保存
    fixed_text = ''.join(result)
    fixed_data = fixed_text.encode('utf-8')
    
    f = open(filepath, 'wb')
    f.write(fixed_data)
    f.close()
    
    return fixes

def main():
    root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
    
    print('Building word dictionary...')
    word_count, char_count = build_word_dict(root)
    print(f'Word dict size: {len(word_count)}, char dict size: {len(char_count)}')
    
    # 找所有被破坏的文件
    bad_files = []
    for dirpath, dirnames, filenames in os.walk(root):
        for fn in filenames:
            if fn.endswith('.vue') or fn.endswith('.ts'):
                fp = os.path.join(dirpath, fn)
                f = open(fp, 'rb')
                data = f.read()
                f.close()
                pattern = rb'[\xe0-\xef][\x80-\xbf]\x3f'
                if re.search(pattern, data):
                    bad_files.append(fp)
    
    print(f'\nFound {len(bad_files)} bad files')
    
    total_fixes = 0
    for fp in bad_files:
        fixes = fix_file(fp, word_count, char_count)
        total_fixes += fixes
        rel_path = os.path.relpath(fp, root)
        print(f'  Fixed {fixes} chars in {rel_path}')
    
    print(f'\nTotal fixes: {total_fixes}')
    
    # 再次检查还有多少被破坏的
    remaining = 0
    for fp in bad_files:
        f = open(fp, 'rb')
        data = f.read()
        f.close()
        pattern = rb'[\xe0-\xef][\x80-\xbf]\x3f'
        remaining += len(list(re.finditer(pattern, data)))
    print(f'Remaining bad patterns: {remaining}')

if __name__ == '__main__':
    main()
