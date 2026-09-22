package handlers

import (
	"encoding/csv"
	"fmt"

	"control-center-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReportHandler struct {
	db *gorm.DB
}

func NewReportHandler(db *gorm.DB) *ReportHandler {
	return &ReportHandler{db: db}
}

func (h *ReportHandler) ExportSystemsCSV(c *gin.Context) {
	var systems []models.System
	h.db.Find(&systems)

	c.Header("Content-Disposition", "attachment; filename=portfolio_systems_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	// Header
	writer.Write([]string{"Code", "System Name", "Category", "Status", "Progress", "Risk Level", "Current Phase", "Owner", "Target Date"})

	for _, s := range systems {
		writer.Write([]string{
			s.Code,
			s.Name,
			s.Category,
			s.Status,
			fmt.Sprintf("%.1f%%", s.Progress),
			s.RiskLevel,
			s.CurrentPhase,
			s.Owner,
			s.TargetCompletion,
		})
	}
}

func (h *ReportHandler) ExportTasksCSV(c *gin.Context) {
	var tasks []models.Task
	h.db.Find(&tasks)

	var systems []models.System
	h.db.Select("id, name").Find(&systems)
	sysMap := make(map[string]string)
	for _, s := range systems {
		sysMap[s.ID] = s.Name
	}

	c.Header("Content-Disposition", "attachment; filename=tasks_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	writer.Write([]string{"Task ID", "System", "Title", "Priority", "Status", "Progress", "Owner", "Due Date", "Branch"})

	for _, t := range tasks {
		writer.Write([]string{
			t.ID,
			sysMap[t.SystemID],
			t.Title,
			t.Priority,
			t.Status,
			fmt.Sprintf("%.0f%%", t.Progress),
			t.Owner,
			t.DueDate,
			t.GitBranch,
		})
	}
}
