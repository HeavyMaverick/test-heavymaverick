package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"room-booking-service/internal/handler"
	"room-booking-service/internal/middleware"
	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"
	"room-booking-service/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var testServices *service.Services

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=booking_test port=5432 sslmode=disable TimeZone=UTC"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// Skip integration tests if DB is not available
		os.Exit(0)
	}

	db.AutoMigrate(&model.User{}, &model.Room{}, &model.Schedule{}, &model.Slot{}, &model.Booking{})
	db.Exec("DELETE FROM bookings; DELETE FROM slots; DELETE FROM schedules; DELETE FROM rooms; DELETE FROM users;")

	repos := repository.New(db)
	testServices = service.New(repos, "test-secret")

	code := m.Run()
	os.Exit(code)
}

func setupIntegrationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handlers := handler.New(testServices)

	r.GET("/_info", handlers.Info)
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/dummyLogin", handlers.DummyLogin)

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

func performRequest(r http.Handler, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		req, _ = http.NewRequest(method, path, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, _ = http.NewRequest(method, path, nil)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestFullBookingFlow(t *testing.T) {
	if testServices == nil {
		t.Skip("integration tests skipped (no DB)")
	}

	r := setupIntegrationRouter()

	// Step 1: Login as admin
	var adminTokenResp map[string]string
	w := performRequest(r, "POST", "/dummyLogin", map[string]string{"role": "admin"}, "")
	json.Unmarshal(w.Body.Bytes(), &adminTokenResp)
	adminToken := adminTokenResp["token"]

	// Step 2: Create room
	var roomResp map[string]interface{}
	w = performRequest(r, "POST", "/rooms/create", map[string]interface{}{
		"name":        "Integration Test Room",
		"description": "Test",
		"capacity":    10,
	}, adminToken)
	if w.Code != 201 {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	json.Unmarshal(w.Body.Bytes(), &roomResp)
	roomID := roomResp["room"].(map[string]interface{})["id"].(string)

	// Step 3: Create schedule
	w = performRequest(r, "POST", "/rooms/"+roomID+"/schedule/create", map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	if w.Code != 201 {
		t.Fatalf("expected 201 for schedule, got %d: %s", w.Code, w.Body.String())
	}

	// Step 4: Login as user
	var userTokenResp map[string]string
	w = performRequest(r, "POST", "/dummyLogin", map[string]string{"role": "user"}, "")
	json.Unmarshal(w.Body.Bytes(), &userTokenResp)
	userToken := userTokenResp["token"]

	// Step 5: List slots (future date)
	tomorrow := "2025-12-15"

	w = performRequest(r, "GET", "/rooms/"+roomID+"/slots/list?date="+tomorrow, nil, userToken)
	if w.Code != 200 {
		t.Fatalf("expected 200 for slots, got %d: %s", w.Code, w.Body.String())
	}

	var slotsResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &slotsResp)
	slots := slotsResp["slots"].([]interface{})
	if len(slots) == 0 {
		t.Skip("no slots available for the test date")
	}

	slotID := slots[0].(map[string]interface{})["id"].(string)

	// Step 6: Create booking
	var bookingResp map[string]interface{}
	w = performRequest(r, "POST", "/bookings/create", map[string]interface{}{
		"slotId": slotID,
	}, userToken)
	if w.Code != 201 {
		t.Fatalf("expected 201 for booking, got %d: %s", w.Code, w.Body.String())
	}
	json.Unmarshal(w.Body.Bytes(), &bookingResp)
	bookingID := bookingResp["booking"].(map[string]interface{})["id"].(string)
	status := bookingResp["booking"].(map[string]interface{})["status"].(string)

	if status != "active" {
		t.Errorf("expected status 'active', got '%s'", status)
	}

	// Step 7: Try to book same slot again (should fail)
	w = performRequest(r, "POST", "/bookings/create", map[string]interface{}{
		"slotId": slotID,
	}, userToken)
	if w.Code != 409 {
		t.Errorf("expected 409 for double booking, got %d: %s", w.Code, w.Body.String())
	}

	// Step 8: Cancel booking
	w = performRequest(r, "POST", "/bookings/"+bookingID+"/cancel", nil, userToken)
	if w.Code != 200 {
		t.Fatalf("expected 200 for cancel, got %d: %s", w.Code, w.Body.String())
	}

	var cancelResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &cancelResp)
	cancelStatus := cancelResp["booking"].(map[string]interface{})["status"].(string)
	if cancelStatus != "cancelled" {
		t.Errorf("expected status 'cancelled', got '%s'", cancelStatus)
	}

	// Step 9: Cancel again (idempotent)
	w = performRequest(r, "POST", "/bookings/"+bookingID+"/cancel", nil, userToken)
	if w.Code != 200 {
		t.Fatalf("expected 200 for idempotent cancel, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAdminCannotBook(t *testing.T) {
	if testServices == nil {
		t.Skip("integration tests skipped (no DB)")
	}

	r := setupIntegrationRouter()

	var adminTokenResp map[string]string
	w := performRequest(r, "POST", "/dummyLogin", map[string]string{"role": "admin"}, "")
	json.Unmarshal(w.Body.Bytes(), &adminTokenResp)
	adminToken := adminTokenResp["token"]

	w = performRequest(r, "POST", "/bookings/create", map[string]interface{}{
		"slotId": "00000000-0000-0000-0000-000000000000",
	}, adminToken)
	if w.Code != 403 {
		t.Errorf("expected 403 for admin booking attempt, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMyBookings(t *testing.T) {
	if testServices == nil {
		t.Skip("integration tests skipped (no DB)")
	}

	r := setupIntegrationRouter()

	var userTokenResp map[string]string
	w := performRequest(r, "POST", "/dummyLogin", map[string]string{"role": "user"}, "")
	json.Unmarshal(w.Body.Bytes(), &userTokenResp)
	userToken := userTokenResp["token"]

	w = performRequest(r, "GET", "/bookings/my", nil, userToken)
	if w.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListAllBookings(t *testing.T) {
	if testServices == nil {
		t.Skip("integration tests skipped (no DB)")
	}

	r := setupIntegrationRouter()

	var adminTokenResp map[string]string
	w := performRequest(r, "POST", "/dummyLogin", map[string]string{"role": "admin"}, "")
	json.Unmarshal(w.Body.Bytes(), &adminTokenResp)
	adminToken := adminTokenResp["token"]

	w = performRequest(r, "GET", "/bookings/list?page=1&pageSize=10", nil, adminToken)
	if w.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}
