package repository

import (
	"context"
	"time"

	"room-booking-service/internal/model"

	"github.com/google/uuid"
)

// ─── Interfaces for testing (mocking) ───

type IUserRepo interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type IRoomRepo interface {
	Create(ctx context.Context, room *model.Room) error
	List(ctx context.Context) ([]model.Room, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Room, error)
}

type IScheduleRepo interface {
	Create(ctx context.Context, schedule *model.Schedule) error
	FindByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error)
}

type ISlotRepo interface {
	Create(ctx context.Context, slot *model.Slot) error
	CreateBatch(ctx context.Context, slots []model.Slot) error
	FindByRoomIDAndDate(ctx context.Context, roomID uuid.UUID, start, end time.Time) ([]model.Slot, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Slot, error)
	FindExistingIDs(ctx context.Context, roomID uuid.UUID, start, end time.Time) ([]uuid.UUID, error)
}

type IBookingRepo interface {
	Create(ctx context.Context, booking *model.Booking) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Booking, error)
	FindBySlotIDAndStatus(ctx context.Context, slotID uuid.UUID, status string) (*model.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]model.Booking, int64, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]model.Booking, error)
	HasActiveBookingOnSlot(ctx context.Context, slotID uuid.UUID) (bool, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
}

// Ensure concrete repos implement interfaces
var _ IUserRepo = (*UserRepo)(nil)
var _ IRoomRepo = (*RoomRepo)(nil)
var _ IScheduleRepo = (*ScheduleRepo)(nil)
var _ ISlotRepo = (*SlotRepo)(nil)
var _ IBookingRepo = (*BookingRepo)(nil)
