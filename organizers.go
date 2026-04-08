package main

import (
	"context"
	"encoding/json"
	"net/http"
)

func organizersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "GET":
		rows, err := db.Query(context.Background(), "SELECT organizer_id, name, email, role FROM organizers")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		organizers := []map[string]interface{}{}
		for rows.Next() {
			var id int
			var name, email, role string
			rows.Scan(&id, &name, &email, &role)
			organizers = append(organizers, map[string]interface{}{
				"id": id, "name": name, "email": email, "role": role,
			})
		}
		json.NewEncoder(w).Encode(organizers)

	case "POST":
		var o struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Role  string `json:"role"`
		}
		json.NewDecoder(r.Body).Decode(&o)
		_, err := db.Exec(context.Background(),
			"INSERT INTO organizers (name, email, role) VALUES ($1,$2,$3)",
			o.Name, o.Email, o.Role)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(200)
	}
}
