package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	Email     string     `gorm:"uniqueIndex;size:255" json:"email"`
	Password  string     `gorm:"size:255" json:"-"`
	Role      string     `gorm:"size:10" json:"role"` // "admin" or "user"
	CreatedAt *time.Time `json:"createdAt"`
}

type Room struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	Name        string     `gorm:"size:255" json:"name"`
	Description *string    `gorm:"type:text" json:"description"`
	Capacity    *int       `json:"capacity"`
	CreatedAt   *time.Time `json:"createdAt"`
}

type Schedule struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	RoomID     uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"roomId"`
	DaysOfWeek []int     `gorm:"type:integer[]" json:"daysOfWeek"` // 1=Mon .. 7=Sun
	StartTime  string    `gorm:"size:5;not null" json:"startTime"` // HH:MM
	EndTime    string    `gorm:"size:5;not null" json:"endTime"`   // HH:MM
}

type Slot struct {
	ID     uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	RoomID uuid.UUID `gorm:"type:uuid;not null;index:idx_slot_room_date" json:"roomId"`
	Start  time.Time `gorm:"not null;index:idx_slot_room_date" json:"start"`
	End    time.Time `gorm:"not null" json:"end"`
}

type Booking struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	SlotID         uuid.UUID  `gorm:"type:uuid;not null" json:"slotId"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null" json:"userId"`
	Status         string     `gorm:"size:20;not null" json:"status"` // "active" or "cancelled"
	ConferenceLink *string    `gorm:"type:text" json:"conferenceLink"`
	CreatedAt      *time.Time `json:"createdAt"`
}

func (User) TableName() string     { return "users" }
func (Room) TableName() string     { return "rooms" }
func (Schedule) TableName() string { return "schedules" }
func (Slot) TableName() string     { return "slots" }
func (Booking) TableName() string  { return "bookings" }
