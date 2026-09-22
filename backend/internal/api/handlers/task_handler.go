package handlers

import (
	"net/http"
	"time"

	"control-center-backend/internal/api/ws"
	"control-center-backend/internal/models"
	"control-center-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskHandler struct {
	db              *gorm.DB
	progressService *service.ProgressService
}

func NewTaskHandler(db *gorm.DB, progressService *service.ProgressService) *TaskHandler {
	return &TaskHandler{
		db:              db,
		progressService: progressService,
	}
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	systemID := c.Query("system_id")
	moduleID := c.Query("module_id")
	status := c.Query("status")
	priority := c.Query("priority")
	owner := c.Query("owner")
	search := c.Query("search")

	query := h.db.Model(&models.Task{}).Preload("Subtasks").Preload("Comments")

	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if moduleID != "" && moduleID != "all" {
		query = query.Where("module_id = ?", moduleID)
	}
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if priority != "" && priority != "all" {
		query = query.Where("priority = ?", priority)
	}
	if owner != "" && owner != "all" {
		query = query.Where("owner = ?", owner)
	}
	if search != "" {
		query = query.Where("title LIKE ? OR description LIKE ? OR git_branch LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	var tasks []models.Task
	query.Order("order_index asc, created_at desc").Find(&tasks)

	// Enrich system and module names for easy UI presentation
	systemMap := make(map[string]string)
	moduleMap := make(map[string]string)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	for _, s := range systems {
		systemMap[s.ID] = s.Name
	}

	var modules []models.Module
	h.db.Select("id, name").Find(&modules)
	for _, m := range modules {
		moduleMap[m.ID] = m.Name
	}

	for i := range tasks {
		tasks[i].SystemName = systemMap[tasks[i].SystemID]
		tasks[i].ModuleName = moduleMap[tasks[i].ModuleID]
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) GetTaskDetail(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	err := h.db.Preload("Subtasks").Preload("Comments").First(&task, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var sys models.System
	if err := h.db.Select("name").First(&sys, "id = ?", task.SystemID).Error; err == nil {
		task.SystemName = sys.Name
	}
	var mod models.Module
	if err := h.db.Select("name").First(&mod, "id = ?", task.ModuleID).Error; err == nil {
		task.ModuleName = mod.Name
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "tsk-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	if err := h.db.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Trigger progress update
	if input.ModuleID != "" {
		h.progressService.RecalculateModuleProgress(input.ModuleID)
	}

	// Record activity
	act := models.Activity{
		ID:          "act-" + uuid.New().String()[:8],
		SystemID:    input.SystemID,
		Type:        "task_created",
		Title:       "Task Created: " + input.Title,
		Description: "Assigned to " + input.Owner + " with priority " + input.Priority,
		Actor:       input.Owner,
		Timestamp:   "Just now",
		CreatedAt:   time.Now(),
	}
	h.db.Create(&act)

	ws.GlobalHub.BroadcastEvent("task_created", input)

	c.JSON(http.StatusCreated, input)
}

func (h *TaskHandler) UpdateTaskStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status   string  `json:"status"`
		Progress float64 `json:"progress"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var task models.Task
	if err := h.db.First(&task, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	task.Status = req.Status
	if req.Status == "DONE" {
		task.Progress = 100.0
	} else if req.Progress > 0 {
		task.Progress = req.Progress
	}
	task.UpdatedAt = time.Now()
	h.db.Save(&task)

	// Recalculate parent progress
	if task.ModuleID != "" {
		h.progressService.RecalculateModuleProgress(task.ModuleID)
	}

	// Record activity if finished
	if req.Status == "DONE" {
		act := models.Activity{
			ID:          "act-" + uuid.New().String()[:8],
			SystemID:    task.SystemID,
			Type:        "task_completed",
			Title:       "Task Completed: " + task.Title,
			Description: task.Owner + " marked task as DONE.",
			Actor:       task.Owner,
			Timestamp:   "Just now",
			CreatedAt:   time.Now(),
		}
		h.db.Create(&act)
	}

	ws.GlobalHub.BroadcastEvent("task_status_changed", task)

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) ToggleSubtask(c *gin.Context) {
	subtaskID := c.Param("subtaskId")
	var subtask models.Subtask
	if err := h.db.First(&subtask, "id = ?", subtaskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subtask not found"})
		return
	}

	subtask.IsCompleted = !subtask.IsCompleted
	subtask.UpdatedAt = time.Now()
	h.db.Save(&subtask)

	// Recalculate task progress
	newProgress, _ := h.progressService.RecalculateTaskProgress(subtask.TaskID)

	// Recalculate parent module progress
	var task models.Task
	if err := h.db.First(&task, "id = ?", subtask.TaskID).Error; err == nil && task.ModuleID != "" {
		h.progressService.RecalculateModuleProgress(task.ModuleID)
	}

	ws.GlobalHub.BroadcastEvent("subtask_toggled", gin.H{
		"subtask":      subtask,
		"new_progress": newProgress,
	})

	c.JSON(http.StatusOK, gin.H{"subtask": subtask, "task_progress": newProgress})
}

func (h *TaskHandler) AddComment(c *gin.Context) {
	taskID := c.Param("id")
	var input models.Comment
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.ID = "cmt-" + uuid.New().String()[:8]
	input.TaskID = taskID
	input.CreatedAt = time.Now()

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("comment_added", input)

	c.JSON(http.StatusCreated, input)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := h.db.First(&task, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Title = input.Title
	task.Description = input.Description
	task.Owner = input.Owner
	task.Team = input.Team
	task.Priority = input.Priority
	task.Status = input.Status
	task.Progress = input.Progress
	task.StartDate = input.StartDate
	task.DueDate = input.DueDate
	task.GitBranch = input.GitBranch
	task.PullRequest = input.PullRequest
	task.Environment = input.Environment
	task.ReleaseTag = input.ReleaseTag
	if input.SystemID != "" {
		task.SystemID = input.SystemID
	}
	if input.ModuleID != "" {
		task.ModuleID = input.ModuleID
	}
	task.UpdatedAt = time.Now()

	h.db.Save(&task)

	if task.ModuleID != "" {
		h.progressService.RecalculateModuleProgress(task.ModuleID)
	}

	ws.GlobalHub.BroadcastEvent("task_updated", task)
	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := h.db.First(&task, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	moduleID := task.ModuleID

	// Delete subtasks and comments
	h.db.Where("task_id = ?", id).Delete(&models.Subtask{})
	h.db.Where("task_id = ?", id).Delete(&models.Comment{})
	h.db.Delete(&task)

	if moduleID != "" {
		h.progressService.RecalculateModuleProgress(moduleID)
	}

	ws.GlobalHub.BroadcastEvent("task_deleted", gin.H{"id": id})
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully", "id": id})
}

func (h *TaskHandler) AddSubtask(c *gin.Context) {
	taskID := c.Param("id")
	var input models.Subtask
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.ID = "sub-" + uuid.New().String()[:8]
	input.TaskID = taskID
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	h.db.Create(&input)

	// Recalculate task progress
	newProgress, _ := h.progressService.RecalculateTaskProgress(taskID)

	ws.GlobalHub.BroadcastEvent("subtask_added", input)
	c.JSON(http.StatusCreated, gin.H{"subtask": input, "task_progress": newProgress})
}

func (h *TaskHandler) DeleteSubtask(c *gin.Context) {
	subtaskID := c.Param("subtaskId")
	var subtask models.Subtask
	if err := h.db.First(&subtask, "id = ?", subtaskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subtask not found"})
		return
	}

	taskID := subtask.TaskID
	h.db.Delete(&subtask)

	newProgress, _ := h.progressService.RecalculateTaskProgress(taskID)
	var task models.Task
	if err := h.db.First(&task, "id = ?", taskID).Error; err == nil && task.ModuleID != "" {
		h.progressService.RecalculateModuleProgress(task.ModuleID)
	}

	ws.GlobalHub.BroadcastEvent("subtask_deleted", gin.H{"id": subtaskID, "task_id": taskID})
	c.JSON(http.StatusOK, gin.H{"message": "Subtask deleted", "task_progress": newProgress})
}

func (h *TaskHandler) DeleteAllTasks(c *gin.Context) {
	systemID := c.Query("system_id")

	var count int64
	q := h.db.Model(&models.Task{})
	if systemID != "" && systemID != "all" {
		q = q.Where("system_id = ?", systemID)
	}
	q.Count(&count)

	// Delete subtasks & comments for those tasks first
	if systemID != "" && systemID != "all" {
		var taskIDs []string
		h.db.Model(&models.Task{}).Where("system_id = ?", systemID).Pluck("id", &taskIDs)
		if len(taskIDs) > 0 {
			h.db.Where("task_id IN ?", taskIDs).Delete(&models.Subtask{})
			h.db.Where("task_id IN ?", taskIDs).Delete(&models.Comment{})
		}
		h.db.Where("system_id = ?", systemID).Delete(&models.Task{})
	} else {
		h.db.Where("1 = 1").Delete(&models.Subtask{})
		h.db.Where("1 = 1").Delete(&models.Comment{})
		h.db.Where("1 = 1").Delete(&models.Task{})
	}

	ws.GlobalHub.BroadcastEvent("tasks_cleared", gin.H{"deleted_count": count, "system_id": systemID})
	c.JSON(http.StatusOK, gin.H{"message": "All tasks deleted", "deleted_count": count})
}

