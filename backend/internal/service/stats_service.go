package service

import (
	"control-center-backend/internal/models"
	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

type PortfolioStats struct {
	TotalSystems       int64   `json:"total_systems"`
	ActiveProjects     int64   `json:"active_projects"`
	TotalTasks         int64   `json:"total_tasks"`
	CompletedTasks     int64   `json:"completed_tasks"`
	OverallProgress    float64 `json:"overall_progress"`
	CriticalIssues     int64   `json:"critical_issues"`
	CriticalRisks      int64   `json:"critical_risks"`
	TotalMilestones    int64   `json:"total_milestones"`
	UpcomingMilestones int64   `json:"upcoming_milestones"`
	TotalReleases      int64   `json:"total_releases"`
	TotalDocuments     int64   `json:"total_documents"`
	AtRiskProjects     int64   `json:"at_risk_projects"`

	// Health Breakdown
	HealthOnTrack int64 `json:"health_on_track"`
	HealthAtRisk  int64 `json:"health_at_risk"`
	HealthBlocked int64 `json:"health_blocked"`

	// Category counts
	SystemsByCategory map[string]int `json:"systems_by_category"`
}

func (s *StatsService) GetPortfolioStats() (*PortfolioStats, error) {
	stats := &PortfolioStats{
		SystemsByCategory: make(map[string]int),
	}

	// 1. Total systems
	s.db.Model(&models.System{}).Count(&stats.TotalSystems)

	// 2. Active projects
	s.db.Model(&models.Project{}).Where("status != ?", "COMPLETED").Count(&stats.ActiveProjects)

	// 3. Total tasks and completed
	s.db.Model(&models.Task{}).Count(&stats.TotalTasks)
	s.db.Model(&models.Task{}).Where("status = ?", "DONE").Count(&stats.CompletedTasks)

	// 4. Critical issues and risks
	s.db.Model(&models.Issue{}).Where("severity = ? AND status != ?", "Critical", "CLOSED").Count(&stats.CriticalIssues)
	s.db.Model(&models.Risk{}).Where("(impact = ? OR severity = ?) AND status != ?", "Critical", "Critical", "Closed").Count(&stats.CriticalRisks)

	// 5. At risk & health breakdown
	s.db.Model(&models.System{}).Where("status = ?", "ON TRACK").Count(&stats.HealthOnTrack)
	s.db.Model(&models.System{}).Where("status = ?", "AT RISK").Count(&stats.HealthAtRisk)
	s.db.Model(&models.System{}).Where("status = ?", "BLOCKED").Count(&stats.HealthBlocked)
	stats.AtRiskProjects = stats.HealthAtRisk

	// 6. Milestones
	s.db.Model(&models.Milestone{}).Count(&stats.TotalMilestones)
	s.db.Model(&models.Milestone{}).Where("status != ?", "Completed").Count(&stats.UpcomingMilestones)

	// 7. Releases
	s.db.Model(&models.Release{}).Count(&stats.TotalReleases)

	// 8. Documents
	s.db.Model(&models.Document{}).Count(&stats.TotalDocuments)

	// 9. Overall progress
	var systems []models.System
	s.db.Select("progress, category").Find(&systems)
	if len(systems) > 0 {
		var sum float64
		for _, sys := range systems {
			sum += sys.Progress
			stats.SystemsByCategory[sys.Category]++
		}
		stats.OverallProgress = sum / float64(len(systems))
	}

	return stats, nil
}
