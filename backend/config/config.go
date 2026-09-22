package config

import (
	"os"
)

type Config struct {
	Port      string
	DBType    string // "sqlite" or "mysql"
	DBDSN     string
	JWTSecret string
	Env       string
}

func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbType := os.Getenv("DB_TYPE")
	if dbType == "" {
		// Default to sqlite for instant zero-config startup
		dbType = "sqlite"
	}

	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		if dbType == "mysql" {
			dbDSN = "root:password@tcp(127.0.0.1:3306)/control_center?charset=utf8mb4&parseTime=True&loc=Local"
		} else {
			dbDSN = "control_center.db"
		}
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "digital-transformation-control-center-secret-key-2026"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	return &Config{
		Port:      port,
		DBType:    dbType,
		DBDSN:     dbDSN,
		JWTSecret: jwtSecret,
		Env:       env,
	}
}
