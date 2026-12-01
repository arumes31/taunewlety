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

func TestParseBoundedForm(t *testing.T) {
	big := strings.Repeat("x", maxLoginFormBytes+1)
	mp := "--b\r\nContent-Disposition: form-data; name=\"pad\"\r\n\r\n" + big + "\r\n--b--\r\n"
	cases := []struct {
		name, ctype, body string
		want              int
	}{
		{"urlencoded ok", "application/x-www-form-urlencoded", "a=b", http.StatusOK},
		{"urlencoded too large", "application/x-www-form-urlencoded", "pad=" + big, http.StatusRequestEntityTooLarge},
		{"urlencoded malformed", "application/x-www-form-urlencoded", "a=%zz", http.StatusBadRequest},
		{"multipart too large", "multipart/form-data; boundary=b", mp, http.StatusRequestEntityTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newSessionEngine()
			r.POST("/", func(c *gin.Context) {
				if parseBoundedForm(c, maxLoginFormBytes) {
					c.Status(http.StatusOK)
				}
			})
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.ctype)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}
