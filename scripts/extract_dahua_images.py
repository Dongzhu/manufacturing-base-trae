import os
import zipfile
from docx import Document
from PIL import Image
import io

docx_path = r'd:\dev\manufacturing-base-trae\docs\00-生产实际参考工序流程和数据结构\大华产线相关记录截图.docx'
output_dir = r'd:\dev\manufacturing-base-trae\docs\00-生产实际参考工序流程和数据结构\extracted_images'

os.makedirs(output_dir, exist_ok=True)

print("="*80)
print("从docx中提取图片")
print("="*80)

# 方法1: 使用python-docx提取
doc = Document(docx_path)

image_list = []
for rel in doc.part.rels.values():
    if "image" in rel.target_ref:
        image_list.append((rel.target_ref, rel.target_part.blob))

# 按文件名排序
image_list.sort(key=lambda x: x[0])

for idx, (img_name, img_blob) in enumerate(image_list, 1):
    # 提取图片
    ext = os.path.splitext(img_name)[1]
    output_path = os.path.join(output_dir, f'screenshot_{idx:02d}{ext}')
    
    with open(output_path, 'wb') as f:
        f.write(img_blob)
    
    # 尝试获取图片尺寸
    try:
        img = Image.open(io.BytesIO(img_blob))
        print(f"图片 {idx}: {img_name} -> {output_path}")
        print(f"  尺寸: {img.size}, 模式: {img.mode}")
    except:
        print(f"图片 {idx}: {img_name} -> {output_path} (已保存)")

print(f"\n共提取 {len(image_list)} 张图片到: {output_dir}")

# 方法2: 直接解压docx作为zip
print("\n" + "="*80)
print("直接解压docx查看word/media目录")
print("="*80)

with zipfile.ZipFile(docx_path, 'r') as z:
    for name in z.namelist():
        if 'media' in name.lower():
            print(f"  {name}")
