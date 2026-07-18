package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
)

func setupGinTest(t *testing.T) (*gin.Engine, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()
	return r, w
}

func TestAuth_MissingAuthorization(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with missing header: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_InvalidBearerFormat(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat token123")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with invalid format: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_EmptyBearerToken(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer ")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with empty token: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_InvalidToken(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with invalid token: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_WrongSecret(t *testing.T) {
	r, w := setupGinTest(t)
	jwt1 := jwtmgr.NewManager("secret-1", time.Hour)
	jwt2 := jwtmgr.NewManager("secret-2", time.Hour)

	token, _ := jwt1.Sign("user-1", "alice", []string{"user"})

	r.GET("/test", Auth(jwt2), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with wrong secret: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_ExpiredToken(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", 1*time.Millisecond)

	token, _ := jwt.Sign("user-1", "alice", []string{"user"})

	time.Sleep(10 * time.Millisecond)

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Auth middleware with expired token: got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuth_ValidToken(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	token, _ := jwt.Sign("user-123", "admin", []string{"admin", "user"})

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		userID, _ := c.Get(ContextUserIDKey)
		username, _ := c.Get(ContextUsernameKey)
		roles, _ := c.Get(ContextRolesKey)
		c.String(http.StatusOK, "userID=%s,username=%s,roles=%v", userID, username, roles)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Auth middleware with valid token: got status %d, want %d", w.Code, http.StatusOK)
	}
	if w.Body.String() == "" {
		t.Error("Auth middleware should pass to next handler")
	}
}

func TestAuth_ValidToken_ContextValues(t *testing.T) {
	r, w := setupGinTest(t)
	jwt := jwtmgr.NewManager("test-secret", time.Hour)

	expectedUserID := "user-123"
	expectedUsername := "admin"
	expectedRoles := []string{"admin", "user"}

	token, _ := jwt.Sign(expectedUserID, expectedUsername, expectedRoles)

	var capturedUserID, capturedUsername string
	var capturedRoles []string

	r.GET("/test", Auth(jwt), func(c *gin.Context) {
		v, _ := c.Get(ContextUserIDKey)
		capturedUserID, _ = v.(string)
		v, _ = c.Get(ContextUsernameKey)
		capturedUsername, _ = v.(string)
		v, _ = c.Get(ContextRolesKey)
		capturedRoles, _ = v.([]string)
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if capturedUserID != expectedUserID {
		t.Errorf("Context UserID=%q, want %q", capturedUserID, expectedUserID)
	}
	if capturedUsername != expectedUsername {
		t.Errorf("Context Username=%q, want %q", capturedUsername, expectedUsername)
	}
	if len(capturedRoles) != len(expectedRoles) {
		t.Errorf("Context Roles len=%d, want %d", len(capturedRoles), len(expectedRoles))
	}
}

func TestGetUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		c.Set(ContextUserIDKey, "user-123")
		id, ok := GetUserID(c)
		if !ok {
			c.String(http.StatusInternalServerError, "GetUserID failed")
			return
		}
		c.String(http.StatusOK, id)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetUserID: got status %d, want %d", w.Code, http.StatusOK)
	}
	if w.Body.String() != "user-123" {
		t.Errorf("GetUserID returned %q, want %q", w.Body.String(), "user-123")
	}
}

func TestGetUserID_NoContextValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		id, ok := GetUserID(c)
		if ok {
			c.String(http.StatusInternalServerError, "GetUserID should return false")
			return
		}
		if id != "" {
			c.String(http.StatusInternalServerError, "GetUserID should return empty string")
			return
		}
		c.String(http.StatusOK, "OK")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetUserID with no context value: got status %d, want %d", w.Code, http.StatusOK)
	}
}