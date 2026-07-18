-- 质检报告 PDF 下载地址
ALTER TABLE quality_inspections
  ADD COLUMN pdf_report_url TEXT NULL AFTER report_url;
