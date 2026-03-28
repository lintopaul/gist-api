package test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	. "github.com/onsi/gomega"

	"gist-api/internal/cache"
	"gist-api/internal/handler"
	"gist-api/internal/service"
)

func TestGetGists(t *testing.T) {
	g := NewGomegaWithT(t)

	gin.SetMode(gin.TestMode)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"id":"1","html_url":"https://gist.github.com/octocat/1","files":{"a.txt":{"filename":"a.txt"}}}]`))
	}))
	defer upstream.Close()

	cache := cache.NewCache(1 * time.Minute)
	svc := service.NewGitHubServiceWithClient(cache, upstream.Client(), upstream.URL)
	h := handler.NewGistHandler(svc)

	r := gin.Default()
	r.GET("/:user", h.GetGists)

	req, _ := http.NewRequest("GET", "/octocat?page=1", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	g.Expect(w.Code).To(Equal(http.StatusOK))
	g.Expect(w.Body.String()).To(ContainSubstring("octocat"))
}
