package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// 登录
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, _ := http.Post("http://localhost:15055/api/v1/auth/login", "application/json", bytes.NewBuffer(loginBody))
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var d struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	json.Unmarshal(body, &d)
	token := d.Data.AccessToken
	fmt.Println("Token OK")

	// 列出供应商
	req, _ := http.NewRequest("GET", "http://localhost:15055/api/v1/purchase/suppliers?page=1&page_size=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = http.DefaultClient.Do(req)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("Suppliers:", string(body))

	// 列出客户
	req, _ = http.NewRequest("GET", "http://localhost:15055/api/v1/logistics/customers?page=1&page_size=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = http.DefaultClient.Do(req)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("Customers:", string(body))

	// 列出物料
	req, _ = http.NewRequest("GET", "http://localhost:15055/api/v1/purchase/materials?page=1&page_size=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = http.DefaultClient.Do(req)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("Materials:", string(body))
}
