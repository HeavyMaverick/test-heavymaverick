package repository

import (
	"context"
	"time"

	"room-booking-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repositories struct {
	User     *UserRepo
	Room     *RoomRepo
	Schedule *ScheduleRepo
	Slot     *SlotRepo
	Booking  *BookingRepo
}

func New(db *gorm.DB) *Repositories {
	return &Repositories{
		User:     &UserRepo{db: db},
		Room:     &RoomRepo{db: db},
		Schedule: &ScheduleRepo{db: db},
		Slot:     &SlotRepo{db: db},
		Booking:  &BookingRepo{db: db},
	}
}

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.Room{},
		&model.Schedule{},
		&model.Slot{},
		&model.Booking{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

// ─── User Repository ───

type UserRepo struct {
	db *gorm.DB
}

func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ─── Room Repository ───

type RoomRepo struct {
	db *gorm.DB
}

func (r *RoomRepo) Create(ctx context.Context, room *model.Room) error {
	return r.db.WithContext(ctx).Create(room).Error
}

func (r *RoomRepo) List(ctx context.Context) ([]model.Room, error) {
	var rooms []model.Room
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&rooms).Error
	return rooms, err
}

func (r *RoomRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Room, error) {
	var room model.Room
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// ─── Schedule Repository ───

type ScheduleRepo struct {
	db *gorm.DB
}

func (r *ScheduleRepo) Create(ctx context.Context, schedule *model.Schedule) error {
	return r.db.WithContext(ctx).Create(schedule).Error
}

func (r *ScheduleRepo) FindByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error) {
	var schedule model.Schedule
	err := r.db.WithContext(ctx).Where("room_id = ?", roomID).First(&schedule).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

// ─── Booking Repository ───

type BookingRepo struct {
	db *gorm.DB
}

func (r *BookingRepo) Create(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Create(booking).Error
}

func (r *BookingRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *BookingRepo) FindBySlotIDAndStatus(ctx context.Context, slotID uuid.UUID, status string) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.WithContext(ctx).Where("slot_id = ? AND status = ?", slotID, status).First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *BookingRepo) ListAll(ctx context.Context, page, pageSize int) ([]model.Booking, int64, error) {
	var bookings []model.Booking
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Booking{})
	query.Count(&total)

	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&bookings).Error

	return bookings, total, err
}

func (r *BookingRepo) FindByUserID(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	var bookings []model.Booking
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error
	return bookings, err
}

// HasActiveBookingOnSlot checks if there is an active booking for the given slot
func (r *BookingRepo) HasActiveBookingOnSlot(ctx context.Context, slotID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Booking{}).
		Where("slot_id = ? AND status = ?", slotID, "active").
		Count(&count).Error
	return count > 0, err
}

func (r *BookingRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&model.Booking{}).Where("id = ?", id).Update("status", status).Error
}

// ─── Slot Repository ───

type SlotRepo struct {
	db *gorm.DB
}

func (r *SlotRepo) Create(ctx context.Context, slot *model.Slot) error {
	return r.db.WithContext(ctx).Create(slot).Error
}

func (r *SlotRepo) CreateBatch(ctx context.Context, slots []model.Slot) error {
	return r.db.WithContext(ctx).Create(&slots).Error
}

func (r *SlotRepo) FindByRoomIDAndDate(ctx context.Context, roomID uuid.UUID, start, end time.Time) ([]model.Slot, error) {
	var slots []model.Slot
	err := r.db.WithContext(ctx).
		Where("room_id = ? AND start >= ? AND end <= ?", roomID, start, end).
		Order("start ASC").
		Find(&slots).Error
	return slots, err
}

func (r *SlotRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Slot, error) {
	var slot model.Slot
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&slot).Error
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

// FindExistingIDs returns the list of slot IDs that already exist for the given room and date range
func (r *SlotRepo) FindExistingIDs(ctx context.Context, roomID uuid.UUID, start, end time.Time) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).
		Model(&model.Slot{}).
		Where("room_id = ? AND start >= ? AND end <= ?", roomID, start, end).
		Pluck("id", &ids).Error
	return ids, err
}
