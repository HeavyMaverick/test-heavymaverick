package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const baseURL = "http://localhost:8080"

func TestE2E_FullBookingFlow(t *testing.T) {
	if os.Getenv("E2E_TEST") != "true" {
		t.Skip("E2E tests are disabled")
	}

	waitForService(t)

	// Step 1: Login as admin
	adminToken := dummyLogin(t, "admin")

	// Step 2: Create room
	roomID := createRoom(t, adminToken, "E2E Test Room")

	// Step 3: Create schedule
	createSchedule(t, adminToken, roomID)

	// Step 4: Login as user
	userToken := dummyLogin(t, "user")

	// Step 5: List slots
	slotID := getAvailableSlot(t, userToken, roomID)
	if slotID == "" {
		t.Skip("No available slots for testing")
	}

	// Step 6: Create booking
	bookingID := createBooking(t, userToken, slotID)

	// Step 7: Verify slot is now booked
	slots := listSlots(t, userToken, roomID)
	for _, s := range slots {
		if s["id"] == slotID {
			t.Fatal("Booked slot should not appear in available slots")
		}
	}

	// Step 8: Cancel booking
	cancelBooking(t, userToken, bookingID)

	// Step 9: Verify cancel is idempotent
	cancelBooking(t, userToken, bookingID)
}

func waitForService(t *testing.T) {
	for i := 0; i < 30; i++ {
		resp, err := http.Get(baseURL + "/_info")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return
		}
		time.Sleep(1 * time.Second)
	}
	t.Fatal("Service did not start within 30 seconds")
}

func dummyLogin(t *testing.T, role string) string {
	body := fmt.Sprintf(`{"role": "%s"}`, role)
	resp := postRequest(t, baseURL+"/dummyLogin", body, "")

	if resp["token"] == "" {
		t.Fatal("Expected token in response")
	}
	return resp["token"].(string)
}

func createRoom(t *testing.T, token, name string) string {
	body := fmt.Sprintf(`{"name": "%s", "description": "E2E test room", "capacity": 10}`, name)
	resp := postRequest(t, baseURL+"/rooms/create", body, token)

	room := resp["room"].(map[string]interface{})
	return room["id"].(string)
}

func createSchedule(t *testing.T, token, roomID string) {
	body := fmt.Sprintf(`{
		"roomId": "%s",
		"daysOfWeek": [1,2,3,4,5,6,7],
		"startTime": "09:00",
		"endTime": "18:00"
	}`, roomID)

	postRequest(t, baseURL+"/rooms/"+roomID+"/schedule/create", body, token)
}

func getAvailableSlot(t *testing.T, token, roomID string) string {
	slots := listSlots(t, token, roomID)
	if len(slots) == 0 {
		return ""
	}
	return slots[0]["id"].(string)
}

func listSlots(t *testing.T, token, roomID string) []map[string]interface{} {
	date := "2026-12-15"
	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, date)

	respBody := getRequest(t, url, token)
	slotsRaw := respBody["slots"]
	if slotsRaw == nil {
		return nil
	}

	slots := slotsRaw.([]interface{})
	result := make([]map[string]interface{}, len(slots))
	for i, s := range slots {
		result[i] = s.(map[string]interface{})
	}
	return result
}

func createBooking(t *testing.T, token, slotID string) string {
	body := fmt.Sprintf(`{"slotId": "%s"}`, slotID)
	resp := postRequest(t, baseURL+"/bookings/create", body, token)

	booking := resp["booking"].(map[string]interface{})
	return booking["id"].(string)
}

func cancelBooking(t *testing.T, token, bookingID string) {
	url := baseURL + "/bookings/" + bookingID + "/cancel"
	respBody := postRequest(t, url, "", token)

	booking := respBody["booking"].(map[string]interface{})
	if booking["status"] != "cancelled" {
		t.Fatalf("Expected status 'cancelled', got '%s'", booking["status"])
	}
}

func postRequest(t *testing.T, url, body string, token string) map[string]interface{} {
	req, err := http.NewRequest("POST", url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("Failed to parse response: %v\nBody: %s", err, string(respBody))
	}

	return result
}

func getRequest(t *testing.T, url, token string) map[string]interface{} {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("Failed to parse response: %v\nBody: %s", err, string(respBody))
	}

	return result
}
