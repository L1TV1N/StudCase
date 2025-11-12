package seed

import (
    "time"
    "final_studcase_backend/internal/models"
    "gorm.io/gorm"
    "golang.org/x/crypto/bcrypt"
)

func Seed(gdb *gorm.DB) error {
    var cnt int64
    gdb.Model(&models.User{}).Count(&cnt)
    if cnt == 0 {
        hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
        u := models.User{Email:"admin@local", PasswordHash:string(hash), Role:"admin", CreatedAt:time.Now(), UpdatedAt:time.Now()}
        gdb.Create(&u)
        gdb.Create(&models.Profile{UserID:u.ID, FullName:"Супер Админ", CreatedAt:time.Now(), UpdatedAt:time.Now()})
        gdb.Create(&models.Template{Name:"Справка", TemplateText:"Прошу выдать справку...", CreatedAt:time.Now()})
    }
    return nil
}
