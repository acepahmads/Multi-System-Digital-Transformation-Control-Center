package handlers

import (
	"net/http"
	"time"

	"control-center-backend/internal/api/ws"
	"control-center-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MilestoneHandler struct {
	db *gorm.DB
}

func NewMilestoneHandler(db *gorm.DB) *MilestoneHandler {
	return &MilestoneHandler{db: db}
}

func (h *MilestoneHandler) ListMilestones(c *gin.Context) {
	systemID := c.Query("system_id")
	status := c.Query("status")

	query := h.db.Model(&models.Milestone{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	var milestones []models.Milestone
	query.Order("target_date asc").Find(&milestones)

	// Enrich system name
	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range milestones {
		milestones[i].SystemName = sysMap[milestones[i].SystemID]
	}

	c.JSON(http.StatusOK, milestones)
}

func (h *MilestoneHandler) CreateMilestone(c *gin.Context) {
	var input models.Milestone
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "mls-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("milestone_created", input)
	c.JSON(http.StatusCreated, input)
}

func (h *MilestoneHandler) ListRoadmaps(c *gin.Context) {
	systemID := c.Query("system_id")
	query := h.db.Model(&models.RoadmapItem{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}

	var roadmaps []models.RoadmapItem
	query.Order("start_month asc").Find(&roadmaps)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range roadmaps {
		roadmaps[i].SystemName = sysMap[roadmaps[i].SystemID]
	}

	c.JSON(http.StatusOK, roadmaps)
}

func (h *MilestoneHandler) UpdateMilestone(c *gin.Context) {
	id := c.Param("id")
	var mls models.Milestone
	if err := h.db.First(&mls, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Milestone not found"})
		return
	}

	var input models.Milestone
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mls.Name = input.Name
	mls.Description = input.Description
	mls.TargetDate = input.TargetDate
	mls.Status = input.Status
	mls.Progress = input.Progress
	mls.Owner = input.Owner
	if input.RelatedSystem != "" {
		mls.RelatedSystem = input.RelatedSystem
	}
	if input.SystemID != "" {
		mls.SystemID = input.SystemID
	}
	mls.UpdatedAt = time.Now()

	h.db.Save(&mls)
	ws.GlobalHub.BroadcastEvent("milestone_updated", mls)
	c.JSON(http.StatusOK, mls)
}

func (h *MilestoneHandler) DeleteMilestone(c *gin.Context) {
	id := c.Param("id")
	var mls models.Milestone
	if err := h.db.First(&mls, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Milestone not found"})
		return
	}

	h.db.Delete(&mls)
	ws.GlobalHub.BroadcastEvent("milestone_deleted", gin.H{"id": id})
	c.JSON(http.StatusOK, gin.H{"message": "Milestone deleted", "id": id})
}

func (h *MilestoneHandler) CreateRoadmap(c *gin.Context) {
	var input models.RoadmapItem
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "rd-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("roadmap_created", input)
	c.JSON(http.StatusCreated, input)
}

func (h *MilestoneHandler) UpdateRoadmap(c *gin.Context) {
	id := c.Param("id")
	var rd models.RoadmapItem
	if err := h.db.First(&rd, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Roadmap item not found"})
		return
	}

	var input models.RoadmapItem
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rd.Name = input.Name
	rd.Phase = input.Phase
	rd.Quarter = input.Quarter
	rd.StartMonth = input.StartMonth
	rd.EndMonth = input.EndMonth
	rd.Progress = input.Progress
	rd.Status = input.Status
	if input.SystemID != "" {
		rd.SystemID = input.SystemID
	}
	rd.UpdatedAt = time.Now()

	h.db.Save(&rd)
	ws.GlobalHub.BroadcastEvent("roadmap_updated", rd)
	c.JSON(http.StatusOK, rd)
}

func (h *MilestoneHandler) DeleteRoadmap(c *gin.Context) {
	id := c.Param("id")
	var rd models.RoadmapItem
	if err := h.db.First(&rd, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Roadmap item not found"})
		return
	}

	h.db.Delete(&rd)
	ws.GlobalHub.BroadcastEvent("roadmap_deleted", gin.H{"id": id})
	c.JSON(http.StatusOK, gin.H{"message": "Roadmap item deleted", "id": id})
}

func (h *MilestoneHandler) DeleteAllMilestones(c *gin.Context) {
	systemID := c.Query("system_id")

	var count int64
	q := h.db.Model(&models.Milestone{})
	if systemID != "" && systemID != "all" {
		q = q.Where("system_id = ?", systemID)
	}
	q.Count(&count)

	if systemID != "" && systemID != "all" {
		h.db.Where("system_id = ?", systemID).Delete(&models.Milestone{})
	} else {
		h.db.Where("1 = 1").Delete(&models.Milestone{})
	}

	ws.GlobalHub.BroadcastEvent("milestones_cleared", gin.H{"deleted_count": count, "system_id": systemID})
	c.JSON(http.StatusOK, gin.H{"message": "All milestones deleted", "deleted_count": count})
}

func (h *MilestoneHandler) DeleteAllRoadmaps(c *gin.Context) {
	systemID := c.Query("system_id")

	var count int64
	q := h.db.Model(&models.RoadmapItem{})
	if systemID != "" && systemID != "all" {
		q = q.Where("system_id = ?", systemID)
	}
	q.Count(&count)

	if systemID != "" && systemID != "all" {
		h.db.Where("system_id = ?", systemID).Delete(&models.RoadmapItem{})
	} else {
		h.db.Where("1 = 1").Delete(&models.RoadmapItem{})
	}

	ws.GlobalHub.BroadcastEvent("roadmaps_cleared", gin.H{"deleted_count": count, "system_id": systemID})
	c.JSON(http.StatusOK, gin.H{"message": "All roadmap items deleted", "deleted_count": count})
}

