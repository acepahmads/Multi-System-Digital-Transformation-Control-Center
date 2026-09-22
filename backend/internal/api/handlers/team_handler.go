package handlers

import (
	"net/http"

	"control-center-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TeamHandler struct {
	db *gorm.DB
}

func NewTeamHandler(db *gorm.DB) *TeamHandler {
	return &TeamHandler{db: db}
}

func (h *TeamHandler) ListTeamMembers(c *gin.Context) {
	team := c.Query("team")
	query := h.db.Model(&models.TeamMember{})
	if team != "" && team != "all" {
		query = query.Where("team = ?", team)
	}

	var members []models.TeamMember
	query.Order("workload desc").Find(&members)

	// Dynamically calculate active tasks for each member if any task has their name as owner
	for i := range members {
		var activeCount int64
		var compCount int64
		h.db.Model(&models.Task{}).Where("owner = ? AND status != ?", members[i].Name, "DONE").Count(&activeCount)
		h.db.Model(&models.Task{}).Where("owner = ? AND status = ?", members[i].Name, "DONE").Count(&compCount)
		if activeCount > 0 {
			members[i].ActiveTasks = int(activeCount)
		}
		if compCount > 0 {
			members[i].CompletedTasks = int(compCount)
		}
	}

	c.JSON(http.StatusOK, members)
}
