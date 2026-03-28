package main

import (
	"gist-api/internal/cache"
	"gist-api/internal/handler"
	"gist-api/internal/logger"
	"gist-api/internal/service"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	if err := logger.Init(); err != nil {
		panic(err)
	}
	defer logger.Sync()

	r := gin.Default()

	// Cache fetched pages briefly to reduce external API calls.
	c := cache.NewCache(5 * time.Minute)
	svc := service.NewGitHubService(c)
	h := handler.NewGistHandler(svc)

	r.GET("/:user", h.GetGists)

	logger.Log.Info("starting server", zap.String("port", "8080"))

	if err := r.Run(":8080"); err != nil {
		logger.Log.Fatal("server failed", zap.Error(err))
	}
}
