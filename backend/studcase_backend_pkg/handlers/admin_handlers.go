package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"studcase_pkg/internal/common"
	"studcase_pkg/models"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func AdminListHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqs []models.RequestModel
		q := db.Order("created_at desc")
		if status := r.URL.Query().Get("status"); status != "" {
			q = q.Where("status = ?", status)
		}
		_ = q.Find(&reqs)
		_ = json.NewEncoder(w).Encode(reqs)
	}
}

func AdminApproveHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		adminID := r.Context().Value("user_id").(uint)
		vars := mux.Vars(r)
		id, _ := strconv.ParseUint(vars["id"], 10, 64)

		var req models.RequestModel
		if err := db.First(&req, id).Error; err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		var body struct{ AdminComment string }
		_ = json.NewDecoder(r.Body).Decode(&body)

		req.Status = "approved"
		req.AdminComment = body.AdminComment
		req.UpdatedAt = time.Now()

		if err := db.Save(&req).Error; err != nil {
			http.Error(w, "save error", http.StatusInternalServerError)
			return
		}

		common.AddAudit(db, "request", req.ID, "approve", adminID, body.AdminComment)
		common.NotifyAll(req.UserID, fmt.Sprintf("Ваша заявка #%d одобрена", req.ID))
		_ = json.NewEncoder(w).Encode(req)
	}
}

func AdminRejectHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		adminID := r.Context().Value("user_id").(uint)
		vars := mux.Vars(r)
		id, _ := strconv.ParseUint(vars["id"], 10, 64)

		var req models.RequestModel
		if err := db.First(&req, id).Error; err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		var body struct{ AdminComment string }
		_ = json.NewDecoder(r.Body).Decode(&body)

		req.Status = "rejected"
		req.AdminComment = body.AdminComment
		req.UpdatedAt = time.Now()

		if err := db.Save(&req).Error; err != nil {
			http.Error(w, "save error", http.StatusInternalServerError)
			return
		}

		common.AddAudit(db, "request", req.ID, "reject", adminID, body.AdminComment)
		common.NotifyAll(req.UserID, fmt.Sprintf("Ваша заявка #%d отклонена", req.ID))
		_ = json.NewEncoder(w).Encode(req)
	}
}

func AdminExportHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqs []models.RequestModel
		_ = db.Order("created_at desc").Find(&reqs)

		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=\"requests.csv\"")

		writer := csv.NewWriter(w)
		// header
		_ = writer.Write([]string{"id", "user_id", "type", "status", "admin_comment", "created_at", "updated_at"})
		for _, rr := range reqs {
			record := []string{
				strconv.FormatUint(uint64(rr.ID), 10),
				strconv.FormatUint(uint64(rr.UserID), 10),
				rr.Type,
				rr.Status,
				rr.AdminComment,
				rr.CreatedAt.Format(time.RFC3339),
				rr.UpdatedAt.Format(time.RFC3339),
			}
			_ = writer.Write(record)
		}
		writer.Flush()
	}
}
