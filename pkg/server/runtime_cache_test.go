package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRuntimeNoStore(t *testing.T) {
	for _, status := range []int{200, 304, 400, 401, 403, 404, 429, 503} {
		r := gin.New()
		g := r.Group("/api/runtime", runtimeNoStore)
		g.GET("/skills/files", func(c *gin.Context) { c.AbortWithStatus(status) })
		for _, query := range []string{"", "?digest=sha256:abc"} {
			req := httptest.NewRequest(http.MethodGet, "/api/runtime/skills/files"+query, nil)
			req.Header.Set("If-None-Match", `"sha256:abc"`)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != status || w.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("status=%d query=%q: got %d %q", status, query, w.Code, w.Header().Get("Cache-Control"))
			}
		}
	}
}
