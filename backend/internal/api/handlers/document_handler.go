package handlers

import (
	"net/http"
	"time"

	"control-center-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentHandler struct {
	db *gorm.DB
}

func NewDocumentHandler(db *gorm.DB) *DocumentHandler {
	return &DocumentHandler{db: db}
}

func (h *DocumentHandler) ListDocuments(c *gin.Context) {
	systemID := c.Query("system_id")
	docType := c.Query("type")

	query := h.db.Model(&models.Document{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}
	if docType != "" && docType != "all" {
		query = query.Where("type = ?", docType)
	}

	var docs []models.Document
	query.Order("updated_at desc").Find(&docs)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}
	for i := range docs {
		docs[i].SystemName = sysMap[docs[i].SystemID]
	}

	c.JSON(http.StatusOK, docs)
}

func (h *DocumentHandler) CreateDocument(c *gin.Context) {
	var input models.Document
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		input.ID = "doc-" + uuid.New().String()[:8]
	}
	input.UpdatedAt = time.Now()

	h.db.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func (h *DocumentHandler) DeleteDocument(c *gin.Context) {
	id := c.Param("id")
	var doc models.Document
	if err := h.db.First(&doc, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	if err := h.db.Delete(&doc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document deleted successfully", "id": id})
}

func (h *DocumentHandler) DeleteAllDocuments(c *gin.Context) {
	systemID := c.Query("system_id")
	query := h.db.Model(&models.Document{})
	if systemID != "" && systemID != "all" {
		query = query.Where("system_id = ?", systemID)
	}

	var count int64
	query.Count(&count)

	if systemID != "" && systemID != "all" {
		h.db.Where("system_id = ?", systemID).Delete(&models.Document{})
	} else {
		h.db.Where("1 = 1").Delete(&models.Document{})
	}

	c.JSON(http.StatusOK, gin.H{"message": "All documents deleted", "deleted_count": count})
}
