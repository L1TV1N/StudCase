package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"studcase_pkg/handlers"
	"studcase_pkg/internal/common"
	"studcase_pkg/models"
	"studcase_pkg/middleware"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// Register registers all routes on the provided router
func Register(r *mux.Router, gdb *gorm.DB) {
	// public
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}).Methods("GET")

	r.HandleFunc("/api/auth/register", handlers.RegisterHandler(gdb)).Methods("POST")
	r.HandleFunc("/api/auth/login", handlers.LoginHandler(gdb)).Methods("POST")
	r.HandleFunc("/webhook", handlers.WebhookHandler(gdb)).Methods("POST")

	// secured api
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)

	api.HandleFunc("/profile", handlers.GetProfileHandler(gdb)).Methods("GET")
	api.HandleFunc("/profile", handlers.UpdateProfileHandler(gdb)).Methods("PUT")

	api.HandleFunc("/requests", handlers.CreateRequestHandler(gdb)).Methods("POST")
	api.HandleFunc("/requests", handlers.ListRequestsHandler(gdb)).Methods("GET")
	api.HandleFunc("/requests/{id:[0-9]+}", handlers.GetRequestByIDHandler(gdb)).Methods("GET")

	api.HandleFunc("/templates", func(w http.ResponseWriter, r *http.Request) {
		var t []models.Template
		gdb.Order("id asc").Find(&t)
		_ = json.NewEncoder(w).Encode(t)
	}).Methods("GET")

	// SSE stream endpoint
	api.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user_id")
		c := common.RegisterSSE(user)
		defer common.UnregisterSSE(c)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "stream unsupported", http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "data: %s\n\n", "connected")
		flusher.Flush()

		for {
			select {
			case msg := <-c.Ch:
				fmt.Fprintf(w, "data: %s\n\n", msg)
				flusher.Flush()
			case <-r.Context().Done():
				return
			case <-c.Done:
				return
			}
		}
	}).Methods("GET")

	// admin
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(middleware.RequireRole("admin", "superadmin"))

	admin.HandleFunc("/requests", handlers.AdminListHandler(gdb)).Methods("GET")
	admin.HandleFunc("/requests/{id:[0-9]+}/approve", handlers.AdminApproveHandler(gdb)).Methods("POST")
	admin.HandleFunc("/requests/{id:[0-9]+}/reject", handlers.AdminRejectHandler(gdb)).Methods("POST")
	admin.HandleFunc("/export", handlers.AdminExportHandler(gdb)).Methods("GET")

	admin.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		var users []models.User
		gdb.Order("id asc").Find(&users)
		_ = json.NewEncoder(w).Encode(users)
	}).Methods("GET")

	admin.HandleFunc("/templates", func(w http.ResponseWriter, r *http.Request) {
		var t models.Template
		_ = json.NewDecoder(r.Body).Decode(&t)
		t.CreatedAt = time.Now()
		gdb.Create(&t)
		common.AddAudit(gdb, "template", t.ID, "create", 0, "")
		_ = json.NewEncoder(w).Encode(t)
	}).Methods("POST")
}
