package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed all:dist
var distFS embed.FS

// Handler serves the embedded frontend build and falls back to index.html for
// client-side routes. Unknown /api/* paths return a JSON 404 so API clients
// still get a JSON response instead of the SPA shell.
func Handler() gin.HandlerFunc {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))

	return func(c *gin.Context) {
		req := c.Request
		if strings.HasPrefix(req.URL.Path, "/api/") || req.URL.Path == "/api" {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "endpoint not found",
				"data":    nil,
			})
			return
		}

		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "endpoint not found",
				"data":    nil,
			})
			return
		}

		clean := strings.TrimPrefix(path.Clean("/"+req.URL.Path), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}

		info, statErr := fs.Stat(sub, clean)
		if statErr != nil || info.IsDir() {
			if path.Ext(clean) != "" {
				http.NotFound(c.Writer, req)
				return
			}
			// SPA fallback: serve index.html for frontend routes and make sure
			// browsers do not cache index.html after a deploy.
			c.Writer.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			c.Writer.Header().Set("Pragma", "no-cache")
			c.Writer.Header().Set("Expires", "0")
			r2 := req.Clone(req.Context())
			r2.URL.Path = "/"
			files.ServeHTTP(c.Writer, r2)
			return
		}

		if clean == "index.html" {
			c.Writer.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			c.Writer.Header().Set("Pragma", "no-cache")
			c.Writer.Header().Set("Expires", "0")
		} else if strings.HasPrefix(clean, "assets/") {
			c.Writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(c.Writer, req)
	}
}
