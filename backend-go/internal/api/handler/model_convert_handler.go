package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/config"
	"go.uber.org/zap"
)

// ModelConvertHandler 模型格式转换处理器
type ModelConvertHandler struct {
	config *config.Config
	logger *zap.Logger
}

// NewModelConvertHandler 创建模型转换处理器
func NewModelConvertHandler(cfg *config.Config, logger *zap.Logger) *ModelConvertHandler {
	return &ModelConvertHandler{
		config: cfg,
		logger: logger,
	}
}

// ConvertRequest 转换请求参数
type ConvertRequest struct {
	TargetFormat   string  `form:"targetFormat" binding:"required"`
	Scale          float64 `form:"scale"`
	AxisConversion bool    `form:"axisConversion"`
}

// ConvertResponse 转换响应
type ConvertResponse struct {
	URL          string `json:"url"`
	Format       string `json:"format"`
	OriginalSize int64  `json:"originalSize"`
	ConvertedSize int64 `json:"convertedSize"`
}

// Convert 模型格式转换接口
// POST /api/v1/models/convert
// 支持 U3D、STEP、IGES 等格式转换为 glTF/GLB
func (h *ModelConvertHandler) Convert(c *gin.Context) {
	// 解析表单参数
	var req ConvertRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数错误: "+err.Error())
		return
	}

	// 验证目标格式
	targetFormat := strings.ToLower(req.TargetFormat)
	if targetFormat != "gltf" && targetFormat != "glb" {
		response.Error(c, http.StatusBadRequest, 400, "不支持的目标格式，仅支持 glTF/GLB")
		return
	}

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "未找到上传文件")
		return
	}
	defer file.Close()

	// 验证文件大小
	if header.Size > 500*1024*1024 { // 500MB
		response.Error(c, http.StatusRequestEntityTooLarge, 413, "文件过大，最大支持 500MB")
		return
	}

	// 获取原始文件扩展名
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		response.Error(c, http.StatusBadRequest, 400, "无法识别文件格式")
		return
	}

	// 支持的源格式
	supportedFormats := map[string]bool{
		".u3d":  true,
		".step": true,
		".stp":  true,
		".iges": true,
		".igs":  true,
	}

	if !supportedFormats[ext] {
		response.Error(c, http.StatusBadRequest, 400, fmt.Sprintf("不支持的源格式: %s", ext))
		return
	}

	// 创建临时目录
	tempDir := filepath.Join(h.config.StoragePath, "temp", "convert")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		h.logger.Error("创建临时目录失败", zap.Error(err))
		response.Error(c, http.StatusInternalServerError, 500, "服务器内部错误")
		return
	}

	// 保存上传的文件
	inputPath := filepath.Join(tempDir, fmt.Sprintf("input_%d%s", time.Now().UnixNano(), ext))
	if err := saveUploadedFile(file, inputPath); err != nil {
		h.logger.Error("保存上传文件失败", zap.Error(err))
		response.Error(c, http.StatusInternalServerError, 500, "保存文件失败")
		return
	}
	defer os.Remove(inputPath)

	// 执行转换
	outputPath := filepath.Join(tempDir, fmt.Sprintf("output_%d.%s", time.Now().UnixNano(), targetFormat))
	if err := h.convertModel(inputPath, outputPath, targetFormat, req.Scale, req.AxisConversion); err != nil {
		h.logger.Error("模型转换失败", zap.Error(err), zap.String("input", inputPath))
		response.Error(c, http.StatusInternalServerError, 500, "模型转换失败: "+err.Error())
		return
	}
	defer os.Remove(outputPath)

	// 读取转换后的文件
	outputFile, err := os.Open(outputPath)
	if err != nil {
		h.logger.Error("打开转换后文件失败", zap.Error(err))
		response.Error(c, http.StatusInternalServerError, 500, "读取转换结果失败")
		return
	}
	defer outputFile.Close()

	// 获取文件信息
	outputStat, err := outputFile.Stat()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取文件信息失败")
		return
	}

	// 保存转换后的文件到永久存储
	permanentPath := filepath.Join(h.config.StoragePath, "converted", fmt.Sprintf("%d.%s", time.Now().UnixNano(), targetFormat))
	if err := os.MkdirAll(filepath.Dir(permanentPath), 0755); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "创建存储目录失败")
		return
	}

	dstFile, err := openFile(permanentPath)
	if err != nil {
		h.logger.Error("创建永久存储文件失败", zap.Error(err), zap.String("path", permanentPath))
		response.Error(c, http.StatusInternalServerError, 500, "保存转换结果失败")
		return
	}
	defer dstFile.Close()
	if _, err := io.Copy(dstFile, outputFile); err != nil {
		h.logger.Error("写入转换结果失败", zap.Error(err))
		response.Error(c, http.StatusInternalServerError, 500, "保存转换结果失败")
		return
	}

	// 生成访问 URL
	fileID := filepath.Base(permanentPath)
	url := fmt.Sprintf("/api/v1/files/converted/%s", fileID)

	response.OK(c, ConvertResponse{
		URL:           url,
		Format:        targetFormat,
		OriginalSize:  header.Size,
		ConvertedSize: outputStat.Size(),
	})
}

// saveUploadedFile 保存上传的文件
func saveUploadedFile(src io.Reader, dst string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}

// openFile 打开或创建文件，失败时返回 error 而非 panic
func openFile(path string) (*os.File, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败 %s: %w", path, err)
	}
	return f, nil
}

// convertModel 执行模型转换
// 当前实现：调用外部转换工具（如 Assimp）
// 未来计划：集成 Aspose.CAD 或使用 WASM 版本的转换器
func (h *ModelConvertHandler) convertModel(inputPath, outputPath, targetFormat string, scale float64, axisConversion bool) error {
	// 检查是否配置了外部转换工具
	converterPath := h.config.ModelConverterPath
	if converterPath == "" {
		// 如果没有配置，返回友好的错误提示
		return fmt.Errorf("未配置模型转换工具，请在配置文件中设置 MODEL_CONVERTER_PATH 环境变量，或安装 Aspose.CAD")
	}

	// 构建转换命令
	// 这里以 Assimp 为例，实际使用时根据具体工具调整
	args := []string{
		"convert",
		inputPath,
		outputPath,
		"--format=" + targetFormat,
	}

	if scale != 1.0 && scale > 0 {
		args = append(args, "--scale="+strconv.FormatFloat(scale, 'f', 4, 64))
	}

	if axisConversion {
		args = append(args, "--axis-conversion")
	}

	// TODO: 实际执行外部命令
	// cmd := exec.Command(converterPath, args...)
	// if err := cmd.Run(); err != nil {
	// 	return fmt.Errorf("执行转换命令失败: %w", err)
	// }

	// 外部命令执行尚未启用，返回友好提示
	return fmt.Errorf("模型转换服务暂不可用：外部转换工具（Assimp/Aspose.CAD）尚未接入，请联系系统管理员完成配置后再试")
}

// DownloadConverted 下载转换后的文件
// GET /api/v1/files/converted/:fileId
func (h *ModelConvertHandler) DownloadConverted(c *gin.Context) {
	fileID := c.Param("fileId")
	if fileID == "" {
		response.Error(c, http.StatusBadRequest, 400, "文件 ID 不能为空")
		return
	}

	// 安全检查：防止路径遍历
	if strings.Contains(fileID, "..") || strings.Contains(fileID, "/") || strings.Contains(fileID, "\\") {
		response.Error(c, http.StatusBadRequest, 400, "无效的文件 ID")
		return
	}

	filePath := filepath.Join(h.config.StoragePath, "converted", fileID)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		response.Error(c, http.StatusNotFound, 404, "文件不存在")
		return
	}

	c.File(filePath)
}
