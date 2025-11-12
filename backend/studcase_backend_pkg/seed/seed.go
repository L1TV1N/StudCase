package seed

import (
	"time"
	"studcase_pkg/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	var c int64
	db.Model(&models.Template{}).Count(&c)
	if c == 0 {
		db.Create(&models.Template{Name: "Справка", Text: "Текст справки", CreatedAt: time.Now()})
		db.Create(&models.Template{Name: "Академотпуск", Text: "Заявление на академ", CreatedAt: time.Now()})
		db.Create(&models.Template{Name: "Общежитие", Text: "Прошу предоставить общежитие", CreatedAt: time.Now()})
	}
	db.Model(&models.User{}).Where("role = ?", "superadmin").Count(&c)
	if c == 0 {
		pw, _ := bcrypt.GenerateFromPassword([]byte("adminpass"), bcrypt.DefaultCost)
		u := models.User{
			Email:        "admin@local",
			PasswordHash: string(pw),
			Role:         "superadmin",
			IsConfirmed:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&u)
		db.Create(&models.Profile{UserID: u.ID, FullName: "Super Admin", CreatedAt: time.Now(), UpdatedAt: time.Now()})
	}
}
