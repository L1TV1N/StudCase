package models

import "time"

type User struct {
	ID           uint
	Email        string
	PasswordHash string
	Role         string
	IsConfirmed  bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Profile struct {
	ID        uint
	UserID    uint
	FullName  string
	StudentID string
	Faculty   string
	Course    int
	GroupName string
	Phone     string
	Avatar    string
	Verified  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RequestModel struct {
	ID           uint
	UserID       uint
	Type         string
	Text         string
	Status       string
	AdminComment string
	AssignedTo   uint
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Template struct {
	ID        uint
	Name      string
	Text      string
	CreatedBy uint
	CreatedAt time.Time
}

type AuditLog struct {
	ID        uint
	Entity    string
	EntityID  uint
	Action    string
	ActorID   uint
	Comment   string
	CreatedAt time.Time
}
