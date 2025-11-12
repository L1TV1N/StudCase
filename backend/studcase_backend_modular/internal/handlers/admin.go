package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "gorm.io/gorm"
    "studcase_backend_complete/internal/models"
)

func adminAct(gdb *gorm.DB, w http.ResponseWriter, r *http.Request, status string) {
    vars := mux.Vars(r); idStr := vars["id"]; id, _ := strconv.Atoi(idStr)
    uid, _ := getUserFromCtx(r)
    var in struct{ AdminComment string }
    _ = json.NewDecoder(r.Body).Decode(&in)
    var req models.Request
    if err := gdb.First(&req, id).Error; err != nil { http.Error(w,"not found",404); return }
    req.Status = status; req.AdminComment = in.AdminComment; gdb.Save(&req)
    addAudit(gdb, "admin", uid, status, "request", req.ID, in.AdminComment)
    json.NewEncoder(w).Encode(req)
}
