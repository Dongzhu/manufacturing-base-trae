import sys
import os

# 尝试解析docx文档
try:
    from docx import Document
    docx_path = r'd:\dev\manufacturing-base-trae\docs\00-生产实际参考工序流程和数据结构\大华产线相关记录截图.docx'
    
    print("="*80)
    print("解析大华产线相关记录截图.docx")
    print("="*80)
    
    doc = Document(docx_path)
    
    print("\n--- 文档段落内容 ---")
    for i, para in enumerate(doc.paragraphs):
        if para.text.strip():
            print(f"段落 {i+1}: {para.text}")
    
    print("\n--- 文档表格内容 ---")
    for table_idx, table in enumerate(doc.tables):
        print(f"\n表格 {table_idx+1}:")
        for row_idx, row in enumerate(table.rows):
            row_data = [cell.text.strip() for cell in row.cells]
            print(f"  行 {row_idx+1}: {row_data}")
    
    print("\n--- 文档中的图片信息 ---")
    image_count = 0
    for rel in doc.part.rels.values():
        if "image" in rel.target_ref:
            image_count += 1
            print(f"  图片 {image_count}: {rel.target_ref}")
            
except Exception as e:
    print(f"解析docx时出错: {e}")
    import traceback
    traceback.print_exc()

# 尝试解析pdf文档
print("\n" + "="*80)
print("解析大华产线相关记录截图.pdf (使用pdfplumber)")
print("="*80)

try:
    import pdfplumber
    pdf_path = r'd:\dev\manufacturing-base-trae\docs\00-生产实际参考工序流程和数据结构\大华产线相关记录截图.pdf'
    
    with pdfplumber.open(pdf_path) as pdf:
        print(f"\nPDF页数: {len(pdf.pages)}")
        
        for page_num, page in enumerate(pdf.pages):
            print(f"\n{'='*60}")
            print(f"第 {page_num+1} 页")
            print(f"{'='*60}")
            
            text = page.extract_text()
            if text:
                print(text)
            else:
                print("(该页主要为图片，尝试提取表格...)")
            
            tables = page.extract_tables()
            if tables:
                print(f"\n发现 {len(tables)} 个表格:")
                for t_idx, table in enumerate(tables):
                    print(f"\n表格 {t_idx+1}:")
                    for row_idx, row in enumerate(table):
                        if row:
                            cleaned_row = [str(cell).strip() if cell else "" for cell in row]
                            print(f"  行 {row_idx+1}: {cleaned_row}")
                            
except Exception as e:
    print(f"解析pdf时出错: {e}")
    import traceback
    traceback.print_exc()
