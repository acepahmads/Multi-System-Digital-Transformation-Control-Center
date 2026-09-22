package service

import (
	"control-center-backend/internal/models"
	"gorm.io/gorm"
)

type ProgressService struct {
	db *gorm.DB
}

func NewProgressService(db *gorm.DB) *ProgressService {
	return &ProgressService{db: db}
}

// RecalculateTaskProgress updates a task's progress based on its subtasks (if any)
func (s *ProgressService) RecalculateTaskProgress(taskID string) (float64, error) {
	var subtasks []models.Subtask
	err := s.db.Where("task_id = ?", taskID).Find(&subtasks).Error
	if err != nil {
		return 0, err
	}

	if len(subtasks) == 0 {
		var task models.Task
		s.db.First(&task, "id = ?", taskID)
		return task.Progress, nil
	}

	completed := 0
	for _, sub := range subtasks {
		if sub.IsCompleted {
			completed++
		}
	}

	progress := (float64(completed) / float64(len(subtasks))) * 100.0

	// Also auto-update status if 100%
	updateFields := map[string]interface{}{
		"progress": progress,
	}
	if progress == 100.0 {
		updateFields["status"] = "DONE"
	} else if progress > 0 {
		updateFields["status"] = "IN PROGRESS"
	}

	s.db.Model(&models.Task{}).Where("id = ?", taskID).Updates(updateFields)

	return progress, nil
}

// RecalculateModuleProgress calculates module progress based on tasks
func (s *ProgressService) RecalculateModuleProgress(moduleID string) (float64, error) {
	var tasks []models.Task
	err := s.db.Where("module_id = ?", moduleID).Find(&tasks).Error
	if err != nil {
		return 0, err
	}

	if len(tasks) == 0 {
		return 0, nil
	}

	totalProgress := 0.0
	for _, t := range tasks {
		if t.Status == "DONE" {
			totalProgress += 100.0
		} else {
			totalProgress += t.Progress
		}
	}

	progress := totalProgress / float64(len(tasks))
	s.db.Model(&models.Module{}).Where("id = ?", moduleID).Update("progress", progress)

	// Trigger system recalculation
	var module models.Module
	if err := s.db.First(&module, "id = ?", moduleID).Error; err == nil {
		s.RecalculateSystemProgress(module.SystemID)
	}

	return progress, nil
}

// RecalculateSystemProgress rolls up progress from all modules of the system
func (s *ProgressService) RecalculateSystemProgress(systemID string) (float64, error) {
	var modules []models.Module
	err := s.db.Where("system_id = ?", systemID).Find(&modules).Error
	if err != nil {
		return 0, err
	}

	if len(modules) == 0 {
		s.db.Model(&models.System{}).Where("id = ?", systemID).Update("progress", 0)
		return 0, nil
	}

	totalProgress := 0.0
	for _, m := range modules {
		totalProgress += m.Progress
	}

	systemProgress := totalProgress / float64(len(modules))
	s.db.Model(&models.System{}).Where("id = ?", systemID).Update("progress", systemProgress)

	return systemProgress, nil
}
