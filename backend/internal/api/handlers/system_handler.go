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

type SystemHandler struct {
	db              *gorm.DB
	progressService *service.ProgressService
}

func NewSystemHandler(db *gorm.DB, progressService *service.ProgressService) *SystemHandler {
	return &SystemHandler{
		db:              db,
		progressService: progressService,
	}
}

func (h *SystemHandler) ListSystems(c *gin.Context) {
	category := c.Query("category")
	status := c.Query("status")
	search := c.Query("search")

	query := h.db.Model(&models.System{})

	if category != "" && category != "All" {
		query = query.Where("category = ?", category)
	}
	if status != "" && status != "All" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		query = query.Where("name LIKE ? OR code LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	var systems []models.System
	query.Order("created_at asc").Find(&systems)

	// Enrich counts
	for i := range systems {
		var modCount, taskCount, compCount int64
		h.db.Model(&models.Module{}).Where("system_id = ?", systems[i].ID).Count(&modCount)
		h.db.Model(&models.Task{}).Where("system_id = ?", systems[i].ID).Count(&taskCount)
		h.db.Model(&models.Task{}).Where("system_id = ? AND status = ?", systems[i].ID, "DONE").Count(&compCount)
		systems[i].ModulesCount = int(modCount)
		systems[i].TasksCount = int(taskCount)
		systems[i].CompletedTasks = int(compCount)
	}

	c.JSON(http.StatusOK, systems)
}

func (h *SystemHandler) GetSystemDetail(c *gin.Context) {
	id := c.Param("id")

	var system models.System
	err := h.db.Preload("Projects").
		Preload("Milestones", func(db *gorm.DB) *gorm.DB {
			return db.Order("target_date asc")
		}).
		Preload("Releases", func(db *gorm.DB) *gorm.DB {
			return db.Order("release_date desc")
		}).
		Preload("Documents").
		Preload("Risks").
		Preload("Issues").
		First(&system, "id = ?", id).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "System not found"})
		return
	}

	// Fetch modules with tasks and features
	var modules []models.Module
	h.db.Where("system_id = ?", id).Order("order_index asc").Preload("Features").Preload("Tasks").Find(&modules)
	system.Modules = modules

	// Calculate counts
	var modCount, taskCount, compCount int64
	h.db.Model(&models.Module{}).Where("system_id = ?", id).Count(&modCount)
	h.db.Model(&models.Task{}).Where("system_id = ?", id).Count(&taskCount)
	h.db.Model(&models.Task{}).Where("system_id = ? AND status = ?", id, "DONE").Count(&compCount)
	system.ModulesCount = int(modCount)
	system.TasksCount = int(taskCount)
	system.CompletedTasks = int(compCount)

	c.JSON(http.StatusOK, system)
}

func (h *SystemHandler) CreateSystem(c *gin.Context) {
	var input models.System
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "sys-" + uuid.New().String()[:8]
	}
	if input.TenantID == "" {
		input.TenantID = "t-cbi-corp"
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	if err := h.db.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create activity
	act := models.Activity{
		ID:          "act-" + uuid.New().String()[:8],
		SystemID:    input.ID,
		Type:        "system_created",
		Title:       "New System Added: " + input.Name,
		Description: "System " + input.Name + " (" + input.Code + ") registered into portfolio.",
		Actor:       "Admin",
		Timestamp:   "Just now",
		CreatedAt:   time.Now(),
	}
	h.db.Create(&act)

	ws.GlobalHub.BroadcastEvent("system_created", input)

	c.JSON(http.StatusCreated, input)
}

func (h *SystemHandler) UpdateSystem(c *gin.Context) {
	id := c.Param("id")
	var system models.System
	if err := h.db.First(&system, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "System not found"})
		return
	}

	var input models.System
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	system.Code = input.Code
	system.Name = input.Name
	system.Description = input.Description
	system.Category = input.Category
	system.Owner = input.Owner
	system.Status = input.Status
	system.RiskLevel = input.RiskLevel
	system.CurrentPhase = input.CurrentPhase
	system.CurrentMilestone = input.CurrentMilestone
	system.TargetCompletion = input.TargetCompletion
	if input.Progress >= 0 {
		system.Progress = input.Progress
	}
	if input.Color != "" {
		system.Color = input.Color
	}
	if input.Icon != "" {
		system.Icon = input.Icon
	}
	system.UpdatedAt = time.Now()

	h.db.Save(&system)

	// Log activity
	act := models.Activity{
		ID:          "act-" + uuid.New().String()[:8],
		SystemID:    system.ID,
		Type:        "system_updated",
		Title:       "System Updated: " + system.Name,
		Description: "Details and parameters for " + system.Name + " were modified.",
		Actor:       "Admin",
		Timestamp:   "Just now",
		CreatedAt:   time.Now(),
	}
	h.db.Create(&act)

	ws.GlobalHub.BroadcastEvent("system_updated", system)

	c.JSON(http.StatusOK, system)
}

func (h *SystemHandler) DeleteSystem(c *gin.Context) {
	id := c.Param("id")
	var system models.System
	if err := h.db.First(&system, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "System not found"})
		return
	}

	// Delete related child entities to maintain integrity
	h.db.Where("system_id = ?", id).Delete(&models.Module{})
	h.db.Where("system_id = ?", id).Delete(&models.Task{})
	h.db.Where("system_id = ?", id).Delete(&models.Milestone{})
	h.db.Where("system_id = ?", id).Delete(&models.Project{})
	h.db.Where("system_id = ?", id).Delete(&models.Risk{})
	h.db.Where("system_id = ?", id).Delete(&models.Issue{})
	h.db.Where("system_id = ?", id).Delete(&models.Release{})
	h.db.Where("system_id = ?", id).Delete(&models.Document{})

	if err := h.db.Delete(&system).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Log activity
	act := models.Activity{
		ID:          "act-" + uuid.New().String()[:8],
		SystemID:    id,
		Type:        "system_deleted",
		Title:       "System Deleted: " + system.Name,
		Description: "System " + system.Name + " (" + system.Code + ") was removed from the portfolio.",
		Actor:       "Admin",
		Timestamp:   "Just now",
		CreatedAt:   time.Now(),
	}
	h.db.Create(&act)

	ws.GlobalHub.BroadcastEvent("system_deleted", gin.H{"id": id})

	c.JSON(http.StatusOK, gin.H{"message": "System deleted successfully", "id": id})
}

func (h *SystemHandler) CreateModule(c *gin.Context) {
	var input models.Module
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "mod-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	if err := h.db.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.progressService.RecalculateSystemProgress(input.SystemID)
	ws.GlobalHub.BroadcastEvent("module_created", input)

	c.JSON(http.StatusCreated, input)
}

func (h *SystemHandler) DeleteModule(c *gin.Context) {
	id := c.Param("id")
	var module models.Module
	if err := h.db.First(&module, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Module not found"})
		return
	}

	systemID := module.SystemID

	// Cascade delete tasks and features for this module
	h.db.Where("module_id = ?", id).Delete(&models.Task{})
	h.db.Where("module_id = ?", id).Delete(&models.Feature{})

	if err := h.db.Delete(&module).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.progressService.RecalculateSystemProgress(systemID)
	ws.GlobalHub.BroadcastEvent("module_deleted", gin.H{"id": id, "system_id": systemID})

	c.JSON(http.StatusOK, gin.H{"message": "Module deleted successfully", "id": id, "system_id": systemID})
}

func (h *SystemHandler) DeleteAllModules(c *gin.Context) {
	systemID := c.Param("id")
	if systemID == "" {
		systemID = c.Query("system_id")
	}

	query := h.db.Model(&models.Module{})
	if systemID != "" {
		query = query.Where("system_id = ?", systemID)
	}

	var modules []models.Module
	query.Find(&modules)

	var moduleIDs []string
	for _, m := range modules {
		moduleIDs = append(moduleIDs, m.ID)
	}

	if len(moduleIDs) > 0 {
		h.db.Where("module_id IN ?", moduleIDs).Delete(&models.Task{})
		h.db.Where("module_id IN ?", moduleIDs).Delete(&models.Feature{})
		if systemID != "" {
			h.db.Where("system_id = ?", systemID).Delete(&models.Module{})
		} else {
			h.db.Where("1 = 1").Delete(&models.Module{})
		}
	}

	if systemID != "" {
		h.progressService.RecalculateSystemProgress(systemID)
	}

	ws.GlobalHub.BroadcastEvent("modules_cleared", gin.H{"deleted_count": len(modules), "system_id": systemID})
	c.JSON(http.StatusOK, gin.H{"message": "All modules deleted", "deleted_count": len(modules), "system_id": systemID})
}

func (h *SystemHandler) DeleteAllSystems(c *gin.Context) {
	var count int64
	h.db.Model(&models.System{}).Count(&count)

	// Cascade delete related data first
	h.db.Where("1 = 1").Delete(&models.Subtask{})
	h.db.Where("1 = 1").Delete(&models.Comment{})
	h.db.Where("1 = 1").Delete(&models.Feature{})
	h.db.Where("1 = 1").Delete(&models.Task{})
	h.db.Where("1 = 1").Delete(&models.Module{})
	h.db.Where("1 = 1").Delete(&models.Milestone{})
	h.db.Where("1 = 1").Delete(&models.RoadmapItem{})
	h.db.Where("1 = 1").Delete(&models.Release{})
	h.db.Where("1 = 1").Delete(&models.Document{})
	h.db.Where("1 = 1").Delete(&models.Risk{})
	h.db.Where("1 = 1").Delete(&models.Issue{})
	h.db.Where("1 = 1").Delete(&models.Project{})
	h.db.Where("1 = 1").Delete(&models.System{})

	ws.GlobalHub.BroadcastEvent("systems_cleared", gin.H{"deleted_count": count})
	c.JSON(http.StatusOK, gin.H{"message": "All systems deleted", "deleted_count": count})
}

