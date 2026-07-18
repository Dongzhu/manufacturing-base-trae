package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/model"
)

func paramModelID(c *gin.Context) model.ID {
	return model.NewID(c.Param("id"))
}

func paramModelIDNamed(c *gin.Context, name string) model.ID {
	return model.NewID(c.Param(name))
}

func parseModelIDPtr(v interface{}) *model.ID {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	id := model.NewID(s)
	return &id
}

func modelIDFromUUID(s string) model.ID {
	return model.NewID(s)
}

func modelIDsFromStrings(ss []string) []model.ID {
	out := make([]model.ID, len(ss))
	for i, s := range ss {
		out[i] = model.NewID(s)
	}
	return out
}

// parsePagination 解析分页参数
// 默认 page=1, pageSize=20，最大 pageSize=200
func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 { page = 1 }
	if pageSize < 1 { pageSize = 20 }
	if pageSize > 200 { pageSize = 200 }
	return page, pageSize
}

// contentDisposition 安全地构建 Content-Disposition 头值，避免头注入。
// 对文件名中的双引号、反斜杠和控制字符进行转义/过滤，并使用双引号包裹。
func contentDisposition(disposition, filename string) string {
	// 过滤控制字符（\r、\n 等可用于头注入）
	var sb strings.Builder
	for _, r := range filename {
		if r < 0x20 || r == 0x7f {
			continue
		}
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		default:
			sb.WriteRune(r)
		}
	}
	return disposition + `; filename="` + sb.String() + `"`
}
