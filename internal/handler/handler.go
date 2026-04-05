package handler

import (
	"net/http"
	"strconv"
	"time"

	"room-booking-service/internal/middleware"
	"room-booking-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

type Handlers struct {
	Services *service.Services
}

func New(services *service.Services) *Handlers {
	return &Handlers{Services: services}
}

// Info godoc
// @Summary Health check
// @Description Returns 200 OK on any request
// @Tags System
// @Success 200 {object} map[string]string
// @Router /_info [get]
func (h *Handlers) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ─── Auth Handlers ───

// DummyLoginRequest godoc
type DummyLoginRequest struct {
	Role string `json:"role" binding:"required,oneof=admin user" example:"admin"`
}

// DummyLogin godoc
// @Summary Get test JWT by role
// @Description Returns a test JWT for the specified role (admin/user). Returns a fixed UUID for each role.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body DummyLoginRequest true "Role"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]map[string]string
// @Router /dummyLogin [post]
func (h *Handlers) DummyLogin(c *gin.Context) {
	var req DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request: role must be 'admin' or 'user'",
			},
		})
		return
	}

	token, err := h.Services.Auth.DummyLogin(c.Request.Context(), req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// RegisterRequest godoc
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email" example:"user@example.com"`
	Password string `json:"password" binding:"required" example:"password123"`
	Role     string `json:"role" binding:"required,oneof=admin user" example:"user"`
}

// Register godoc
// @Summary Register a user
// @Description Creates a new user and returns user data. Available without authorization.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 500 {object} map[string]map[string]string
// @Router /register [post]
func (h *Handlers) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	user, err := h.Services.Auth.Register(c.Request.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		if err.Error() == "email already exists" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": err.Error(),
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

// LoginRequest godoc
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"user@example.com"`
	Password string `json:"password" binding:"required" example:"password123"`
}

// Login godoc
// @Summary Login with email and password
// @Description Authenticates user by email and password, returns JWT.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Router /login [post]
func (h *Handlers) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	token, err := h.Services.Auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": map[string]string{
				"code":    "UNAUTHORIZED",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// ─── Room Handlers ───

// ListRooms godoc
// @Summary List rooms
// @Description Returns list of all rooms.
// @Tags Rooms
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /rooms/list [get]
func (h *Handlers) ListRooms(c *gin.Context) {
	rooms, err := h.Services.Room.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

// CreateRoomRequest godoc
type CreateRoomRequest struct {
	Name        string  `json:"name" binding:"required" example:"Conference Room A"`
	Description *string `json:"description" example:"Meeting room with projector"`
	Capacity    *int    `json:"capacity" example:10`
}

// CreateRoom godoc
// @Summary Create a room
// @Description Creates a new room. Admin only.
// @Tags Rooms
// @Accept json
// @Produce json
// @Param request body CreateRoomRequest true "Room data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /rooms/create [post]
func (h *Handlers) CreateRoom(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "access denied",
			},
		})
		return
	}

	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	room, err := h.Services.Room.Create(c.Request.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"room": room})
}

// ─── Schedule Handlers ───

// CreateScheduleRequest godoc
type CreateScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek" binding:"required" example:1,2,3,4,5`
	StartTime  string `json:"startTime" binding:"required" example:"09:00"`
	EndTime    string `json:"endTime" binding:"required" example:"18:00"`
}

// CreateSchedule godoc
// @Summary Create room schedule
// @Description Creates schedule for a room. Admin only. One-time operation.
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "Room ID" format(uuid)
// @Param request body CreateScheduleRequest true "Schedule data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Failure 404 {object} map[string]map[string]string
// @Failure 409 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /rooms/{roomId}/schedule/create [post]
func (h *Handlers) CreateSchedule(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "access denied",
			},
		})
		return
	}

	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid roomId",
			},
		})
		return
	}

	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	schedule, err := h.Services.Schedule.Create(c.Request.Context(), roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		switch err.Error() {
		case "room not found":
			c.JSON(http.StatusNotFound, gin.H{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "room not found",
				},
			})
		case "schedule already exists":
			c.JSON(http.StatusConflict, gin.H{
				"error": map[string]string{
					"code":    "SCHEDULE_EXISTS",
					"message": "schedule for this room already exists and cannot be changed",
				},
			})
		default:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": err.Error(),
				},
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"schedule": schedule})
}

// ─── Slot Handlers ───

// ListSlots godoc
// @Summary List available slots by room and date
// @Description Returns unbooked slots. Date parameter required.
// @Tags Slots
// @Produce json
// @Param roomId path string true "Room ID" format(uuid)
// @Param date query string true "Date in YYYY-MM-DD format" format(date)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Failure 404 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /rooms/{roomId}/slots/list [get]
func (h *Handlers) ListSlots(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid roomId",
			},
		})
		return
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "date parameter is required",
			},
		})
		return
	}

	date, err := parseDate(dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid date format, expected YYYY-MM-DD",
			},
		})
		return
	}

	slots, err := h.Services.Slot.GetAvailableSlotsForDate(c.Request.Context(), roomID, date)
	if err != nil {
		if err.Error() == "room not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "room not found",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"slots": slots})
}

// ─── Booking Handlers ───

// CreateBookingRequest godoc
type CreateBookingRequest struct {
	SlotID               uuid.UUID `json:"slotId" binding:"required" format:"uuid"`
	CreateConferenceLink *bool     `json:"createConferenceLink"`
}

// CreateBooking godoc
// @Summary Create a booking
// @Description Creates a booking. User only. userId from JWT.
// @Tags Bookings
// @Accept json
// @Produce json
// @Param request body CreateBookingRequest true "Booking data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Failure 404 {object} map[string]map[string]string
// @Failure 409 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /bookings/create [post]
func (h *Handlers) CreateBooking(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "user" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "booking is only available for users",
			},
		})
		return
	}

	userIDStr, _ := middleware.GetAuth(c)
	userID, _ := uuid.Parse(userIDStr)

	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	booking, err := h.Services.Booking.Create(c.Request.Context(), userID, req.SlotID, req.CreateConferenceLink != nil && *req.CreateConferenceLink)
	if err != nil {
		switch err.Error() {
		case "slot not found":
			c.JSON(http.StatusNotFound, gin.H{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "slot not found",
				},
			})
		case "cannot book a slot in the past":
			c.JSON(http.StatusBadRequest, gin.H{
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": err.Error(),
				},
			})
		case "slot already booked":
			c.JSON(http.StatusConflict, gin.H{
				"error": map[string]string{
					"code":    "SLOT_ALREADY_BOOKED",
					"message": "slot is already booked",
				},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": map[string]string{
					"code":    "INTERNAL_ERROR",
					"message": "internal server error",
				},
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"booking": booking})
}

// ListAllBookings godoc
// @Summary List all bookings with pagination
// @Description Returns all bookings with pagination. Admin only.
// @Tags Bookings
// @Produce json
// @Param page query int false "Page number (default: 1)" minimum(1) default(1)
// @Param pageSize query int false "Page size (default: 20, max: 100)" minimum(1) maximum(100) default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]map[string]string
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /bookings/list [get]
func (h *Handlers) ListAllBookings(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "access denied",
			},
		})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid page parameter",
			},
		})
		return
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid pageSize parameter (must be between 1 and 100)",
			},
		})
		return
	}

	bookings, total, err := h.Services.Booking.ListAll(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bookings": bookings,
		"pagination": gin.H{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

// MyBookings godoc
// @Summary List current user bookings
// @Description Returns user bookings for future slots only.
// @Tags Bookings
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /bookings/my [get]
func (h *Handlers) MyBookings(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "user" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "access denied",
			},
		})
		return
	}

	userIDStr, _ := middleware.GetAuth(c)
	userID, _ := uuid.Parse(userIDStr)

	bookings, err := h.Services.Booking.MyBookings(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

// CancelBooking godoc
// @Summary Cancel a booking
// @Description Cancels a booking. Idempotent operation.
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "Booking ID" format(uuid)
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]map[string]string
// @Failure 403 {object} map[string]map[string]string
// @Failure 404 {object} map[string]map[string]string
// @Security BearerAuth
// @Router /bookings/{bookingId}/cancel [post]
func (h *Handlers) CancelBooking(c *gin.Context) {
	_, role := middleware.GetAuth(c)
	if role != "user" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": map[string]string{
				"code":    "FORBIDDEN",
				"message": "access denied",
			},
		})
		return
	}

	userIDStr, _ := middleware.GetAuth(c)
	userID, _ := uuid.Parse(userIDStr)

	bookingID, err := uuid.Parse(c.Param("bookingId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid bookingId",
			},
		})
		return
	}

	booking, err := h.Services.Booking.Cancel(c.Request.Context(), bookingID, userID)
	if err != nil {
		switch err.Error() {
		case "booking not found":
			c.JSON(http.StatusNotFound, gin.H{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "booking not found",
				},
			})
		case "cannot cancel another user's booking":
			c.JSON(http.StatusForbidden, gin.H{
				"error": map[string]string{
					"code":    "FORBIDDEN",
					"message": err.Error(),
				},
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": map[string]string{
					"code":    "INTERNAL_ERROR",
					"message": "internal server error",
				},
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"booking": booking})
}
