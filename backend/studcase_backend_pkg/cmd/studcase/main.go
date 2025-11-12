package main

import (
	"log"
	"net/http"
	"os"

	"studcase_pkg/db"
	"studcase_pkg/routes"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	if s := os.Getenv("APP_JWT_SECRET"); s != "" {
		// set secret in common package
		// avoid importing internal/common here to keep main minimal; set via env in handlers when needed
		os.Setenv("APP_JWT_SECRET", s)
	}
	gdb := db.InitDB(os.Getenv("DB_PATH"))

	r := mux.NewRouter()
	routes.Register(r, gdb)

	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Signature"},
		AllowCredentials: true,
	}).Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Println("listening on", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
