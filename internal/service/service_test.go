package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"
	"room-booking-service/internal/service"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthService_DummyLogin(t *testing.T) {
	svc := &service.AuthService{JWTSecret: "test-secret"}

	t.Run("admin role", func(t *testing.T) {
		token, err := svc.DummyLogin(context.Background(), "admin")
		require.NoError(t, err)
		require.NotEmpty(t, token)

		userID, role, err := svc.ValidateToken(token)
		require.NoError(t, err)
		assert.Equal(t, "admin", role)
		assert.Equal(t, service.AdminUUID, userID)
	})

	t.Run("user role", func(t *testing.T) {
		token, err := svc.DummyLogin(context.Background(), "user")
		require.NoError(t, err)

		userID, role, err := svc.ValidateToken(token)
		require.NoError(t, err)
		assert.Equal(t, "user", role)
		assert.Equal(t, service.UserUUID, userID)
	})

	t.Run("invalid role", func(t *testing.T) {
		_, err := svc.DummyLogin(context.Background(), "invalid")
		assert.Error(t, err)
		assert.Equal(t, "invalid role", err.Error())
	})
}

func TestAuthService_Register(t *testing.T) {
	mockRepo := &repository.MockUserRepo{}
	svc := &service.AuthService{UserRepo: mockRepo, JWTSecret: "test-secret"}

	t.Run("success", func(t *testing.T) {
		mockRepo.On("FindByEmail", mock.Anything, "test@test.com").Return((*model.User)(nil), errors.New("not found"))
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)

		user, err := svc.Register(context.Background(), "test@test.com", "password123", "user")

		require.NoError(t, err)
		assert.Equal(t, "test@test.com", user.Email)
		assert.Equal(t, "user", user.Role)
		assert.Empty(t, user.Password)
		mockRepo.AssertExpectations(t)
	})

	t.Run("duplicate email", func(t *testing.T) {
		mockRepo2 := &repository.MockUserRepo{}
		svc2 := &service.AuthService{UserRepo: mockRepo2, JWTSecret: "test-secret"}
		existingUser := &model.User{ID: uuid.New(), Email: "dup@test.com", Role: "user"}
		mockRepo2.On("FindByEmail", mock.Anything, "dup@test.com").Return(existingUser, nil)

		_, err := svc2.Register(context.Background(), "dup@test.com", "password", "user")
		assert.Error(t, err)
		assert.Equal(t, "email already exists", err.Error())
	})

	t.Run("invalid role", func(t *testing.T) {
		_, err := svc.Register(context.Background(), "x@test.com", "pass", "invalid")
		assert.Error(t, err)
		assert.Equal(t, "invalid role", err.Error())
	})
}

func TestAuthService_Login(t *testing.T) {
	mockRepo := &repository.MockUserRepo{}
	svc := &service.AuthService{UserRepo: mockRepo, JWTSecret: "test-secret"}

	// Create user with hashed password
	hashedPw, _ := service.HashPasswordForTest("password123")
	user := &model.User{ID: uuid.New(), Email: "login@test.com", Password: hashedPw, Role: "user"}

	t.Run("success", func(t *testing.T) {
		mockRepo.On("FindByEmail", mock.Anything, "login@test.com").Return(user, nil)

		token, err := svc.Login(context.Background(), "login@test.com", "password123")
		require.NoError(t, err)
		require.NotEmpty(t, token)

		userID, role, err := svc.ValidateToken(token)
		require.NoError(t, err)
		assert.Equal(t, user.ID, userID)
		assert.Equal(t, "user", role)
	})

	t.Run("wrong password", func(t *testing.T) {
		mockRepo2 := &repository.MockUserRepo{}
		svc2 := &service.AuthService{UserRepo: mockRepo2, JWTSecret: "test-secret"}
		mockRepo2.On("FindByEmail", mock.Anything, "login@test.com").Return(user, nil)

		_, err := svc2.Login(context.Background(), "login@test.com", "wrongpassword")
		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo3 := &repository.MockUserRepo{}
		svc3 := &service.AuthService{UserRepo: mockRepo3, JWTSecret: "test-secret"}
		mockRepo3.On("FindByEmail", mock.Anything, "notfound@test.com").Return((*model.User)(nil), errors.New("not found"))

		_, err := svc3.Login(context.Background(), "notfound@test.com", "password")
		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
	})
}

func TestAuthService_ValidateToken(t *testing.T) {
	svc := &service.AuthService{JWTSecret: "test-secret"}

	t.Run("valid token", func(t *testing.T) {
		claims := jwt.MapClaims{
			"user_id": service.UserUUID.String(),
			"role":    "user",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenStr, _ := token.SignedString([]byte("test-secret"))

		userID, role, err := svc.ValidateToken(tokenStr)
		require.NoError(t, err)
		assert.Equal(t, service.UserUUID, userID)
		assert.Equal(t, "user", role)
	})

	t.Run("invalid token", func(t *testing.T) {
		_, _, err := svc.ValidateToken("invalid-token")
		assert.Error(t, err)
	})

	t.Run("wrong secret", func(t *testing.T) {
		claims := jwt.MapClaims{
			"user_id": service.UserUUID.String(),
			"role":    "user",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenStr, _ := token.SignedString([]byte("wrong-secret"))

		_, _, err := svc.ValidateToken(tokenStr)
		assert.Error(t, err)
	})

	t.Run("expired token", func(t *testing.T) {
		claims := jwt.MapClaims{
			"user_id": service.UserUUID.String(),
			"role":    "user",
			"exp":     time.Now().Add(-time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenStr, _ := token.SignedString([]byte("test-secret"))

		_, _, err := svc.ValidateToken(tokenStr)
		assert.Error(t, err)
	})
}

func TestRoomService_Create(t *testing.T) {
	mockRepo := &repository.MockRoomRepo{}
	svc := &service.RoomService{RoomRepo: mockRepo}

	t.Run("success", func(t *testing.T) {
		desc := "Test room"
		cap := 10
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Room")).Return(nil).Run(func(args mock.Arguments) {
			room := args.Get(1).(*model.Room)
			assert.Equal(t, "Test Room", room.Name)
		})

		room, err := svc.Create(context.Background(), "Test Room", &desc, &cap)
		require.NoError(t, err)
		assert.Equal(t, "Test Room", room.Name)
		mockRepo.AssertExpectations(t)
	})

	t.Run("db error", func(t *testing.T) {
		mockRepo2 := &repository.MockRoomRepo{}
		svc2 := &service.RoomService{RoomRepo: mockRepo2}
		mockRepo2.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error"))

		_, err := svc2.Create(context.Background(), "Room", nil, nil)
		assert.Error(t, err)
	})
}

func TestRoomService_List(t *testing.T) {
	mockRepo := &repository.MockRoomRepo{}
	svc := &service.RoomService{RoomRepo: mockRepo}

	rooms := []model.Room{
		{ID: uuid.New(), Name: "Room 1"},
		{ID: uuid.New(), Name: "Room 2"},
	}
	mockRepo.On("List", mock.Anything).Return(rooms, nil)

	result, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Room 1", result[0].Name)
	mockRepo.AssertExpectations(t)
}

func TestScheduleService_Create(t *testing.T) {
	mockRoomRepo := &repository.MockRoomRepo{}
	mockScheduleRepo := &repository.MockScheduleRepo{}
	svc := &service.ScheduleService{RoomRepo: mockRoomRepo, ScheduleRepo: mockScheduleRepo}

	t.Run("success", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo.On("FindByRoomID", mock.Anything, roomID).Return((*model.Schedule)(nil), errors.New("not found"))
		mockScheduleRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Schedule")).Return(nil)

		schedule, err := svc.Create(context.Background(), roomID, []int{1, 2, 3}, "09:00", "18:00")
		require.NoError(t, err)
		assert.Equal(t, roomID, schedule.RoomID)
		assert.Equal(t, "09:00", schedule.StartTime)
		mockRoomRepo.AssertExpectations(t)
		mockScheduleRepo.AssertExpectations(t)
	})

	t.Run("room not found", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo2 := &repository.MockRoomRepo{}
		svc2 := &service.ScheduleService{RoomRepo: mockRoomRepo2, ScheduleRepo: mockScheduleRepo}
		mockRoomRepo2.On("FindByID", mock.Anything, roomID).Return((*model.Room)(nil), errors.New("not found"))

		_, err := svc2.Create(context.Background(), roomID, []int{1}, "09:00", "18:00")
		assert.Error(t, err)
		assert.Equal(t, "room not found", err.Error())
	})

	t.Run("schedule already exists", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo3 := &repository.MockRoomRepo{}
		mockScheduleRepo3 := &repository.MockScheduleRepo{}
		svc3 := &service.ScheduleService{RoomRepo: mockRoomRepo3, ScheduleRepo: mockScheduleRepo3}
		mockRoomRepo3.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo3.On("FindByRoomID", mock.Anything, roomID).Return(&model.Schedule{ID: uuid.New()}, nil)

		_, err := svc3.Create(context.Background(), roomID, []int{1}, "09:00", "18:00")
		assert.Error(t, err)
		assert.Equal(t, "schedule already exists", err.Error())
	})

	t.Run("invalid day of week", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo4 := &repository.MockRoomRepo{}
		svc4 := &service.ScheduleService{RoomRepo: mockRoomRepo4, ScheduleRepo: mockScheduleRepo}
		mockRoomRepo4.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo.On("FindByRoomID", mock.Anything, roomID).Return((*model.Schedule)(nil), errors.New("not found"))

		_, err := svc4.Create(context.Background(), roomID, []int{0, 8}, "09:00", "18:00")
		assert.Error(t, err)
		assert.Equal(t, "daysOfWeek must be between 1 and 7", err.Error())
	})

	t.Run("invalid time format", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo5 := &repository.MockRoomRepo{}
		svc5 := &service.ScheduleService{RoomRepo: mockRoomRepo5, ScheduleRepo: mockScheduleRepo}
		mockRoomRepo5.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo.On("FindByRoomID", mock.Anything, roomID).Return((*model.Schedule)(nil), errors.New("not found"))

		_, err := svc5.Create(context.Background(), roomID, []int{1}, "9am", "18:00")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid time format")
	})
}

func TestSlotService_GetSlotsForDate(t *testing.T) {
	mockRoomRepo := &repository.MockRoomRepo{}
	mockScheduleRepo := &repository.MockScheduleRepo{}
	mockSlotRepo := &repository.MockSlotRepo{}
	mockBookingRepo := &repository.MockBookingRepo{}

	svc := &service.SlotService{
		RoomRepo:     mockRoomRepo,
		ScheduleRepo: mockScheduleRepo,
		SlotRepo:     mockSlotRepo,
		BookingRepo:  mockBookingRepo,
	}

	t.Run("room not found", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo.On("FindByID", mock.Anything, roomID).Return((*model.Room)(nil), errors.New("not found"))

		_, err := svc.GetSlotsForDate(context.Background(), roomID, time.Now())
		assert.Error(t, err)
		assert.Equal(t, "room not found", err.Error())
	})

	t.Run("no schedule returns empty", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo2 := &repository.MockRoomRepo{}
		mockScheduleRepo2 := &repository.MockScheduleRepo{}
		svc2 := &service.SlotService{RoomRepo: mockRoomRepo2, ScheduleRepo: mockScheduleRepo2}
		mockRoomRepo2.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo2.On("FindByRoomID", mock.Anything, roomID).Return((*model.Schedule)(nil), errors.New("not found"))

		slots, err := svc2.GetSlotsForDate(context.Background(), roomID, time.Now())
		require.NoError(t, err)
		assert.Empty(t, slots)
	})

	t.Run("day not in schedule", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo3 := &repository.MockRoomRepo{}
		mockScheduleRepo3 := &repository.MockScheduleRepo{}
		svc3 := &service.SlotService{RoomRepo: mockRoomRepo3, ScheduleRepo: mockScheduleRepo3}

		// Find a Monday
		now := time.Now().UTC()
		daysUntilMonday := (int(time.Monday) - int(now.Weekday()) + 7) % 7
		if daysUntilMonday == 0 {
			daysUntilMonday = 7
		}
		monday := now.AddDate(0, 0, daysUntilMonday)
		monday = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)

		mockRoomRepo3.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		// Schedule only for Wednesday
		mockScheduleRepo3.On("FindByRoomID", mock.Anything, roomID).Return(&model.Schedule{
			DaysOfWeek: []int{3}, // Wednesday only
			StartTime:  "09:00",
			EndTime:    "10:00",
		}, nil)

		slots, err := svc3.GetSlotsForDate(context.Background(), roomID, monday)
		require.NoError(t, err)
		assert.Empty(t, slots)
	})

	t.Run("generates correct number of slots", func(t *testing.T) {
		roomID := uuid.New()
		mockRoomRepo4 := &repository.MockRoomRepo{}
		mockScheduleRepo4 := &repository.MockScheduleRepo{}
		mockSlotRepo4 := &repository.MockSlotRepo{}
		svc4 := &service.SlotService{RoomRepo: mockRoomRepo4, ScheduleRepo: mockScheduleRepo4, SlotRepo: mockSlotRepo4}

		// Schedule: Monday 09:00-10:00 = 2 slots
		mockRoomRepo4.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
		mockScheduleRepo4.On("FindByRoomID", mock.Anything, roomID).Return(&model.Schedule{
			DaysOfWeek: []int{1}, // Monday
			StartTime:  "09:00",
			EndTime:    "10:00",
		}, nil)
		mockSlotRepo4.On("FindExistingIDs", mock.Anything, roomID, mock.Anything, mock.Anything).Return([]uuid.UUID{}, nil)
		mockSlotRepo4.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

		// Find next Monday
		now := time.Now().UTC()
		daysUntilMonday := (int(time.Monday) - int(now.Weekday()) + 7) % 7
		if daysUntilMonday == 0 && now.Weekday() != time.Monday {
			daysUntilMonday = 7
		}
		monday := now.AddDate(0, 0, daysUntilMonday)
		monday = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)

		slots, err := svc4.GetSlotsForDate(context.Background(), roomID, monday)
		require.NoError(t, err)
		assert.Len(t, slots, 2)
		// First slot 09:00-09:30
		assert.Equal(t, 9, slots[0].Start.Hour())
		assert.Equal(t, 0, slots[0].Start.Minute())
		// Second slot 09:30-10:00
		assert.Equal(t, 9, slots[1].Start.Hour())
		assert.Equal(t, 30, slots[1].Start.Minute())
	})
}

func TestSlotService_GetAvailableSlotsForDate(t *testing.T) {
	mockRoomRepo := &repository.MockRoomRepo{}
	mockScheduleRepo := &repository.MockScheduleRepo{}
	mockSlotRepo := &repository.MockSlotRepo{}
	mockBookingRepo := &repository.MockBookingRepo{}

	roomID := uuid.New()
	now := time.Now().UTC()
	daysUntilMonday := (int(time.Monday) - int(now.Weekday()) + 7) % 7
	if daysUntilMonday == 0 && now.Weekday() != time.Monday {
		daysUntilMonday = 7
	}
	monday := now.AddDate(0, 0, daysUntilMonday)
	monday = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)

	mockRoomRepo.On("FindByID", mock.Anything, roomID).Return(&model.Room{ID: roomID}, nil)
	mockScheduleRepo.On("FindByRoomID", mock.Anything, roomID).Return(&model.Schedule{
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, nil)
	mockSlotRepo.On("FindExistingIDs", mock.Anything, roomID, mock.Anything, mock.Anything).Return([]uuid.UUID{}, nil)
	mockSlotRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)
	mockBookingRepo.On("HasActiveBookingOnSlot", mock.Anything, mock.Anything).Return(false, nil)

	svc := &service.SlotService{
		RoomRepo:     mockRoomRepo,
		ScheduleRepo: mockScheduleRepo,
		SlotRepo:     mockSlotRepo,
		BookingRepo:  mockBookingRepo,
	}

	slots, err := svc.GetAvailableSlotsForDate(context.Background(), roomID, monday)
	require.NoError(t, err)
	assert.NotEmpty(t, slots)
}

func TestBookingService_Create(t *testing.T) {
	slotID := uuid.New()
	userID := service.UserUUID

	t.Run("success", func(t *testing.T) {
		mockSlotRepo2 := &repository.MockSlotRepo{}
		mockBookingRepo2 := &repository.MockBookingRepo{}
		mockUserRepo := &repository.MockUserRepo{}
		svc := &service.BookingService{
			SlotRepo:    mockSlotRepo2,
			BookingRepo: mockBookingRepo2,
			UserRepo:    mockUserRepo,
		}

		futureSlot := &model.Slot{ID: slotID, RoomID: uuid.New(), Start: time.Now().Add(24 * time.Hour), End: time.Now().Add(25 * time.Hour)}
		mockSlotRepo2.On("FindByID", mock.Anything, slotID).Return(futureSlot, nil)
		mockBookingRepo2.On("HasActiveBookingOnSlot", mock.Anything, slotID).Return(false, nil)
		mockBookingRepo2.On("Create", mock.Anything, mock.AnythingOfType("*model.Booking")).Return(nil)

		booking, err := svc.Create(context.Background(), userID, slotID, false)
		require.NoError(t, err)
		assert.Equal(t, slotID, booking.SlotID)
		assert.Equal(t, userID, booking.UserID)
		assert.Equal(t, "active", booking.Status)
		assert.Nil(t, booking.ConferenceLink)
	})

	t.Run("slot not found", func(t *testing.T) {
		mockSlotRepo3 := &repository.MockSlotRepo{}
		mockBookingRepo3 := &repository.MockBookingRepo{}
		mockUserRepo := &repository.MockUserRepo{}
		svc := &service.BookingService{SlotRepo: mockSlotRepo3, BookingRepo: mockBookingRepo3, UserRepo: mockUserRepo}
		mockSlotRepo3.On("FindByID", mock.Anything, slotID).Return((*model.Slot)(nil), errors.New("not found"))

		_, err := svc.Create(context.Background(), userID, slotID, false)
		assert.Error(t, err)
		assert.Equal(t, "slot not found", err.Error())
	})

	t.Run("slot in the past", func(t *testing.T) {
		mockSlotRepo4 := &repository.MockSlotRepo{}
		mockBookingRepo4 := &repository.MockBookingRepo{}
		mockUserRepo := &repository.MockUserRepo{}
		svc := &service.BookingService{SlotRepo: mockSlotRepo4, BookingRepo: mockBookingRepo4, UserRepo: mockUserRepo}
		pastSlot := &model.Slot{ID: slotID, Start: time.Now().Add(-2 * time.Hour)}
		mockSlotRepo4.On("FindByID", mock.Anything, slotID).Return(pastSlot, nil)

		_, err := svc.Create(context.Background(), userID, slotID, false)
		assert.Error(t, err)
		assert.Equal(t, "cannot book a slot in the past", err.Error())
	})

	t.Run("slot already booked", func(t *testing.T) {
		mockSlotRepo5 := &repository.MockSlotRepo{}
		mockBookingRepo5 := &repository.MockBookingRepo{}
		mockUserRepo := &repository.MockUserRepo{}
		svc := &service.BookingService{SlotRepo: mockSlotRepo5, BookingRepo: mockBookingRepo5, UserRepo: mockUserRepo}
		futureSlot := &model.Slot{ID: slotID, Start: time.Now().Add(24 * time.Hour)}
		mockSlotRepo5.On("FindByID", mock.Anything, slotID).Return(futureSlot, nil)
		mockBookingRepo5.On("HasActiveBookingOnSlot", mock.Anything, slotID).Return(true, nil)

		_, err := svc.Create(context.Background(), userID, slotID, false)
		assert.Error(t, err)
		assert.Equal(t, "slot already booked", err.Error())
	})
}

func TestBookingService_CreateWithConference(t *testing.T) {
	mockSlotRepo := &repository.MockSlotRepo{}
	mockBookingRepo := &repository.MockBookingRepo{}
	mockCS := service.NewMockConferenceService()

	slotID := uuid.New()
	futureSlot := &model.Slot{ID: slotID, Start: time.Now().Add(24 * time.Hour)}
	mockSlotRepo.On("FindByID", mock.Anything, slotID).Return(futureSlot, nil)
	mockBookingRepo.On("HasActiveBookingOnSlot", mock.Anything, slotID).Return(false, nil)
	mockBookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Booking")).Return(nil)

	svc := &service.BookingService{
		SlotRepo:          mockSlotRepo,
		BookingRepo:       mockBookingRepo,
		ConferenceService: mockCS,
	}

	booking, err := svc.Create(context.Background(), service.UserUUID, slotID, true)
	require.NoError(t, err)
	require.NotNil(t, booking.ConferenceLink)
	assert.Contains(t, *booking.ConferenceLink, "https://meet.example.com/")
	assert.Equal(t, 1, mockCS.CallCount())
}

func TestBookingService_CreateConferenceServiceFailure(t *testing.T) {
	mockSlotRepo := &repository.MockSlotRepo{}
	mockBookingRepo := &repository.MockBookingRepo{}
	mockCS := service.NewMockConferenceService()
	mockCS.ShouldFail = true

	slotID := uuid.New()
	futureSlot := &model.Slot{ID: slotID, Start: time.Now().Add(24 * time.Hour)}
	mockSlotRepo.On("FindByID", mock.Anything, slotID).Return(futureSlot, nil)
	mockBookingRepo.On("HasActiveBookingOnSlot", mock.Anything, slotID).Return(false, nil)
	mockBookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Booking")).Return(nil)

	svc := &service.BookingService{
		SlotRepo:          mockSlotRepo,
		BookingRepo:       mockBookingRepo,
		ConferenceService: mockCS,
	}

	booking, err := svc.Create(context.Background(), service.UserUUID, slotID, true)
	require.NoError(t, err)
	assert.Nil(t, booking.ConferenceLink)
}

func TestBookingService_Cancel(t *testing.T) {
	mockSlotRepo := &repository.MockSlotRepo{}

	t.Run("success", func(t *testing.T) {
		mockBookingRepo2 := &repository.MockBookingRepo{}
		booking := &model.Booking{ID: uuid.New(), SlotID: uuid.New(), UserID: service.UserUUID, Status: "active"}
		mockBookingRepo2.On("FindByID", mock.Anything, booking.ID).Return(booking, nil)
		mockBookingRepo2.On("UpdateStatus", mock.Anything, booking.ID, "cancelled").Return(nil)

		svc := &service.BookingService{BookingRepo: mockBookingRepo2, SlotRepo: mockSlotRepo}
		result, err := svc.Cancel(context.Background(), booking.ID, service.UserUUID)
		require.NoError(t, err)
		assert.Equal(t, "cancelled", result.Status)
	})

	t.Run("booking not found", func(t *testing.T) {
		mockBookingRepo3 := &repository.MockBookingRepo{}
		mockBookingRepo3.On("FindByID", mock.Anything, mock.Anything).Return((*model.Booking)(nil), errors.New("not found"))

		svc := &service.BookingService{BookingRepo: mockBookingRepo3, SlotRepo: mockSlotRepo}
		_, err := svc.Cancel(context.Background(), uuid.New(), service.UserUUID)
		assert.Error(t, err)
		assert.Equal(t, "booking not found", err.Error())
	})

	t.Run("not own booking", func(t *testing.T) {
		mockBookingRepo4 := &repository.MockBookingRepo{}
		otherUserID := uuid.New()
		booking := &model.Booking{ID: uuid.New(), SlotID: uuid.New(), UserID: otherUserID, Status: "active"}
		mockBookingRepo4.On("FindByID", mock.Anything, booking.ID).Return(booking, nil)

		svc := &service.BookingService{BookingRepo: mockBookingRepo4, SlotRepo: mockSlotRepo}
		_, err := svc.Cancel(context.Background(), booking.ID, service.UserUUID)
		assert.Error(t, err)
		assert.Equal(t, "cannot cancel another user's booking", err.Error())
	})

	t.Run("idempotent cancel", func(t *testing.T) {
		mockBookingRepo5 := &repository.MockBookingRepo{}
		booking := &model.Booking{ID: uuid.New(), SlotID: uuid.New(), UserID: service.UserUUID, Status: "cancelled"}
		mockBookingRepo5.On("FindByID", mock.Anything, booking.ID).Return(booking, nil)

		svc := &service.BookingService{BookingRepo: mockBookingRepo5, SlotRepo: mockSlotRepo}
		result, err := svc.Cancel(context.Background(), booking.ID, service.UserUUID)
		require.NoError(t, err)
		assert.Equal(t, "cancelled", result.Status)
		// UpdateStatus should NOT be called
	})
}

func TestBookingService_ListAll(t *testing.T) {
	mockBookingRepo := &repository.MockBookingRepo{}

	bookings := []model.Booking{{ID: uuid.New()}}
	mockBookingRepo.On("ListAll", mock.Anything, 1, 20).Return(bookings, int64(1), nil)

	svc := &service.BookingService{BookingRepo: mockBookingRepo}
	result, total, err := svc.ListAll(context.Background(), 1, 20)
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, int64(1), total)
}

func TestBookingService_MyBookings(t *testing.T) {
	t.Run("returns only future bookings", func(t *testing.T) {
		mockBookingRepo := &repository.MockBookingRepo{}
		mockSlotRepo := &repository.MockSlotRepo{}

		futureSlot := &model.Slot{ID: uuid.New(), Start: time.Now().Add(24 * time.Hour)}
		pastSlot := &model.Slot{ID: uuid.New(), Start: time.Now().Add(-24 * time.Hour)}

		booking1 := &model.Booking{ID: uuid.New(), SlotID: futureSlot.ID, UserID: service.UserUUID}
		booking2 := &model.Booking{ID: uuid.New(), SlotID: pastSlot.ID, UserID: service.UserUUID}

		mockBookingRepo.On("FindByUserID", mock.Anything, service.UserUUID).Return([]model.Booking{*booking1, *booking2}, nil)
		mockSlotRepo.On("FindByID", mock.Anything, futureSlot.ID).Return(futureSlot, nil)
		mockSlotRepo.On("FindByID", mock.Anything, pastSlot.ID).Return(pastSlot, nil)

		svc := &service.BookingService{BookingRepo: mockBookingRepo, SlotRepo: mockSlotRepo}
		results, err := svc.MyBookings(context.Background(), service.UserUUID)
		require.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, booking1.ID, results[0].ID)
	})
}

func TestHelperFunctions(t *testing.T) {
	t.Run("isValidTime", func(t *testing.T) {
		assert.True(t, service.IsValidTimeForTest("09:00"))
		assert.True(t, service.IsValidTimeForTest("23:59"))
		assert.True(t, service.IsValidTimeForTest("00:00"))
		assert.False(t, service.IsValidTimeForTest("25:00"))
		assert.False(t, service.IsValidTimeForTest("invalid"))
	})

	t.Run("ISODayOfWeek", func(t *testing.T) {
		assert.Equal(t, 1, service.ISODayOfWeek(time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC))) // Monday
		assert.Equal(t, 7, service.ISODayOfWeek(time.Date(2024, 6, 16, 0, 0, 0, 0, time.UTC))) // Sunday
	})

	t.Run("GenerateSlotUUID is deterministic", func(t *testing.T) {
		roomID := uuid.New()
		start := time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC)
		id1 := service.GenerateSlotUUID(roomID, start)
		id2 := service.GenerateSlotUUID(roomID, start)
		assert.Equal(t, id1, id2)

		id3 := service.GenerateSlotUUID(uuid.New(), start)
		assert.NotEqual(t, id1, id3)
	})
}

func TestUUIDConstants(t *testing.T) {
	assert.NotEqual(t, uuid.Nil, service.AdminUUID)
	assert.NotEqual(t, uuid.Nil, service.UserUUID)
	assert.NotEqual(t, service.AdminUUID, service.UserUUID)
}
