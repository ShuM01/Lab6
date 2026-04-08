package main

import (
	"net/http"
)

func registrationsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "GET":
		w.Write([]byte(`"it works!"`))
		return
	case "POST":
		w.Write([]byte(`"it works!"`))
		return
	}
}
