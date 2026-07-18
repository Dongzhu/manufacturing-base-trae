package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/handler"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	port := os.Getenv("SWAGGER_DOC_PORT")
	if port == "" {
		port = "8090"
	}

	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS(), middleware.SecurityHeaders())
	handler.RegisterSwaggerRoutes(r)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"ok":       true,
			"service":  "manufacturing-swagger-docs",
			"docs":     "/docs",
			"self":     "/docs/swagger",
			"official": "/docs/swagger-official",
			"openapi":  "/openapi.yaml",
		})
	})

	addr := ":" + port
	log.Printf("Swagger 文档服务启动: http://localhost%s/docs", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
