package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httputil"
)

func main() {
	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = "http"
			req.URL.Host = "localhost:10055"
			req.URL.Path = "/api/v1/auth/login"
		},
		ModifyResponse: func(resp *http.Response) error {
			fmt.Println("\n=== 响应 ===")
			fmt.Printf("状态码: %d\n", resp.StatusCode)
			body, _ := ioutil.ReadAll(resp.Body)
			resp.Body = ioutil.NopCloser(bytes.NewBuffer(body))
			fmt.Printf("响应体: %s\n", string(body))
			return nil
		},
	}

	fmt.Println("=== 测试登录请求 ===")
	fmt.Println("URL: http://localhost:10055/api/v1/auth/login")
	fmt.Println("方法: POST")
	fmt.Println("Content-Type: application/json")
	fmt.Println("Body: {\"username\":\"admin\",\"password\":\"admin123\"}")

	reqBody := bytes.NewBufferString(`{"username":"admin","password":"admin123"}`)
	req, _ := http.NewRequest("POST", "http://localhost:8080/api/v1/auth/login", reqBody)
	req.Header.Set("Content-Type", "application/json")

	proxy.ServeHTTP(nil, req)
}
