package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gist-api/internal/cache"
	"gist-api/internal/logger"
	"gist-api/internal/model"

	"go.uber.org/zap"
)

type GitHubService struct {
	cache   *cache.Cache
	client  *http.Client
	baseURL string
}

type githubGist struct {
	ID      string                 `json:"id"`
	HTMLURL string                 `json:"html_url"`
	Files   map[string]interface{} `json:"files"`
}

func NewGitHubService(c *cache.Cache) *GitHubService {
	return NewGitHubServiceWithClient(c, &http.Client{Timeout: 5 * time.Second}, "https://api.github.com")
}

// NewGitHubServiceWithClient allows deterministic tests with a stub server.
func NewGitHubServiceWithClient(c *cache.Cache, client *http.Client, baseURL string) *GitHubService {
	return &GitHubService{
		cache:   c,
		client:  client,
		baseURL: baseURL,
	}
}

func (s *GitHubService) GetGists(user string, page int) ([]model.Gist, error) {
	key := fmt.Sprintf("%s_page_%d", user, page)

	if data, found := s.cache.Get(key); found {
		logger.Log.Debug("cache hit",
			zap.String("cache_key", key),
			zap.String("user", user),
			zap.Int("page", page),
		)
		return data.([]model.Gist), nil
	}
	logger.Log.Debug("cache miss",
		zap.String("cache_key", key),
		zap.String("user", user),
		zap.Int("page", page),
	)

	url := fmt.Sprintf("%s/users/%s/gists?page=%d&per_page=10", s.baseURL, user, page)
	start := time.Now()

	resp, err := s.client.Get(url)
	if err != nil {
		logger.Log.Error("github request failed",
			zap.String("url", url),
			zap.String("user", user),
			zap.Int("page", page),
			zap.Error(err),
		)
		return nil, err
	}
	defer resp.Body.Close()

	logger.Log.Info("github request completed",
		zap.String("url", url),
		zap.Int("status_code", resp.StatusCode),
		zap.Duration("duration", time.Since(start)),
	)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github returned non-200 status: %d", resp.StatusCode)
	}

	var raw []githubGist
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		logger.Log.Error("failed to decode github response",
			zap.String("url", url),
			zap.Error(err),
		)
		return nil, err
	}

	gists := make([]model.Gist, 0, len(raw))
	for _, g := range raw {
		gists = append(gists, model.Gist{
			ID:    g.ID,
			URL:   g.HTMLURL,
			Files: len(g.Files),
		})
	}

	s.cache.Set(key, gists)
	logger.Log.Debug("response cached",
		zap.String("cache_key", key),
		zap.Int("gist_count", len(gists)),
	)
	return gists, nil
}
