package controllers

import (
	"net/http"
	"strconv"
	"time"

	"task-manager/models"
	"task-manager/utils"

	"github.com/gin-gonic/gin"
)

type CalendarController struct {
	EventRepo *models.CalendarEventRepository
}

func NewCalendarController(repo *models.CalendarEventRepository) *CalendarController {
	return &CalendarController{EventRepo: repo}
}

func (cc *CalendarController) GetEvents(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	events, err := cc.EventRepo.GetAllEvents(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to fetch events: " + err.Error()})
		return
	}
	utils.SuccessResponse(c, http.StatusOK, events)
}

func (cc *CalendarController) GetEvent(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	event, err := cc.EventRepo.GetEventByID(id, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Event not found")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, event)
}

func (cc *CalendarController) CreateEvent(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	var e models.CalendarEvent
	if err := c.ShouldBindJSON(&e); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if e.Title == "" || e.StartTime.IsZero() || e.EndTime.IsZero() {
		utils.ErrorResponse(c, http.StatusBadRequest, "title, start_time and end_time are required")
		return
	}

	if !e.EndTime.After(e.StartTime) {
		utils.ErrorResponse(c, http.StatusBadRequest, "end_time must be after start_time")
		return
	}

	if e.Status == "" {
		e.Status = "upcoming"
	}

	// Ensure times are in UTC for consistency
	e.StartTime = e.StartTime.UTC()
	e.EndTime = e.EndTime.UTC()
	e.UserID = userID

	if err := cc.EventRepo.CreateEvent(&e); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to create event: " + err.Error()})
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, e)
}

func (cc *CalendarController) UpdateEvent(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	var e models.CalendarEvent
	if err := c.ShouldBindJSON(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request body: " + err.Error()})
		return
	}

	// Optional: if provided, validate time ordering
	if !e.StartTime.IsZero() && !e.EndTime.IsZero() && !e.EndTime.After(e.StartTime) {
		utils.ErrorResponse(c, http.StatusBadRequest, "end_time must be after start_time")
		return
	}

	// Normalize provided times to UTC when set
	if !e.StartTime.IsZero() {
		e.StartTime = e.StartTime.UTC()
	}
	if !e.EndTime.IsZero() {
		e.EndTime = e.EndTime.UTC()
	}

	if err := cc.EventRepo.UpdateEvent(id, userID, &e); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "Event not found or update failed: " + err.Error()})
		return
	}

	e.ID = id
	e.UserID = userID
	utils.SuccessResponse(c, http.StatusOK, e)
}

func (cc *CalendarController) DeleteEvent(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid event ID")
		return
	}

	if err := cc.EventRepo.DeleteEvent(id, userID); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Event not found")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Event deleted successfully"})
}

// Optional convenience endpoint to get events within a date range
func (cc *CalendarController) GetEventsInRange(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "start and end query params required (RFC3339)")
		return
	}
	startTime, err := time.Parse(time.RFC3339, start)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid start time format")
		return
	}
	endTime, err := time.Parse(time.RFC3339, end)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid end time format")
		return
	}
	if !endTime.After(startTime) {
		utils.ErrorResponse(c, http.StatusBadRequest, "end must be after start")
		return
	}

	rows, err := cc.EventRepo.DB.Query(
		`SELECT id, user_id, title, description, start_time, end_time, status, created_at, updated_at
		 FROM calendar_events WHERE user_id = $1 AND start_time >= $2 AND end_time <= $3 ORDER BY start_time ASC`,
		userID, startTime.UTC(), endTime.UTC(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to fetch events: " + err.Error()})
		return
	}
	defer rows.Close()

	var events []models.CalendarEvent
	for rows.Next() {
		var e models.CalendarEvent
		if err := rows.Scan(&e.ID, &e.UserID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.Status, &e.CreatedAt, &e.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to parse events: " + err.Error()})
			return
		}
		events = append(events, e)
	}
	utils.SuccessResponse(c, http.StatusOK, events)
}


