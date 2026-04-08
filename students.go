package main

import (
	"context"
	"encoding/json"
	"net/http"
)

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "GET":
		rows, err := db.Query(context.Background(), "SELECT student_id, name, email, program, year FROM students")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		students := []map[string]interface{}{}
		for rows.Next() {
			var id, year int
			var name, email, program string
			rows.Scan(&id, &name, &email, &program, &year)
			students = append(students, map[string]interface{}{
				"id": id, "name": name, "email": email, "program": program, "year": year,
			})
		}
		json.NewEncoder(w).Encode(students)

	case "POST":
		var s struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Program string `json:"program"`
			Year    int    `json:"year"`
		}
		json.NewDecoder(r.Body).Decode(&s)
		_, err := db.Exec(context.Background(),
			"INSERT INTO students (name, email, program, year) VALUES ($1,$2,$3,$4)",
			s.Name, s.Email, s.Program, s.Year)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
