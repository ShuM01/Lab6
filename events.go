package main

import (
	"context"
	"encoding/json"
	"net/http"
)

func eventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		rows, err := db.Query(context.Background(), "SELECT event_id, title, description, location FROM events")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		events := []map[string]interface{}{}
		for rows.Next() {
			var id int
			var title, desc, loc string
			rows.Scan(&id, &title, &desc, &loc)
			events = append(events, map[string]interface{}{
				"id": id, "title": title, "description": desc, "location": loc,
			})
		}
		json.NewEncoder(w).Encode(events)
	}
}
