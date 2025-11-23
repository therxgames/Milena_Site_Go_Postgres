package database

import (
	"milena/internal/models"
)

func Migrate() error {
	err := DB.AutoMigrate(
		&models.User{},
		&models.ArtCategory{},
		&models.ArtMaterial{},
		&models.ArtMedium{},
		&models.ArtPackaging{},
		&models.ArtRarity{},
		&models.ArtStyle{},
	)

	return err
}
