package model_test

import (
	"testing"
	"time"

	"room-booking-service/internal/model"

	"github.com/google/uuid"
)

func TestModelTableNames(t *testing.T) {
	tests := []struct {
		name     string
		model    interface{ TableName() string }
		expected string
	}{
		{"User", &model.User{}, "users"},
		{"Room", &model.Room{}, "rooms"},
		{"Schedule", &model.Schedule{}, "schedules"},
		{"Slot", &model.Slot{}, "slots"},
		{"Booking", &model.Booking{}, "bookings"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.model.TableName() != tt.expected {
				t.Errorf("expected table name '%s', got '%s'", tt.expected, tt.model.TableName())
			}
		})
	}
}

func TestModelFields(t *testing.T) {
	t.Run("User fields", func(t *testing.T) {
		user := &model.User{
			ID:        uuid.New(),
			Email:     "test@test.com",
			Password:  "hashed",
			Role:      "user",
			CreatedAt: ptrTime(time.Now()),
		}
		if user.Email != "test@test.com" {
			t.Errorf("unexpected email: %s", user.Email)
		}
	})

	t.Run("Room fields", func(t *testing.T) {
		desc := "Test"
		cap := 10
		room := &model.Room{
			ID:          uuid.New(),
			Name:        "Test Room",
			Description: &desc,
			Capacity:    &cap,
			CreatedAt:   ptrTime(time.Now()),
		}
		if room.Name != "Test Room" {
			t.Errorf("unexpected name: %s", room.Name)
		}
	})

	t.Run("Schedule fields", func(t *testing.T) {
		schedule := &model.Schedule{
			ID:         uuid.New(),
			RoomID:     uuid.New(),
			DaysOfWeek: []int{1, 2, 3},
			StartTime:  "09:00",
			EndTime:    "18:00",
		}
		if schedule.StartTime != "09:00" {
			t.Errorf("unexpected start time: %s", schedule.StartTime)
		}
	})

	t.Run("Slot fields", func(t *testing.T) {
		now := time.Now()
		slot := &model.Slot{
			ID:     uuid.New(),
			RoomID: uuid.New(),
			Start:  now,
			End:    now.Add(30 * time.Minute),
		}
		if !slot.Start.Before(slot.End) {
			t.Error("slot start should be before end")
		}
	})

	t.Run("Booking fields", func(t *testing.T) {
		booking := &model.Booking{
			ID:     uuid.New(),
			SlotID: uuid.New(),
			UserID: uuid.New(),
			Status: "active",
		}
		if booking.Status != "active" {
			t.Errorf("unexpected status: %s", booking.Status)
		}
	})
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
