package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	} `json:"data"`
}

type TreeResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func main() {
	baseURL := "http://localhost:15055"

	// 1. 登录获取token
	fmt.Println("=== 1. 登录获取token ===")
	loginReq := LoginRequest{
		Username: "admin",
		Password: "admin123",
	}
	loginData, _ := json.Marshal(loginReq)
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(loginData))
	if err != nil {
		fmt.Printf("登录请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Printf("登录响应状态码: %d\n", resp.StatusCode)
	fmt.Printf("登录响应: %s\n", string(body))

	if resp.StatusCode != 200 {
		fmt.Println("登录失败!")
		return
	}

	var loginResp LoginResponse
	json.Unmarshal(body, &loginResp)
	token := loginResp.Data.AccessToken
	fmt.Printf("获取到token: %s\n\n", token)

	// 2. 使用token请求项目树
	fmt.Println("=== 2. 请求项目树API ===")
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/projects/tree?limit=50", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Printf("HTTP状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应内容:\n%s\n", string(body))

	// 解析JSON查看项目数量
	var treeResp TreeResponse
	if err := json.Unmarshal(body, &treeResp); err == nil {
		fmt.Printf("\nAPI返回: code=%d, message=%s\n", treeResp.Code, treeResp.Message)
	}
}
