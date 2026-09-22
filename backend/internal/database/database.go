package database

import (
	"log"

	"control-center-backend/config"
	"control-center-backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	if cfg.DBType == "mysql" {
		log.Printf("Connecting to MySQL: %s", cfg.DBDSN)
		dialector = mysql.Open(cfg.DBDSN)
	} else {
		log.Printf("Connecting to SQLite (local): %s", cfg.DBDSN)
		dialector = sqlite.Open(cfg.DBDSN)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		if cfg.DBType == "mysql" {
			log.Printf("MySQL connection failed: %v. Falling back to local SQLite database (control_center.db)", err)
			sqliteDialector := sqlite.Open("control_center.db")
			db, err = gorm.Open(sqliteDialector, &gorm.Config{
				Logger: logger.Default.LogMode(logger.Warn),
			})
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	DB = db

	// Auto-migrate tables
	err = db.AutoMigrate(
		&models.Tenant{},
		&models.User{},
		&models.System{},
		&models.Project{},
		&models.Module{},
		&models.Feature{},
		&models.Task{},
		&models.Subtask{},
		&models.Milestone{},
		&models.RoadmapItem{},
		&models.Risk{},
		&models.Issue{},
		&models.TeamMember{},
		&models.Release{},
		&models.Document{},
		&models.Comment{},
		&models.Activity{},
		&models.Notification{},
	)
	if err != nil {
		log.Printf("AutoMigrate warning/error: %v", err)
	}

	// Seed realistic demo data if database is empty
	SeedData(db)

	return db, nil
}
