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

type ReleaseHandler struct {
	db *gorm.DB
}

func NewReleaseHandler(db *gorm.DB) *ReleaseHandler {
	return &ReleaseHandler{db: db}
}

func (h *ReleaseHandler) ListReleases(c *gin.Context) {
	systemID := c.Query("system_id")
	stage := c.Query("stage")

	query := h.db.Model(&models.Release{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if stage != "" && stage != "all" {
		query = query.Where("stage = ?", stage)
	}

	var releases []models.Release
	query.Order("created_at desc").Find(&releases)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range releases {
		releases[i].SystemName = sysMap[releases[i].SystemID]
	}

	c.JSON(http.StatusOK, releases)
}

func (h *ReleaseHandler) CreateRelease(c *gin.Context) {
	var input models.Release
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "rel-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("release_created", input)

	c.JSON(http.StatusCreated, input)
}

func (h *ReleaseHandler) UpdateReleaseStage(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Stage  string `json:"stage"`  // Development, QA, UAT, Approved, Production
		Status string `json:"status"` // Scheduled, In Progress, Released
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var release models.Release
	if err := h.db.First(&release, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Release not found"})
		return
	}

	release.Stage = req.Stage
	if req.Status != "" {
		release.Status = req.Status
	}
	release.UpdatedAt = time.Now()
	h.db.Save(&release)

	ws.GlobalHub.BroadcastEvent("release_stage_changed", release)

	c.JSON(http.StatusOK, release)
}

func (h *ReleaseHandler) DeleteRelease(c *gin.Context) {
	id := c.Param("id")
	var release models.Release
	if err := h.db.First(&release, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Release not found"})
		return
	}

	if err := h.db.Delete(&release).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ws.GlobalHub.BroadcastEvent("release_deleted", gin.H{"id": id})
	c.JSON(http.StatusOK, gin.H{"message": "Release deleted successfully", "id": id})
}

func (h *ReleaseHandler) DeleteAllReleases(c *gin.Context) {
	systemID := c.Query("system_id")
	query := h.db.Model(&models.Release{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}

	var count int64
	query.Count(&count)

	if systemID != "" && systemID != "all" {
		h.db.Where("system_id = ?", systemID).Delete(&models.Release{})
	} else {
		h.db.Where("1 = 1").Delete(&models.Release{})
	}

	ws.GlobalHub.BroadcastEvent("releases_cleared", gin.H{"deleted_count": count})
	c.JSON(http.StatusOK, gin.H{"message": "All releases deleted", "deleted_count": count})
}
