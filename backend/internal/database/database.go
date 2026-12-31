package database

import (
	"fmt"
	"log"

	chatDomain "thothix-backend/internal/chat/domain"
	"thothix-backend/internal/config"
	messageDomain "thothix-backend/internal/message/domain"
	projectDomain "thothix-backend/internal/project/domain"
	sharedModels "thothix-backend/internal/shared/models"
	userDomain "thothix-backend/internal/users/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Initialize(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	var logLevel logger.LogLevel
	if cfg.Environment == "development" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully")
	return db, nil
}

func Migrate(db *gorm.DB) error {
	log.Println("Running database migrations...")
	err := db.Transaction(func(tx *gorm.DB) error {
		return tx.AutoMigrate(
			&userDomain.User{},
			&projectDomain.Project{},
			&projectDomain.ProjectMember{},
			&chatDomain.Channel{},
			&chatDomain.ChannelMember{},
			&messageDomain.Message{},
			&messageDomain.File{},
			&sharedModels.UserRole{},
		)
	})
	if err != nil {
		return err
	}
	log.Println("✅ Database migration completed successfully")
	return nil
}
