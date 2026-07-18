package main

import (
	"fmt"
	"io/ioutil"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/test-login", func(c *gin.Context) {
		fmt.Println("\n=== 收到登录请求 ===")
		
		// 打印所有请求头
		fmt.Println("请求头:")
		for k, v := range c.Request.Header {
			fmt.Printf("  %s: %v\n", k, v)
		}

		// 读取请求体
		body, err := ioutil.ReadAll(c.Request.Body)
		if err != nil {
			fmt.Printf("读取请求体失败: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
			return
		}
		fmt.Printf("请求体: %s\n", string(body))

		// 尝试解析JSON
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			fmt.Printf("JSON解析失败: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "JSON解析失败", "detail": err.Error()})
			return
		}

		fmt.Printf("解析结果:\n")
		fmt.Printf("  Username: '%s'\n", req.Username)
		fmt.Printf("  Password: '%s'\n", req.Password)

		if req.Username == "admin" && req.Password == "123456" {
			c.JSON(http.StatusOK, gin.H{"message": "登录成功"})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		}
	})

	fmt.Println("调试服务器启动于 :8080")
	r.Run(":8080")
}
