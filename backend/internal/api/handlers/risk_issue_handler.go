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

type RiskIssueHandler struct {
	db *gorm.DB
}

func NewRiskIssueHandler(db *gorm.DB) *RiskIssueHandler {
	return &RiskIssueHandler{db: db}
}

// ListRisks returns all risks with optional filtering
func (h *RiskIssueHandler) ListRisks(c *gin.Context) {
	systemID := c.Query("system_id")
	severity := c.Query("severity")
	status := c.Query("status")

	query := h.db.Model(&models.Risk{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if severity != "" && severity != "all" {
		query = query.Where("severity = ?", severity)
	}
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	var risks []models.Risk
	query.Order("created_at desc").Find(&risks)

	// Enrich system names
	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range risks {
		risks[i].SystemName = sysMap[risks[i].SystemID]
	}

	// Severity counts summary
	var criticalCount, highCount, mediumCount, lowCount int64
	h.db.Model(&models.Risk{}).Where("severity = ?", "Critical").Count(&criticalCount)
	h.db.Model(&models.Risk{}).Where("severity = ?", "High").Count(&highCount)
	h.db.Model(&models.Risk{}).Where("severity = ?", "Medium").Count(&mediumCount)
	h.db.Model(&models.Risk{}).Where("severity = ?", "Low").Count(&lowCount)

	c.JSON(http.StatusOK, gin.H{
		"risks": risks,
		"counts": gin.H{
			"critical": criticalCount,
			"high":     highCount,
			"medium":   mediumCount,
			"low":      lowCount,
		},
	})
}

// CreateRisk records a new prospective risk
func (h *RiskIssueHandler) CreateRisk(c *gin.Context) {
	var input models.Risk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "rsk-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("risk_created", input)

	c.JSON(http.StatusCreated, input)
}

// ListIssues returns all active issues with filter
func (h *RiskIssueHandler) ListIssues(c *gin.Context) {
	systemID := c.Query("system_id")
	severity := c.Query("severity")
	status := c.Query("status")

	query := h.db.Model(&models.Issue{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if severity != "" && severity != "all" {
		query = query.Where("severity = ?", severity)
	}
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	var issues []models.Issue
	query.Order("created_at desc").Find(&issues)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range issues {
		issues[i].SystemName = sysMap[issues[i].SystemID]
	}

	// Status counts summary
	var openCount, inProgressCount, blockedCount, resolvedCount, closedCount int64
	h.db.Model(&models.Issue{}).Where("status = ?", "OPEN").Count(&openCount)
	h.db.Model(&models.Issue{}).Where("status = ?", "IN PROGRESS").Count(&inProgressCount)
	h.db.Model(&models.Issue{}).Where("status = ?", "BLOCKED").Count(&blockedCount)
	h.db.Model(&models.Issue{}).Where("status = ?", "RESOLVED").Count(&resolvedCount)
	h.db.Model(&models.Issue{}).Where("status = ?", "CLOSED").Count(&closedCount)

	c.JSON(http.StatusOK, gin.H{
		"issues": issues,
		"counts": gin.H{
			"open":        openCount,
			"in_progress": inProgressCount,
			"blocked":     blockedCount,
			"resolved":    resolvedCount,
			"closed":      closedCount,
		},
	})
}

// CreateIssue records a new issue
func (h *RiskIssueHandler) CreateIssue(c *gin.Context) {
	var input models.Issue
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "iss-" + uuid.New().String()[:8]
	}
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()
	if input.CreatedDate == "" {
		input.CreatedDate = time.Now().Format("2006-01-02")
	}

	h.db.Create(&input)
	ws.GlobalHub.BroadcastEvent("issue_created", input)

	c.JSON(http.StatusCreated, input)
}

// UpdateIssueStatus changes issue status (e.g. to RESOLVED or CLOSED)
func (h *RiskIssueHandler) UpdateIssueStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status     string `json:"status"`
		Resolution string `json:"resolution"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var issue models.Issue
	if err := h.db.First(&issue, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Issue not found"})
		return
	}

	issue.Status = req.Status
	if req.Resolution != "" {
		issue.Resolution = req.Resolution
	}
	issue.UpdatedAt = time.Now()
	h.db.Save(&issue)

	ws.GlobalHub.BroadcastEvent("issue_updated", issue)

	c.JSON(http.StatusOK, issue)
}
