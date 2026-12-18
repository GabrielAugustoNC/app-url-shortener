package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/GabrielAugustoNC/url-shortener/handler"
	"github.com/GabrielAugustoNC/url-shortener/store"
	"github.com/gin-gonic/gin"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	rdb := store.NewRedisStore(redisAddr)

	if err := rdb.Ping(context.Background()); err != nil {
		log.Fatalf("Cannot connect to Redis at %s: %v", redisAddr, err)
	}

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	h := handler.New(rdb)

	r.POST("/shorten", h.Shorten)
	r.GET("/:code", h.Redirect)
	r.GET("/api/stats/:code", h.Stats)
	r.GET("/api/urls", h.ListURLs)
	r.DELETE("/api/urls/:code", h.Delete)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
