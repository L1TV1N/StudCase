package db

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "final_studcase_backend/internal/models"
)

func Init(path string) (*gorm.DB, error) {
    gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
    if err != nil { return nil, err }
    return gdb, nil
}

func AutoMigrate(gdb *gorm.DB) error {
    return gdb.AutoMigrate(&models.User{}, &models.Profile{}, &models.Request{}, &models.Template{}, &models.Message{}, &models.AuditLog{})
}
