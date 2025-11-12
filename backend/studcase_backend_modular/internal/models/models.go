package models

import "time"

type User struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    Email string ` + "`gorm:"uniqueIndex;size:255"`" + `
    PasswordHash string ` + "`gorm:"size:255"`" + `
    Role string ` + "`gorm:"size:50"`" + `
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Profile struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    UserID uint ` + "`gorm:"index"`" + `
    FullName string
    StudentID string
    Faculty string
    Course string
    GroupName string
    Phone string
    Avatar string
    Verified bool
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Request struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    UserID uint ` + "`gorm:"index"`" + `
    Type string
    Text string ` + "`gorm:"type:text"`" + `
    Status string ` + "`gorm:"size:50"`" + `
    AdminComment string ` + "`gorm:"type:text"`" + `
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Template struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    Name string
    TemplateText string ` + "`gorm:"type:text"`" + `
    CreatedAt time.Time
}

type Message struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    RequestID uint ` + "`gorm:"index"`" + `
    UserID uint
    UserName string
    Text string ` + "`gorm:"type:text"`" + `
    CreatedAt time.Time
}

type AuditLog struct {
    ID uint ` + "`gorm:"primarykey"`" + `
    Actor string
    ActorID uint
    Action string
    ObjectType string
    ObjectID uint
    Note string ` + "`gorm:"type:text"`" + `
    CreatedAt time.Time
}
