package models

import (
	"database/sql"
	"time"
)

type Task struct {
	ID          int       `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
    EventID     *int      `json:"event_id,omitempty" db:"event_id"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type TaskRepository struct {
	DB *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{DB: db}
}

func (r *TaskRepository) GetAllTasks(userID string) ([]Task, error) {
    query := `SELECT id, user_id, title, description, event_id, status, created_at, updated_at 
              FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
        err := rows.Scan(&task.ID, &task.UserID, &task.Title, &task.Description, 
            &task.EventID, &task.Status, &task.CreatedAt, &task.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *TaskRepository) GetTaskByID(id int, userID string) (*Task, error) {
    query := `SELECT id, user_id, title, description, event_id, status, created_at, updated_at 
              FROM tasks WHERE id = $1 AND user_id = $2`
	
	var task Task
    err := r.DB.QueryRow(query, id, userID).Scan(
        &task.ID, &task.UserID, &task.Title, &task.Description, 
        &task.EventID, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *TaskRepository) CreateTask(task *Task) error {
    query := `INSERT INTO tasks (user_id, title, description, event_id, status) 
              VALUES ($1, $2, $3, $4, $5) RETURNING id`
    
    err := r.DB.QueryRow(query, task.UserID, task.Title, task.Description, task.EventID, task.Status).
        Scan(&task.ID)
	
	if err != nil {
		return err
	}
	
    query2 := `SELECT created_at, updated_at FROM tasks WHERE id = $1`
    err = r.DB.QueryRow(query2, task.ID).Scan(&task.CreatedAt, &task.UpdatedAt)
	
	return err
}

func (r *TaskRepository) UpdateTask(id int, userID string, task *Task) error {
	currentTask, err := r.GetTaskByID(id, userID)
	if err != nil {
		return err
	}
	
	title := task.Title
	if title == "" {
		title = currentTask.Title
	}
	
	description := task.Description
	if description == "" {
		description = currentTask.Description
	}
	
    status := task.Status
	if status == "" {
		status = currentTask.Status
	}
	
    query := `UPDATE tasks 
              SET title = $3, description = $4, event_id = $5, status = $6 
			  WHERE id = $1 AND user_id = $2 
			  RETURNING updated_at`
    
    err = r.DB.QueryRow(query, id, userID, title, description, task.EventID, status).
		Scan(&task.UpdatedAt)
	
	return err
}

func (r *TaskRepository) DeleteTask(id int, userID string) error {
	query := `DELETE FROM tasks WHERE id = $1 AND user_id = $2`
	
	result, err := r.DB.Exec(query, id, userID)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	
	return nil
}
