package postgres

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// just postgres via gorm
func New(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
