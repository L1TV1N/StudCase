package main

import (
    "log"
    "net/http"
    "os"
    "path/filepath"
    "time"

    "github.com/gorilla/mux"
    "github.com/rs/cors"
    "studcase_backend_complete/internal/db"
    "studcase_backend_complete/internal/handlers"
    "studcase_backend_complete/internal/seed"
)

func main() {
    cfg := handlers.LoadConfigFromEnv()

    os.MkdirAll(filepath.Dir(cfg.DBPath), 0755)
    os.MkdirAll(cfg.UploadsDir, 0755)

    gdb, err := db.Init(cfg.DBPath)
    if err != nil {
        log.Fatalf("db init: %v", err)
    }

    if err := db.AutoMigrate(gdb); err != nil {
        log.Fatalf("migrate: %v", err)
    }

    if err := seed.Seed(gdb); err != nil {
        log.Fatalf("seed: %v", err)
    }

    r := mux.NewRouter()

    r.HandleFunc("/health", handlers.Health).Methods("GET")

    handlers.RegisterAuthRoutes(r, gdb, cfg)
    handlers.RegisterPublicRoutes(r, gdb, cfg)
    handlers.RegisterProtectedRoutes(r, gdb, cfg)

    // static uploads
    r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadsDir))))

    h := cors.AllowAll().Handler(r)

    srv := &http.Server{
        Addr:         ":" + cfg.Port,
        Handler:      h,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.Printf("server starting on %s", srv.Addr)
    log.Fatal(srv.ListenAndServe())
}
