package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"room-booking-service/internal/handler"
	"room-booking-service/internal/middleware"
	"room-booking-service/internal/service"

	"github.com/gin-gonic/gin"
)

func setupRouter(services *service.Services) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handlers := handler.New(services)

	r.GET("/_info", handlers.Info)

	// Auth
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/dummyLogin", handlers.DummyLogin)

	// Protected
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware("test-secret"))
	{
		protected.GET("/rooms/list", handlers.ListRooms)
		protected.POST("/rooms/create", handlers.CreateRoom)
		protected.POST("/rooms/:roomId/schedule/create", handlers.CreateSchedule)
		protected.GET("/rooms/:roomId/slots/list", handlers.ListSlots)

		protected.POST("/bookings/create", handlers.CreateBooking)
		protected.GET("/bookings/list", handlers.ListAllBookings)
		protected.GET("/bookings/my", handlers.MyBookings)
		protected.POST("/bookings/:bookingId/cancel", handlers.CancelBooking)
	}

	return r
}

func TestInfoEndpoint(t *testing.T) {
	r := setupRouter(nil)
	req, _ := http.NewRequest("GET", "/_info", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", resp["status"])
	}
}

func TestDummyLoginHandler(t *testing.T) {
	r := setupRouter(nil)

	t.Run("valid admin login", func(t *testing.T) {
		body := `{"role": "admin"}`
		req, _ := http.NewRequest("POST", "/dummyLogin", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
			t.Logf("response: %s", w.Body.String())
			return
		}

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["token"] == "" {
			t.Error("expected token in response")
		}
	})

	t.Run("valid user login", func(t *testing.T) {
		body := `{"role": "user"}`
		req, _ := http.NewRequest("POST", "/dummyLogin", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("invalid role", func(t *testing.T) {
		body := `{"role": "invalid"}`
		req, _ := http.NewRequest("POST", "/dummyLogin", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", w.Code)
		}
	})

	t.Run("missing role", func(t *testing.T) {
		body := `{}`
		req, _ := http.NewRequest("POST", "/dummyLogin", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", w.Code)
		}
	})
}

func TestAuthMiddleware(t *testing.T) {
	r := setupRouter(nil)

	t.Run("missing auth header", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/rooms/list", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", w.Code)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/rooms/list", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", w.Code)
		}
	})
}
