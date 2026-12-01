package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func newSessionEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(sessions.Sessions("mysession", cookie.NewStore([]byte("test-secret"))))
	return r
}

// A CSRF token issued before login must not survive into the admin session.
func TestStartAdminSessionRotatesCSRFToken(t *testing.T) {
	r := newSessionEngine()
	var before, after string
	r.GET("/", func(c *gin.Context) {
		s := sessions.Default(c)
		s.Set("csrf_token", "pre-login-token")
		before, _ = s.Get("csrf_token").(string)
		if err := startAdminSession(s, "admin"); err != nil {
			t.Fatalf("startAdminSession: %v", err)
		}
		after, _ = s.Get("csrf_token").(string)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if after == "" || after == before {
		t.Fatalf("CSRF token not rotated at login: before=%q after=%q", before, after)
	}
}

// The public unsubscribe endpoint rejects oversized bodies before parsing them.
func TestUnsubscribePostRejectsOversizedBody(t *testing.T) {
	r := newSessionEngine()
	r.POST("/unsubscribe", (&Handler{}).UnsubscribePost)
	body := "email=a%40b.c&pad=" + strings.Repeat("x", maxLoginFormBytes+1)
	req := httptest.NewRequest(http.MethodPost, "/unsubscribe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", w.Code)
	}
}
