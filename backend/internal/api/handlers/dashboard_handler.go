package handlers

import (
	"net/http"

	"control-center-backend/internal/models"
	"control-center-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	db           *gorm.DB
	statsService *service.StatsService
}

func NewDashboardHandler(db *gorm.DB, statsService *service.StatsService) *DashboardHandler {
	return &DashboardHandler{
		db:           db,
		statsService: statsService,
	}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	stats, err := h.statsService.GetPortfolioStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *DashboardHandler) GetHomeOverview(c *gin.Context) {
	stats, _ := h.statsService.GetPortfolioStats()

	var systems []models.System
	h.db.Order("progress desc").Find(&systems)

	// Enrich system task counts
	for i := range systems {
		var modCount int64
		var taskCount int64
		var completedCount int64
		h.db.Model(&models.Module{}).Where("system_id = ?", systems[i].ID).Count(&modCount)
		h.db.Model(&models.Task{}).Where("system_id = ?", systems[i].ID).Count(&taskCount)
		h.db.Model(&models.Task{}).Where("system_id = ? AND status = ?", systems[i].ID, "DONE").Count(&completedCount)
		systems[i].ModulesCount = int(modCount)
		systems[i].TasksCount = int(taskCount)
		systems[i].CompletedTasks = int(completedCount)
	}

	var milestones []models.Milestone
	h.db.Where("status != ?", "Completed").Order("target_date asc").Limit(6).Find(&milestones)

	var activities []models.Activity
	h.db.Order("created_at desc").Limit(8).Find(&activities)

	var issues []models.Issue
	h.db.Where("severity = ? AND status != ?", "Critical", "CLOSED").Limit(5).Find(&issues)

	c.JSON(http.StatusOK, gin.H{
		"stats":            stats,
		"systems":          systems,
		"milestones":       milestones,
		"recent_activity": activities,
		"critical_issues":  issues,
	})
}
