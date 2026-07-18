package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	baseURL := "http://localhost:15055"

	// 1. 登录获取 token
	loginBody := strings.NewReader(`{"username":"admin","password":"admin123"}`)
	resp, _ := http.Post(baseURL+"/api/v1/auth/login", "application/json", loginBody)
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	var loginResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	json.Unmarshal(body, &loginResp)
	token := loginResp.Data.AccessToken

	// 2. 测试 contracts 接口
	fmt.Println("测试 GET /api/v1/contracts")
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/contracts", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp2, err := client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp2.Body.Close()

	body2, _ := ioutil.ReadAll(resp2.Body)
	fmt.Printf("状态码: %d\n", resp2.StatusCode)
	fmt.Printf("响应: %s\n", string(body2))
}
