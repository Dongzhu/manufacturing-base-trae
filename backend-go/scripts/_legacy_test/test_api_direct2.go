// 模拟 V4 调用（修复 custom_fields 问题后测试）
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// 1. 登录
	loginBody := `{"username":"admin","password":"admin123"}`
	resp, _ := http.Post("http://localhost:15055/api/v1/auth/login", "application/json", bytes.NewBufferString(loginBody))
	body, _ := io.ReadAll(resp.Body)
	var loginResult map[string]interface{}
	json.Unmarshal(body, &loginResult)
	data := loginResult["data"].(map[string]interface{})
	token := data["access_token"].(string)
	fmt.Println("Token:", token[:30])

	tests := []struct {
		name     string
		customF  interface{}
	}{
		{"null (as Go nil)", nil},
		{"empty object {}", map[string]interface{}{}},
		{"real object", map[string]interface{}{"a": 1}},
	}
	for _, t := range tests {
		customJSON, _ := json.Marshal(t.customF)
		model3dJSON, _ := json.Marshal(nil)

		payload := map[string]interface{}{
			"product_id": "PROD-001",
			"version":    "4.2.test.161838048",
			"is_active":  true,
			"items": []map[string]interface{}{
				{
					"material_id":   "MAT-010",
					"quantity":      2,
					"unit":          "KG",
					"level":         1,
					"is_key_part":   true,
					"item_type":     "part",
					"make_or_buy":   "buy",
					"model_3d":      json.RawMessage(model3dJSON),
					"custom_fields": json.RawMessage(customJSON),
				},
			},
			"subsystems": []map[string]interface{}{},
		}
		payloadJSON, _ := json.Marshal(payload)
		fmt.Printf("\n=== Test: %s ===\n", t.name)

		req, _ := http.NewRequest("PUT", "http://localhost:15055/api/v1/production/boms/6e01c793-e906-44d3-8fe0-c4b509879fb8", bytes.NewBuffer(payloadJSON))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Status: %d\n", resp.StatusCode)
		var result map[string]interface{}
		json.Unmarshal(body, &result)
		if msg, ok := result["message"]; ok {
			fmt.Printf("Message: %s\n", msg)
		} else if data, ok := result["data"]; ok {
			fmt.Printf("OK: data keys = %v\n", getKeys(data))
		}
		resp.Body.Close()
	}
}

func getKeys(v interface{}) []string {
	m, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
