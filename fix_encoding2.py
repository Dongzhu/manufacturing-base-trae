import os
import re
import sys

def build_word_dict(root_dir):
    """从好的文件中建立中文词库"""
    word2_count = {}  # 双字词
    word3_count = {}  # 三字词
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
                # 提取中文字符串
                chinese_parts = re.findall(r'[\u4e00-\u9fff]{2,}', text)
                for phrase in chinese_parts:
                    # 双字词
                    for i in range(len(phrase)-1):
                        word = phrase[i:i+2]
                        word2_count[word] = word2_count.get(word, 0) + 1
                    # 三字词
                    for i in range(len(phrase)-2):
                        word = phrase[i:i+3]
                        word3_count[word] = word3_count.get(word, 0) + 1
    return word2_count, word3_count, char_count

def fix_file(filepath, word2_count, word3_count, char_count):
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
    
    # 被破坏的字符表现为 \ufffd? （替换字符 + 问号）
    # 先把 \ufffd? 替换成一个特殊标记 \uFFFE（不会出现在正常文本中）
    # 但首先，我们需要在字节层面处理，因为 \ufffd 可能对应多个被破坏的字节
    
    # 更好的方法：在字节层面处理
    # 找到所有 E? ?? 3F 模式，尝试修复
    result_bytes = bytearray()
    i = 0
    fixes = 0
    
    while i < len(data):
        # 检查是否是 3字节UTF-8的前两字节 + 0x3f
        if (i + 2 < len(data) and 
            0xe0 <= data[i] <= 0xef and 
            0x80 <= data[i+1] <= 0xbf and 
            data[i+2] == 0x3f):
            # 这是一个被破坏的字符
            prefix = bytes([data[i], data[i+1]])
            
            # 先看上下文 - 往前后找完整的中文字符
            # 先把当前已有的result_bytes解码，看最后一个字符
            prev_char = ''
            try:
                prev_text = result_bytes.decode('utf-8')
                if prev_text and '\u4e00' <= prev_text[-1] <= '\u9fff':
                    prev_char = prev_text[-1]
            except:
                pass
            
            # 看后面的字符
            next_char = ''
            j = i + 3
            while j < len(data):
                if 0xe0 <= data[j] <= 0xef and j + 2 < len(data):
                    # 3字节字符
                    try:
                        ch = bytes(data[j:j+3]).decode('utf-8')
                        if '\u4e00' <= ch <= '\u9fff':
                            next_char = ch
                        break
                    except:
                        j += 1
                        continue
                elif data[j] < 0x80:
                    # ASCII字符，跳过
                    j += 1
                    continue
                else:
                    break
            
            guessed_char = None
            best_score = 0
            
            # 策略1: 前一个字 + 被破坏的字 组成双字词
            if prev_char:
                for word, count in word2_count.items():
                    if word[0] == prev_char and count > best_score:
                        # 检查第二个字的UTF-8前两字节是否匹配
                        char2_bytes = word[1].encode('utf-8')
                        if len(char2_bytes) == 3 and char2_bytes[:2] == prefix:
                            guessed_char = word[1]
                            best_score = count
            
            # 策略2: 被破坏的字 + 后一个字 组成双字词
            if next_char:
                for word, count in word2_count.items():
                    if word[1] == next_char and count > best_score * 0.8:  # 稍低权重
                        char1_bytes = word[0].encode('utf-8')
                        if len(char1_bytes) == 3 and char1_bytes[:2] == prefix:
                            guessed_char = word[0]
                            best_score = count * 0.8
            
            # 策略3: 三字词中间的字
            # （暂时不用，先看双字词的效果）
            
            if guessed_char:
                guessed_bytes = guessed_char.encode('utf-8')
                result_bytes.extend(guessed_bytes)
                fixes += 1
            else:
                # 猜不出来，用"中"作为默认（最常见）
                # 或者保留原样？先用一个占位符
                result_bytes.extend(bytes([data[i], data[i+1], 0x80]))  # 随便补一个合法的
                fixes += 0  # 不算修复成功
            
            i += 3  # 跳过这3字节
        else:
            result_bytes.append(data[i])
            i += 1
    
    # 保存修复后的文件
    f = open(filepath, 'wb')
    f.write(bytes(result_bytes))
    f.close()
    
    return fixes

def main():
    root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
    
    print('Building word dictionary...')
    word2_count, word3_count, char_count = build_word_dict(root)
    print(f'Word2 dict size: {len(word2_count)}, Word3 dict size: {len(word3_count)}')
    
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
        fixes = fix_file(fp, word2_count, word3_count, char_count)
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
