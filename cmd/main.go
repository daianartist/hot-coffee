package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	util "hot-coffee/internal/util"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	})
	// tests
	mux.HandleFunc("/test-json", func(w http.ResponseWriter, r *http.Request) {
		var data map[string]interface{}

		err := util.ReadJSON("data/test.json", &data)
		if err != nil {
			http.Error(w, "ReadJSON error: "+err.Error(), 500)
			return
		}

		json.NewEncoder(w).Encode(data)
	})

	addr := ":8080"
	slog.Info("starting server", "addr", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server failed", "err", err)
		fmt.Println("server failed:", err)
		os.Exit(1)
	}
}
