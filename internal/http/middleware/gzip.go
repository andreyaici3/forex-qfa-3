package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type gzipResponseWriter struct {
	gin.ResponseWriter
	gz         *gzip.Writer
	decided    bool
	compress   bool
	headerSent bool
}

func (w *gzipResponseWriter) decide(code int) {
	if w.decided {
		return
	}
	w.decided = true
	if code < 200 || code == http.StatusNoContent || code == http.StatusNotModified {
		return
	}
	if w.Header().Get("Content-Encoding") != "" {
		return
	}
	ct := strings.ToLower(strings.TrimSpace(w.Header().Get("Content-Type")))
	if strings.HasPrefix(ct, "text/event-stream") {
		return
	}
	compressible := strings.HasPrefix(ct, "text/") ||
		strings.Contains(ct, "json") ||
		strings.Contains(ct, "javascript") ||
		strings.Contains(ct, "xml") ||
		strings.Contains(ct, "svg") ||
		strings.HasPrefix(ct, "application/x-www-form-urlencoded")
	if !compressible {
		return
	}
	w.compress = true
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Del("Content-Length")
	w.Header().Add("Vary", "Accept-Encoding")
	w.gz = gzip.NewWriter(w.ResponseWriter)
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	// Gin's writer only records status here; headers remain mutable until
	// WriteHeaderNow, so compression can be decided after Content-Type is set.
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) WriteHeaderNow() {
	w.decide(w.ResponseWriter.Status())
	w.ResponseWriter.WriteHeaderNow()
	w.headerSent = true
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	if !w.decided {
		w.decide(w.ResponseWriter.Status())
	}
	if !w.headerSent {
		w.ResponseWriter.WriteHeaderNow()
		w.headerSent = true
	}
	if w.compress && w.gz != nil {
		return w.gz.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *gzipResponseWriter) Flush() {
	if !w.decided {
		w.decide(w.ResponseWriter.Status())
	}
	if !w.headerSent {
		w.ResponseWriter.WriteHeaderNow()
		w.headerSent = true
	}
	if w.gz != nil {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

func (w *gzipResponseWriter) close() {
	if !w.decided {
		w.decide(w.ResponseWriter.Status())
	}
	if !w.headerSent {
		w.ResponseWriter.WriteHeaderNow()
		w.headerSent = true
	}
	if w.gz != nil {
		_ = w.gz.Close()
		w.gz = nil
	}
}

// Gzip compresses compressible responses when the client accepts gzip.
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodHead ||
			!strings.Contains(strings.ToLower(c.GetHeader("Accept-Encoding")), "gzip") ||
			c.GetHeader("Range") != "" {
			c.Next()
			return
		}
		w := &gzipResponseWriter{ResponseWriter: c.Writer}
		c.Writer = w
		c.Next()
		w.close()
	}
}

var _ io.Writer = (*gzipResponseWriter)(nil)
