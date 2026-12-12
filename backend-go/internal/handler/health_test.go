package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
	"github.com/rose-ja/ai-code-review/backend-go/internal/middleware"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.RequestID())
	return r
}

func TestHealth(t *testing.T) {
	r := newTestRouter()
	r.GET("/healthz", Health)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("X-Request-ID header is empty")
	}

	var env httpx.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if env.Code != 0 {
		t.Fatalf("code = %d, want 0", env.Code)
	}
	if env.RequestID == "" {
		t.Fatal("response request_id is empty")
	}
}

func TestReady(t *testing.T) {
	r := newTestRouter()
	r.GET("/readyz", Ready)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}

func TestVersion(t *testing.T) {
	r := newTestRouter()
	r.GET("/version", Version)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/version", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var env httpx.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if env.Code != 0 {
		t.Fatalf("code = %d, want 0", env.Code)
	}

	data, ok := env.Data.(map[string]any)
	if !ok {
		t.Fatalf("data type = %T, want object", env.Data)
	}
	for _, key := range []string{"version", "commit", "build_time"} {
		if v, _ := data[key].(string); v == "" {
			t.Fatalf("data.%s is empty", key)
		}
	}
}
