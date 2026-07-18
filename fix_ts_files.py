import re

def fix_seed_data():
    filepath = r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\seed-data.ts'
    f = open(filepath, 'r', encoding='utf-8')
    text = f.read()
    f.close()
    
    original = text
    
    # 修复模式1: '中文',中文'  ->  '中文', '中文'
    text = re.sub(r"'([\u4e00-\u9fff]+)',([\u4e00-\u9fff]+)'", r"'\1', '\2'", text)
    
    # 修复模式2: '中文,  ->  '中文',  
    text = re.sub(r"'([\u4e00-\u9fff]+),(\s+)", r"'\1',\2", text)
    
    if text != original:
        f = open(filepath, 'w', encoding='utf-8')
        f.write(text)
        f.close()
        print('Fixed seed-data.ts')
    else:
        print('No changes needed for seed-data.ts')

def fix_video_power_grid():
    filepath = r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\video-power-grid-data.ts'
    f = open(filepath, 'r', encoding='utf-8')
    text = f.read()
    f.close()
    
    original = text
    
    # 类似的修复
    text = re.sub(r"'([\u4e00-\u9fff]+)',([\u4e00-\u9fff]+)'", r"'\1', '\2'", text)
    text = re.sub(r"'([\u4e00-\u9fff]+),(\s+)", r"'\1',\2", text)
    
    if text != original:
        f = open(filepath, 'w', encoding='utf-8')
        f.write(text)
        f.close()
        print('Fixed video-power-grid-data.ts')
    else:
        print('No changes needed for video-power-grid-data.ts')

if __name__ == '__main__':
    fix_seed_data()
    fix_video_power_grid()
