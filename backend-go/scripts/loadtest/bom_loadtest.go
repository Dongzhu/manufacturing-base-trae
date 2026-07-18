//go:build ignore

// 50 并发 BOM 三级管理接口压测脚本
//
// 用法：
//   go run scripts/loadtest/bom_loadtest.go
//   go run scripts/loadtest/bom_loadtest.go -url=http://localhost:15055 -token=xxx -concurrent=50 -total=5000
//
// 验收：P95 响应时间 < 2 秒
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type loadTestResult struct {
	Total        int           `json:"total"`
	Success      int           `json:"success"`
	Failed       int           `json:"failed"`
	Concurrent   int           `json:"concurrent"`
	Duration     time.Duration `json:"duration_ms"`
	P50          int64         `json:"p50_ms"`
	P95          int64         `json:"p95_ms"`
	P99          int64         `json:"p99_ms"`
	MaxLatency   int64         `json:"max_ms"`
	MinLatency   int64         `json:"min_ms"`
	ErrorRate    float64       `json:"error_rate"`
	ThresholdP95 int64         `json:"threshold_p95_ms"`
	Pass         bool          `json:"pass"`
}

func main() {
	var (
		baseURL    = flag.String("url", "http://localhost:15055", "API base URL")
		token      = flag.String("token", "", "Bearer token (空则尝试匿名访问)")
		concurrent = flag.Int("concurrent", 50, "并发数")
		total      = flag.Int("total", 5000, "总请求数")
		threshold  = flag.Int64("threshold-p95", 2000, "P95 阈值（毫秒），超过则 fail")
		endpoint   = flag.String("path", "/api/v1/bom-scope/list?scope=product", "压测端点")
	)
	flag.Parse()

	if *token == "" {
		*token = os.Getenv("BOM_TOKEN")
	}

	fmt.Printf("===== BOM V3.1 压测 =====\n")
	fmt.Printf("URL         : %s%s\n", *baseURL, *endpoint)
	fmt.Printf("并发        : %d\n", *concurrent)
	fmt.Printf("总请求      : %d\n", *total)
	fmt.Printf("P95 阈值    : %d ms\n", *threshold)
	fmt.Printf("Token       : %s\n", maskToken(*token))
	fmt.Println("========================")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		latencies = make([]int64, 0, *total)
		success  int64
		failed   int64
	)

	start := time.Now()
	sem := make(chan struct{}, *concurrent)

	for i := 0; i < *total; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int) {
			defer wg.Done()
			defer func() { <-sem }()

			reqStart := time.Now()
			req, err := http.NewRequest("GET", *baseURL+*endpoint, nil)
			if err != nil {
				atomic.AddInt64(&failed, 1)
				return
			}
			if *token != "" {
				req.Header.Set("Authorization", "Bearer "+*token)
			}
			resp, err := client.Do(req)
			latency := time.Since(reqStart).Milliseconds()
			if err != nil {
				atomic.AddInt64(&failed, 1)
				mu.Lock()
				latencies = append(latencies, latency)
				mu.Unlock()
				return
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body)
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				atomic.AddInt64(&success, 1)
			} else {
				atomic.AddInt64(&failed, 1)
			}
			mu.Lock()
			latencies = append(latencies, latency)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	totalDuration := time.Since(start)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p50 := percentile(latencies, 0.50)
	p95 := percentile(latencies, 0.95)
	p99 := percentile(latencies, 0.99)

	pass := p95 <= *threshold
	result := loadTestResult{
		Total:        *total,
		Success:      int(success),
		Failed:       int(failed),
		Concurrent:   *concurrent,
		Duration:     totalDuration,
		P50:          p50,
		P95:          p95,
		P99:          p99,
		MinLatency:   latencies[0],
		MaxLatency:   latencies[len(latencies)-1],
		ErrorRate:    float64(failed) / float64(*total),
		ThresholdP95: *threshold,
		Pass:         pass,
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println("\n===== 压测结果 =====")
	fmt.Println(string(out))
	if !pass {
		fmt.Printf("\n❌ P95=%dms 超过阈值 %dms\n", p95, *threshold)
		os.Exit(1)
	}
	fmt.Printf("\n✅ P95=%dms 在阈值内 (<= %dms)\n", p95, *threshold)
}

func percentile(sorted []int64, p float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}

func maskToken(t string) string {
	if len(t) < 8 {
		return "***"
	}
	return t[:4] + "..." + t[len(t)-4:]
}

// 引入 bytes 保持 import 一致
var _ = bytes.NewReader
