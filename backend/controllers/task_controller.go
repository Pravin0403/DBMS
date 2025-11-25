package controllers

import (
	"net/http"
	"strconv"

	"task-manager/models"
	"task-manager/utils"

	"github.com/gin-gonic/gin"
)

type TaskController struct {
	TaskRepo *models.TaskRepository
}

func NewTaskController(repo *models.TaskRepository) *TaskController {
	return &TaskController{TaskRepo: repo}
}

func (tc *TaskController) GetTasks(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	tasks, err := tc.TaskRepo.GetAllTasks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to fetch tasks: " + err.Error(),
		})
		return
	}

	utils.SuccessResponse(c, http.StatusOK, tasks)
}

func (tc *TaskController) GetTask(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, err := tc.TaskRepo.GetTaskByID(id, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Task not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, task)
}

func (tc *TaskController) CreateTask(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	task.UserID = userID
	if task.Status == "" {
		task.Status = "pending"
	}

	if task.Title == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Title is required")
		return
	}

	if err := tc.TaskRepo.CreateTask(&task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create task: " + err.Error(),
		})
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, task)
}

func (tc *TaskController) UpdateTask(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	if err := tc.TaskRepo.UpdateTask(id, userID, &task); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Task not found or update failed: " + err.Error(),
		})
		return
	}

	task.ID = id
	task.UserID = userID
	utils.SuccessResponse(c, http.StatusOK, task)
}

func (tc *TaskController) DeleteTask(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID required")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID")
		return
	}

	if err := tc.TaskRepo.DeleteTask(id, userID); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Task not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
