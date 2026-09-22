package api

import (
	"control-center-backend/internal/api/handlers"
	"control-center-backend/internal/api/middleware"
	"control-center-backend/internal/api/ws"
	"control-center-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Global Middlewares
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.TenantAndRoleMiddleware())

	// Initialize Services
	progressService := service.NewProgressService(db)
	statsService := service.NewStatsService(db)

	// Initialize Handlers
	dashHandler := handlers.NewDashboardHandler(db, statsService)
	systemHandler := handlers.NewSystemHandler(db, progressService)
	taskHandler := handlers.NewTaskHandler(db, progressService)
	milestoneHandler := handlers.NewMilestoneHandler(db)
	riskIssueHandler := handlers.NewRiskIssueHandler(db)
	teamHandler := handlers.NewTeamHandler(db)
	releaseHandler := handlers.NewReleaseHandler(db)
	documentHandler := handlers.NewDocumentHandler(db)
	authHandler := handlers.NewAuthHandler(db)
	reportHandler := handlers.NewReportHandler(db)

	// API v1 Routes
	v1 := r.Group("/api/v1")
	{
		// WebSocket endpoint
		v1.GET("/ws", ws.HandleWebSocket)

		// Health Check
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "service": "control-center-backend"})
		})

		// Dashboard & Portfolio overview
		v1.GET("/dashboard/stats", dashHandler.GetStats)
		v1.GET("/dashboard/overview", dashHandler.GetHomeOverview)

		// Systems
		v1.GET("/systems", systemHandler.ListSystems)
		v1.POST("/systems", systemHandler.CreateSystem)
		v1.DELETE("/systems/delete-all", systemHandler.DeleteAllSystems)
		v1.POST("/systems/delete-all", systemHandler.DeleteAllSystems)
		v1.GET("/systems/:id", systemHandler.GetSystemDetail)
		v1.PUT("/systems/:id", systemHandler.UpdateSystem)
		v1.DELETE("/systems/:id", systemHandler.DeleteSystem)
		v1.POST("/systems/:id/delete", systemHandler.DeleteSystem)
		v1.POST("/modules", systemHandler.CreateModule)
		v1.DELETE("/modules/:id", systemHandler.DeleteModule)
		v1.POST("/modules/:id/delete", systemHandler.DeleteModule)
		v1.DELETE("/systems/:id/modules/delete-all", systemHandler.DeleteAllModules)
		v1.POST("/systems/:id/modules/delete-all", systemHandler.DeleteAllModules)
		v1.DELETE("/modules/delete-all", systemHandler.DeleteAllModules)
		v1.POST("/modules/delete-all", systemHandler.DeleteAllModules)

		// Tasks & Kanban
		v1.GET("/tasks", taskHandler.ListTasks)
		v1.POST("/tasks", taskHandler.CreateTask)
		v1.DELETE("/tasks/delete-all", taskHandler.DeleteAllTasks)
		v1.POST("/tasks/delete-all", taskHandler.DeleteAllTasks)
		v1.GET("/tasks/:id", taskHandler.GetTaskDetail)
		v1.PUT("/tasks/:id", taskHandler.UpdateTask)
		v1.PUT("/tasks/:id/status", taskHandler.UpdateTaskStatus)
		v1.DELETE("/tasks/:id", taskHandler.DeleteTask)
		v1.POST("/tasks/:id/delete", taskHandler.DeleteTask)
		v1.POST("/tasks/:id/subtasks", taskHandler.AddSubtask)
		v1.PUT("/subtasks/:subtaskId/toggle", taskHandler.ToggleSubtask)
		v1.DELETE("/subtasks/:subtaskId", taskHandler.DeleteSubtask)
		v1.POST("/tasks/:id/comments", taskHandler.AddComment)

		// Milestones & Roadmaps
		v1.GET("/milestones", milestoneHandler.ListMilestones)
		v1.POST("/milestones", milestoneHandler.CreateMilestone)
		v1.DELETE("/milestones/delete-all", milestoneHandler.DeleteAllMilestones)
		v1.POST("/milestones/delete-all", milestoneHandler.DeleteAllMilestones)
		v1.PUT("/milestones/:id", milestoneHandler.UpdateMilestone)
		v1.DELETE("/milestones/:id", milestoneHandler.DeleteMilestone)
		v1.POST("/milestones/:id/delete", milestoneHandler.DeleteMilestone)
		v1.GET("/roadmaps", milestoneHandler.ListRoadmaps)
		v1.POST("/roadmaps", milestoneHandler.CreateRoadmap)
		v1.DELETE("/roadmaps/delete-all", milestoneHandler.DeleteAllRoadmaps)
		v1.POST("/roadmaps/delete-all", milestoneHandler.DeleteAllRoadmaps)
		v1.PUT("/roadmaps/:id", milestoneHandler.UpdateRoadmap)
		v1.DELETE("/roadmaps/:id", milestoneHandler.DeleteRoadmap)
		v1.POST("/roadmaps/:id/delete", milestoneHandler.DeleteRoadmap)

		// Risks & Issues
		v1.GET("/risks", riskIssueHandler.ListRisks)
		v1.POST("/risks", riskIssueHandler.CreateRisk)
		v1.GET("/issues", riskIssueHandler.ListIssues)
		v1.POST("/issues", riskIssueHandler.CreateIssue)
		v1.PUT("/issues/:id/status", riskIssueHandler.UpdateIssueStatus)

		// Team & Workload
		v1.GET("/team", teamHandler.ListTeamMembers)

		// Releases
		v1.GET("/releases", releaseHandler.ListReleases)
		v1.POST("/releases", releaseHandler.CreateRelease)
		v1.DELETE("/releases/delete-all", releaseHandler.DeleteAllReleases)
		v1.POST("/releases/delete-all", releaseHandler.DeleteAllReleases)
		v1.PUT("/releases/:id/stage", releaseHandler.UpdateReleaseStage)
		v1.DELETE("/releases/:id", releaseHandler.DeleteRelease)
		v1.POST("/releases/:id/delete", releaseHandler.DeleteRelease)

		// Documents
		v1.GET("/documents", documentHandler.ListDocuments)
		v1.POST("/documents", documentHandler.CreateDocument)
		v1.DELETE("/documents/delete-all", documentHandler.DeleteAllDocuments)
		v1.POST("/documents/delete-all", documentHandler.DeleteAllDocuments)
		v1.DELETE("/documents/:id", documentHandler.DeleteDocument)
		v1.POST("/documents/:id/delete", documentHandler.DeleteDocument)

		// Auth, Tenants & Notifications
		v1.GET("/auth/me", authHandler.GetCurrentUser)
		v1.GET("/auth/users", authHandler.ListUsers)
		v1.GET("/tenants", authHandler.ListTenants)
		v1.GET("/notifications", authHandler.ListNotifications)
		v1.PUT("/notifications/:id/read", authHandler.MarkNotificationRead)

		// Reports & Export
		v1.GET("/reports/export-systems", reportHandler.ExportSystemsCSV)
		v1.GET("/reports/export-tasks", reportHandler.ExportTasksCSV)
	}

	return r
}
