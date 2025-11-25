package models

import (
	"database/sql"
	"time"
)

type CalendarEvent struct {
	ID          int       `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	StartTime   time.Time `json:"start_time" db:"start_time"`
	EndTime     time.Time `json:"end_time" db:"end_time"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CalendarEventRepository struct {
	DB *sql.DB
}

func NewCalendarEventRepository(db *sql.DB) *CalendarEventRepository {
	return &CalendarEventRepository{DB: db}
}

func (r *CalendarEventRepository) GetAllEvents(userID string) ([]CalendarEvent, error) {
	query := `SELECT id, user_id, title, description, start_time, end_time, status, created_at, updated_at
			  FROM calendar_events WHERE user_id = $1 ORDER BY start_time ASC`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []CalendarEvent
	for rows.Next() {
		var e CalendarEvent
		if err := rows.Scan(&e.ID, &e.UserID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.Status, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, nil
}

func (r *CalendarEventRepository) GetEventByID(id int, userID string) (*CalendarEvent, error) {
	query := `SELECT id, user_id, title, description, start_time, end_time, status, created_at, updated_at
			  FROM calendar_events WHERE id = $1 AND user_id = $2`
	var e CalendarEvent
	if err := r.DB.QueryRow(query, id, userID).Scan(&e.ID, &e.UserID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.Status, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *CalendarEventRepository) CreateEvent(e *CalendarEvent) error {
	query := `INSERT INTO calendar_events (user_id, title, description, start_time, end_time, status)
			  VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`
	if err := r.DB.QueryRow(query, e.UserID, e.Title, e.Description, e.StartTime, e.EndTime, e.Status).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return err
	}
	return nil
}

func (r *CalendarEventRepository) UpdateEvent(id int, userID string, e *CalendarEvent) error {
	current, err := r.GetEventByID(id, userID)
	if err != nil {
		return err
	}

	title := e.Title
	if title == "" {
		title = current.Title
	}

	description := e.Description
	if description == "" {
		description = current.Description
	}

	startTime := e.StartTime
	if startTime.IsZero() {
		startTime = current.StartTime
	}

	endTime := e.EndTime
	if endTime.IsZero() {
		endTime = current.EndTime
	}

	status := e.Status
	if status == "" {
		status = current.Status
	}

	query := `UPDATE calendar_events
			  SET title = $3, description = $4, start_time = $5, end_time = $6, status = $7
			  WHERE id = $1 AND user_id = $2 RETURNING updated_at`
	if err := r.DB.QueryRow(query, id, userID, title, description, startTime, endTime, status).Scan(&e.UpdatedAt); err != nil {
		return err
	}
	return nil
}

func (r *CalendarEventRepository) DeleteEvent(id int, userID string) error {
	result, err := r.DB.Exec(`DELETE FROM calendar_events WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if rows, err := result.RowsAffected(); err != nil {
		return err
	} else if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}


