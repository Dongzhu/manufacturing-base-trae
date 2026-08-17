package handler

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
)

// SalesOverviewHandler — 阶段 2 设计系统样板页使用的销售总览看板聚合端点
// 与 backend-csharp 同 schema。后续阶段替换为真实数据源。
type SalesOverviewHandler struct{}

func NewSalesOverviewHandler() *SalesOverviewHandler { return &SalesOverviewHandler{} }

type soKpi struct {
	Label      string  `json:"label"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
	Trend      float64 `json:"trend"`
	TrendLabel string  `json:"trendLabel"`
	Icon       string  `json:"icon"`
	Variant    string  `json:"variant"`
}
type soTrendPoint struct {
	X string  `json:"x"`
	Y float64 `json:"y"`
}
type soDist struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type soTop struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type soTodo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Type     string `json:"type"`
	Priority string `json:"priority"`
	DueAt    string `json:"dueAt"`
}
type soResponse struct {
	Period              string        `json:"period"`
	Kpis                []soKpi       `json:"kpis"`
	Trend               []soTrendPoint `json:"trend"`
	CustomerDistribution []soDist     `json:"customerDistribution"`
	OrderStatus         []soDist      `json:"orderStatus"`
	TopProducts         []soTop       `json:"topProducts"`
	Todos               []soTodo      `json:"todos"`
	GeneratedAt         time.Time     `json:"generatedAt"`
}

func (h *SalesOverviewHandler) Get(c *gin.Context) {
	period := c.DefaultQuery("period", "month")
	period = normalizePeriod(period)
	bucketCount, labelFn := bucketConfig(period)

	rnd := rand.New(rand.NewSource(time.Now().UTC().UnixNano() ^ int64(hashPeriod(period))))

	trend := make([]soTrendPoint, 0, bucketCount)
	prev := baseValue(period)
	for i := 0; i < bucketCount; i++ {
		factor := 1.0 + float64(i)*0.04 + (rnd.Float64()-0.5)*0.08
		prev = max(1000.0, prev*factor)
		trend = append(trend, soTrendPoint{X: labelFn(i, bucketCount), Y: round0(prev)})
	}

	total := 0.0
	for _, p := range trend {
		total += p.Y
	}

	kpis := []soKpi{
		{Label: "销售额", Value: round0(total), Unit: "¥", Trend: 12.4, TrendLabel: "较上期", Icon: "Money", Variant: "brand"},
		{Label: "订单数", Value: float64(int(total / 9800)), Unit: "单", Trend: 8.1, TrendLabel: "较上期", Icon: "Tickets", Variant: "cool"},
		{Label: "客户数", Value: 186, Unit: "位", Trend: 4.2, TrendLabel: "较上期", Icon: "UserFilled", Variant: "warm"},
		{Label: "回款率", Value: 78.6, Unit: "%", Trend: -1.8, TrendLabel: "较上期", Icon: "CreditCard", Variant: "muted"},
	}

	customerDist := []soDist{
		{Label: "战略客户", Value: round0(total * 0.42)},
		{Label: "重点客户", Value: round0(total * 0.27)},
		{Label: "普通客户", Value: round0(total * 0.18)},
		{Label: "新客户", Value: round0(total * 0.13)},
	}

	orderStatus := []soDist{
		{Label: "已完成", Value: 124},
		{Label: "进行中", Value: 86},
		{Label: "待审批", Value: 32},
		{Label: "已取消", Value: 12},
		{Label: "已退款", Value: 6},
	}

	topProducts := make([]soTop, 8)
	for i := 0; i < 8; i++ {
		topProducts[i] = soTop{
			Label: string(rune('A'+i)) + "-商品",
			Value: round0((rnd.Float64()*0.9 + 0.1) * 280000),
		}
	}
	// sort desc
	for i := 0; i < len(topProducts); i++ {
		for j := i + 1; j < len(topProducts); j++ {
			if topProducts[j].Value > topProducts[i].Value {
				topProducts[i], topProducts[j] = topProducts[j], topProducts[i]
			}
		}
	}

	todos := []soTodo{
		{ID: "t1", Title: "审批 SO-202608-0124 销售订单", Type: "order", Priority: "high", DueAt: "今日 18:00"},
		{ID: "t2", Title: "复核 RT-202608-0091 退货申请", Type: "return", Priority: "high", DueAt: "今日 17:30"},
		{ID: "t3", Title: "开具 INV-202608-0332 发票", Type: "invoice", Priority: "normal", DueAt: "明日 10:00"},
		{ID: "t4", Title: "跟进客户 ACME 季度对账", Type: "settlement", Priority: "normal", DueAt: "周三 12:00"},
		{ID: "t5", Title: "回访 Top10 客户满意度", Type: "crm", Priority: "low", DueAt: "本周内"},
	}

	response.OK(c, soResponse{
		Period:              period,
		Kpis:                kpis,
		Trend:               trend,
		CustomerDistribution: customerDist,
		OrderStatus:         orderStatus,
		TopProducts:         topProducts,
		Todos:               todos,
		GeneratedAt:         time.Now().UTC(),
	})
	_ = http.StatusOK
}

func normalizePeriod(p string) string {
	switch p {
	case "day", "week", "month", "quarter", "year":
		return p
	}
	return "month"
}

func hashPeriod(p string) int {
	switch p {
	case "day":
		return 17
	case "week":
		return 31
	case "month":
		return 53
	case "quarter":
		return 71
	}
	return 97
}

func baseValue(p string) float64 {
	switch p {
	case "day":
		return 32000
	case "week":
		return 220000
	case "month":
		return 880000
	case "quarter":
		return 2640000
	}
	return 10560000
}

func bucketConfig(p string) (int, func(int, int) string) {
	switch p {
	case "day":
		return 24, func(i, _ int) string { return pad2(i) + ":00" }
	case "week":
		return 7, func(i, _ int) string {
			return []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}[i%7]
		}
	case "month":
		return 30, func(i, _ int) string { return pad2(i+1) + "日" }
	case "quarter":
		return 13, func(i, _ int) string { return "W" + pad2(i+1) }
	}
	return 12, func(i, _ int) string { return pad2(i+1) + "月" }
}

func round0(v float64) float64 {
	return float64(int64(v + 0.5))
}

func pad2(i int) string {
	if i < 10 {
		return "0" + itoa(i)
	}
	return itoa(i)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	b := make([]byte, 0, 8)
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}