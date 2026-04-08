package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func main() {
	connStr := "postgres://event_user:1234@localhost:5432/school_event?sslmode=disable"
	var err error
	db, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("Unable to connect:", err)
	}
	defer db.Close()

	// Routes
	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/students", studentsHandler)
	http.HandleFunc("/organizers", organizersHandler)
	http.HandleFunc("/events", eventsHandler)
	http.HandleFunc("/registrations", registrationsHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"message":"API is working!"}`))
}
