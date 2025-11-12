package handlers

import (
    "time"
    "studcase_backend_complete/internal/models"
    "gorm.io/gorm"
)

func addAudit(gdb *gorm.DB, actor string, actorID uint, action, objType string, objID uint, note string) {
    a := models.AuditLog{Actor:actor, ActorID:actorID, Action:action, ObjectType:objType, ObjectID:objID, Note:note, CreatedAt: time.Now()}
    gdb.Create(&a)
}
