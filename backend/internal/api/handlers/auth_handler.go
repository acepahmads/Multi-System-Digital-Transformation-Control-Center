package handlers

import (
	"net/http"

	"control-center-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	role := c.GetString("user_role")
	if role == "" {
		role = "Super Admin"
	}

	var user models.User
	if err := h.db.First(&user, "role = ?", role).Error; err != nil {
		h.db.First(&user)
	}

	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) ListUsers(c *gin.Context) {
	var users []models.User
	h.db.Find(&users)
	c.JSON(http.StatusOK, users)
}

func (h *AuthHandler) ListTenants(c *gin.Context) {
	var tenants []models.Tenant
	h.db.Find(&tenants)
	c.JSON(http.StatusOK, tenants)
}

func (h *AuthHandler) ListNotifications(c *gin.Context) {
	var notifs []models.Notification
	h.db.Order("created_at desc").Limit(15).Find(&notifs)
	c.JSON(http.StatusOK, notifs)
}

func (h *AuthHandler) MarkNotificationRead(c *gin.Context) {
	id := c.Param("id")
	h.db.Model(&models.Notification{}).Where("id = ?", id).Update("is_read", true)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
