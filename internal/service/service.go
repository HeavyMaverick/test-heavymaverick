package service

import (
	"context"
	"errors"
	"time"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Services struct {
	Auth     *AuthService
	Room     *RoomService
	Schedule *ScheduleService
	Slot     *SlotService
	Booking  *BookingService
}

func New(repos *repository.Repositories, jwtSecret string) *Services {
	return &Services{
		Auth:     &AuthService{UserRepo: repos.User, JWTSecret: jwtSecret},
		Room:     &RoomService{RoomRepo: repos.Room},
		Schedule: &ScheduleService{ScheduleRepo: repos.Schedule, RoomRepo: repos.Room},
		Slot:     &SlotService{SlotRepo: repos.Slot, ScheduleRepo: repos.Schedule, RoomRepo: repos.Room, BookingRepo: repos.Booking},
		Booking:  &BookingService{BookingRepo: repos.Booking, SlotRepo: repos.Slot, UserRepo: repos.User, ConferenceService: nil},
	}
}

func NewWithConference(repos *repository.Repositories, jwtSecret string, cs ConferenceService) *Services {
	return &Services{
		Auth:     &AuthService{UserRepo: repos.User, JWTSecret: jwtSecret},
		Room:     &RoomService{RoomRepo: repos.Room},
		Schedule: &ScheduleService{ScheduleRepo: repos.Schedule, RoomRepo: repos.Room},
		Slot:     &SlotService{SlotRepo: repos.Slot, ScheduleRepo: repos.Schedule, RoomRepo: repos.Room, BookingRepo: repos.Booking},
		Booking:  &BookingService{BookingRepo: repos.Booking, SlotRepo: repos.Slot, UserRepo: repos.User, ConferenceService: cs},
	}
}

// ─── Auth Service ───

type AuthService struct {
	UserRepo  repository.IUserRepo
	JWTSecret string
}

var (
	AdminUUID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	UserUUID  = uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
)

func (s *AuthService) DummyLogin(ctx context.Context, role string) (string, error) {
	var userID uuid.UUID
	switch role {
	case "admin":
		userID = AdminUUID
	case "user":
		userID = UserUUID
	default:
		return "", errors.New("invalid role")
	}

	return s.generateToken(userID, role)
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (*model.User, error) {
	if role != "admin" && role != "user" {
		return nil, errors.New("invalid role")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	existing, err := s.UserRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, errors.New("email already exists")
	}

	user := &model.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  string(hashedPassword),
		Role:      role,
		CreatedAt: ptrTime(time.Now().UTC()),
	}

	if err := s.UserRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	user.Password = ""
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.UserRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return s.generateToken(user.ID, user.Role)
}

func (s *AuthService) generateToken(userID uuid.UUID, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (uuid.UUID, string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, "", errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", errors.New("invalid token claims")
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return uuid.Nil, "", errors.New("invalid user_id in token")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, "", errors.New("invalid user_id format")
	}

	role, _ := claims["role"].(string)
	return userID, role, nil
}

// ─── Room Service ───

type RoomService struct {
	RoomRepo repository.IRoomRepo
}

func (s *RoomService) Create(ctx context.Context, name string, description *string, capacity *int) (*model.Room, error) {
	room := &model.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   ptrTime(time.Now().UTC()),
	}

	if err := s.RoomRepo.Create(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *RoomService) List(ctx context.Context) ([]model.Room, error) {
	return s.RoomRepo.List(ctx)
}

// ─── Schedule Service ───

type ScheduleService struct {
	ScheduleRepo repository.IScheduleRepo
	RoomRepo     repository.IRoomRepo
}

func (s *ScheduleService) Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*model.Schedule, error) {
	_, err := s.RoomRepo.FindByID(ctx, roomID)
	if err != nil {
		return nil, errors.New("room not found")
	}

	existing, _ := s.ScheduleRepo.FindByRoomID(ctx, roomID)
	if existing != nil {
		return nil, errors.New("schedule already exists")
	}

	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			return nil, errors.New("daysOfWeek must be between 1 and 7")
		}
	}

	if !isValidTime(startTime) || !isValidTime(endTime) {
		return nil, errors.New("invalid time format, expected HH:MM")
	}

	schedule := &model.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	if err := s.ScheduleRepo.Create(ctx, schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

// ─── Slot Service ───

type SlotService struct {
	SlotRepo     repository.ISlotRepo
	ScheduleRepo repository.IScheduleRepo
	RoomRepo     repository.IRoomRepo
	BookingRepo  repository.IBookingRepo
}

func (s *SlotService) GetSlotsForDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	_, err := s.RoomRepo.FindByID(ctx, roomID)
	if err != nil {
		return nil, errors.New("room not found")
	}

	schedule, err := s.ScheduleRepo.FindByRoomID(ctx, roomID)
	if err != nil {
		return []model.Slot{}, nil
	}

	dayOfWeek := isoDayOfWeek(date)
	if !containsInt(schedule.DaysOfWeek, dayOfWeek) {
		return []model.Slot{}, nil
	}

	startTime := parseTime(schedule.StartTime)
	endTime := parseTime(schedule.EndTime)

	dateStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	var slots []model.Slot
	current := dateStart.Add(time.Duration(startTime.Hour())*time.Hour + time.Duration(startTime.Minute())*time.Minute)
	dayEnd := dateStart.Add(time.Duration(endTime.Hour())*time.Hour + time.Duration(endTime.Minute())*time.Minute)

	for current.Add(30*time.Minute).Before(dayEnd) || current.Add(30*time.Minute).Equal(dayEnd) {
		slotEnd := current.Add(30 * time.Minute)
		if slotEnd.After(dayEnd) {
			break
		}

		slotID := generateSlotUUID(roomID, current)

		slots = append(slots, model.Slot{
			ID:     slotID,
			RoomID: roomID,
			Start:  current,
			End:    slotEnd,
		})

		current = current.Add(30 * time.Minute)
	}

	if len(slots) == 0 {
		return []model.Slot{}, nil
	}

	existingIDs, _ := s.SlotRepo.FindExistingIDs(ctx, roomID, slots[0].Start, slots[len(slots)-1].End)
	existingSet := make(map[uuid.UUID]bool)
	for _, id := range existingIDs {
		existingSet[id] = true
	}

	var toCreate []model.Slot
	for _, slot := range slots {
		if !existingSet[slot.ID] {
			toCreate = append(toCreate, slot)
		}
	}

	if len(toCreate) > 0 {
		_ = s.SlotRepo.CreateBatch(ctx, toCreate)
	}

	return slots, nil
}

func (s *SlotService) GetAvailableSlotsForDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	slots, err := s.GetSlotsForDate(ctx, roomID, date)
	if err != nil {
		return nil, err
	}

	availableSlots := make([]model.Slot, 0, len(slots))
	for _, slot := range slots {
		hasActive, _ := s.BookingRepo.HasActiveBookingOnSlot(ctx, slot.ID)
		if !hasActive {
			availableSlots = append(availableSlots, slot)
		}
	}

	return availableSlots, nil
}

func (s *SlotService) GetSlotByID(ctx context.Context, id uuid.UUID) (*model.Slot, error) {
	return s.SlotRepo.FindByID(ctx, id)
}

// ─── Booking Service ───

type BookingService struct {
	BookingRepo       repository.IBookingRepo
	SlotRepo          repository.ISlotRepo
	UserRepo          repository.IUserRepo
	ConferenceService ConferenceService
}

func (s *BookingService) Create(ctx context.Context, userID uuid.UUID, slotID uuid.UUID, createConferenceLink bool) (*model.Booking, error) {
	slot, err := s.SlotRepo.FindByID(ctx, slotID)
	if err != nil {
		return nil, errors.New("slot not found")
	}

	if slot.Start.Before(time.Now().UTC()) {
		return nil, errors.New("cannot book a slot in the past")
	}

	hasActive, err := s.BookingRepo.HasActiveBookingOnSlot(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if hasActive {
		return nil, errors.New("slot already booked")
	}

	booking := &model.Booking{
		ID:        uuid.New(),
		SlotID:    slotID,
		UserID:    userID,
		Status:    "active",
		CreatedAt: ptrTime(time.Now().UTC()),
	}

	if createConferenceLink && s.ConferenceService != nil {
		link, err := s.ConferenceService.CreateConference(ctx, booking.ID.String())
		if err != nil {
			// conference service failure — still create booking without link
		} else {
			booking.ConferenceLink = &link
		}
	}

	if err := s.BookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*model.Booking, error) {
	booking, err := s.BookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, errors.New("booking not found")
	}

	if booking.UserID != userID {
		return nil, errors.New("cannot cancel another user's booking")
	}

	if booking.Status == "cancelled" {
		return booking, nil
	}

	if err := s.BookingRepo.UpdateStatus(ctx, bookingID, "cancelled"); err != nil {
		return nil, err
	}

	booking.Status = "cancelled"
	return booking, nil
}

func (s *BookingService) ListAll(ctx context.Context, page, pageSize int) ([]model.Booking, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	return s.BookingRepo.ListAll(ctx, page, pageSize)
}

func (s *BookingService) MyBookings(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	bookings, err := s.BookingRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var result []model.Booking
	for _, b := range bookings {
		slot, err := s.SlotRepo.FindByID(ctx, b.SlotID)
		if err != nil {
			continue
		}
		if !slot.Start.Before(now) {
			result = append(result, b)
		}
	}

	return result, nil
}

// ─── Helpers ───

func ptrTime(t time.Time) *time.Time {
	return &t
}

func isValidTime(t string) bool {
	_, err := time.Parse("15:04", t)
	return err == nil
}

// IsValidTimeForTest — exported wrapper for testing
func IsValidTimeForTest(t string) bool {
	return isValidTime(t)
}

// HashPasswordForTest — helper for tests
func HashPasswordForTest(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed), err
}

func parseTime(t string) time.Time {
	parsed, _ := time.Parse("15:04", t)
	return parsed
}

func isoDayOfWeek(t time.Time) int {
	d := t.Weekday()
	if d == 0 {
		return 7
	}
	return int(d)
}

func containsInt(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

func generateSlotUUID(roomID uuid.UUID, start time.Time) uuid.UUID {
	ns := uuid.NewSHA1(uuid.Nil, []byte(roomID.String()+start.Format(time.RFC3339)))
	return ns
}

func GenerateSlotUUID(roomID uuid.UUID, start time.Time) uuid.UUID {
	return generateSlotUUID(roomID, start)
}

func ISODayOfWeek(t time.Time) int {
	return isoDayOfWeek(t)
}
