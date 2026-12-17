package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type auditRequest struct {
	Records []Record `json:"records"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1312", "porta": 13120})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Audit(DemoRecords())
		writeJSON(w, 200, s)
	})
	audit := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req auditRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		s, err := Audit(req.Records)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	}
	mux.HandleFunc("/api/audit", audit)
	mux.HandleFunc("/api/analyze", audit)
	return mux
}

func serve() error {
	fmt.Println("ARA 1312 Museum Archive at http://127.0.0.1:13120")
	return http.ListenAndServe("127.0.0.1:13120", handler())
}
