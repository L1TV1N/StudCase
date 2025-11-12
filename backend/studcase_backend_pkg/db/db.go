package db

import (
	"log"
	"os"
	"studcase_pkg/models"

	"gorm.io/gorm"
	"github.com/glebarez/sqlite"
)

func InitDB(path string) *gorm.DB {
	if path == "" {
		path = "data/studcase.db"
	}
	_ = os.MkdirAll("data", 0755)
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to open db:", err)
	}
	if err := gdb.AutoMigrate(&models.User{}, &models.Profile{}, &models.RequestModel{}, &models.Template{}, &models.AuditLog{}); err != nil {
		log.Fatal("migrate:", err)
	}
	return gdb
}
