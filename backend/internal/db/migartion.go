package db

import (
	"activity-tracker/internal/models"
	"log"
)

func Migrate() error {
	modelsToMigrate := []interface{}{
		&models.User{},
		&models.MorningRoutine{},
		&models.FoodLog{},
		&models.ActivityTarget{},
		&models.Course{},
		&models.JobApplication{},
		&models.SyncQueue{},
	}

	for _, model := range modelsToMigrate {
		if err := DB.AutoMigrate(model); err != nil {
			return err
		}
	}

	log.Println("✅ All migrations completed")
	return nil
}
