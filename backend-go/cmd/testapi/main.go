package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	baseURL := "http://localhost:15055/api/v1/field"

	modules := []string{"delivery-receipts", "installations", "acceptances", "assets"}

	for _, module := range modules {
		url := fmt.Sprintf("%s/%s?page=1&page_size=10", baseURL, module)
		resp, err := http.Get(url)
		if err != nil {
			fmt.Printf("%s: 请求失败 %v\n", module, err)
			continue
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("\n=== %s (状态: %d) ===\n", module, resp.StatusCode)
		if len(body) > 500 {
			fmt.Printf("%s...\n", body[:500])
		} else {
			fmt.Printf("%s\n", body)
		}
	}
}