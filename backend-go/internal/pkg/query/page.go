package query

type Page struct {
	Page          int
	PageSize      int
	Search        string
	Keyword       string
	Status        string
	Type          string
	Direction     string // 发票方向等业务维度过滤（sales/purchase）
	ProjectID     string
	ProjectCode   string
	BatchID       string
	CorrelationID string
	// Exact 启用精确匹配；为 false 时使用模糊（LIKE %q%）
	Exact bool
	// SearchField 限定搜索字段（如 "code"、"name"、"contract_no"），为空时跨字段搜索
	SearchField string
}

type Result[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func NormalizePage(q *Page) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
}
