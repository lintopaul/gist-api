package handler

import (
	"net/http"
	"strconv"

	"gist-api/internal/logger"
	"gist-api/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type GistHandler struct {
	service *service.GitHubService
}

func NewGistHandler(s *service.GitHubService) *GistHandler {
	return &GistHandler{service: s}
}

func (h *GistHandler) GetGists(c *gin.Context) {
	user := c.Param("user")

	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		logger.Log.Warn("invalid page parameter",
			zap.String("page", pageStr),
			zap.String("path", c.Request.URL.Path),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return
	}

	logger.Log.Info("incoming request",
		zap.String("user", user),
		zap.Int("page", page),
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
	)

	gists, err := h.service.GetGists(user, page)
	if err != nil {
		logger.Log.Error("failed to fetch gists",
			zap.String("user", user),
			zap.Int("page", page),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logger.Log.Info("request completed",
		zap.String("user", user),
		zap.Int("page", page),
		zap.Int("gist_count", len(gists)),
	)

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"page":  page,
		"gists": gists,
	})
}
