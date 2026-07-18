package report

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
)

type BatchReportItem struct {
	ID           model.ID `json:"id"`
	InspectionNo string    `json:"inspection_no"`
	ReportURL    string    `json:"report_url,omitempty"`
	PDFReportURL string    `json:"pdf_report_url,omitempty"`
	Error        string    `json:"error,omitempty"`
}

type BatchReportResult struct {
	Total   int               `json:"total"`
	Success int               `json:"success"`
	Failed  int               `json:"failed"`
	Items   []BatchReportItem `json:"items"`
}

func (s *Service) BatchGenerateQualityReports(ctx context.Context, ids []model.ID, userID model.ID) (*BatchReportResult, error) {
	result := &BatchReportResult{Total: len(ids), Items: make([]BatchReportItem, 0, len(ids))}
	for _, id := range ids {
		item := BatchReportItem{ID: id}
		insp, err := s.quality.GetInspection(ctx, id, query.Scope{})
		if err != nil {
			item.Error = err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}
		item.InspectionNo = insp.InspectionNo
		if insp.Result == "pending" {
			item.Error = "待检状态不可生成报告"
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}
		gen, err := s.GenerateQualityReport(ctx, id, userID)
		if err != nil {
			item.Error = err.Error()
			result.Failed++
		} else {
			item.ReportURL = gen.ReportURL
			item.PDFReportURL = gen.PDFReportURL
			result.Success++
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func (s *Service) BatchExportQualityReportsZip(ctx context.Context, ids []model.ID, userID model.ID) ([]byte, string, error) {
	if s.document == nil {
		return nil, "", fmt.Errorf("文档服务不可用")
	}
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	added := 0

	for _, id := range ids {
		insp, err := s.quality.GetInspection(ctx, id, query.Scope{})
		if err != nil || insp.Result == "pending" {
			continue
		}
		fileName, content, err := s.loadReportBytes(ctx, insp, userID)
		if err != nil || len(content) == 0 {
			continue
		}
		if err := writeZipEntry(zw, fileName, content); err != nil {
			continue
		}
		added++
	}
	if err := zw.Close(); err != nil {
		return nil, "", err
	}
	if added == 0 {
		return nil, "", fmt.Errorf("没有可导出的报告（请确认已提交检验且非待检）")
	}
	name := fmt.Sprintf("质检报告_%s.zip", time.Now().Format("20060102_150405"))
	return buf.Bytes(), name, nil
}

func (s *Service) loadReportBytes(ctx context.Context, insp *model.QualityInspection, userID model.ID) (string, []byte, error) {
	if insp.IsReportGenerated {
		if insp.PDFReportURL != "" {
			if data, err := s.readReportByURL(ctx, insp.PDFReportURL); err == nil && len(data) > 0 {
				return fmt.Sprintf("%s-report.pdf", insp.InspectionNo), data, nil
			}
		}
		if insp.ReportURL != "" {
			if data, err := s.readReportByURL(ctx, insp.ReportURL); err == nil && len(data) > 0 {
				return fmt.Sprintf("%s-report.html", insp.InspectionNo), data, nil
			}
		}
	}
	gen, err := s.GenerateQualityReport(ctx, insp.ID, userID)
	if err != nil {
		return "", nil, err
	}
	if gen.PDFFileID != nil {
		if data, err := s.readReportFile(ctx, *gen.PDFFileID); err == nil {
			return fmt.Sprintf("%s-report.pdf", insp.InspectionNo), data, nil
		}
	}
	data, err := s.readReportFile(ctx, gen.FileID)
	return fmt.Sprintf("%s-report.html", insp.InspectionNo), data, err
}

func (s *Service) readReportByURL(ctx context.Context, url string) ([]byte, error) {
	idStr := strings.TrimPrefix(url, "/api/v1/files/")
	idStr = strings.TrimSuffix(idStr, "/download")
	id := model.ID(idStr)
	return s.readReportFile(ctx, id)
}

func (s *Service) readReportFile(ctx context.Context, id model.ID) ([]byte, error) {
	_, rc, err := s.document.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func writeZipEntry(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, bytes.NewReader(data))
	return err
}
