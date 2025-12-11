package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/service"
	util "hot-coffee/internal/util"
	"hot-coffee/models"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := flag.Int("port", 9090, "Port number.")
	dir := flag.String("dir", "data", "Path to the data directory.")
	help := flag.Bool("help", false, "Show this screen.")

	flag.Parse()

	if *help {
		printHelp()
		return
	}

	dataDir := *dir

	mux := http.NewServeMux()

	orderRepo := dal.NewFileOrderRepository(filepath.Join(dataDir, "orders.json"))
	menuRepo := dal.NewFileMenuRepository(filepath.Join(dataDir, "menu_items.json"))
	inventoryRepo := dal.NewFileInventoryRepository(filepath.Join(dataDir, "inventory.json"))

	inventoryService := service.NewInventoryService(inventoryRepo)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	inventoryHandler.Register(mux)

	menuService := service.NewMenuService(menuRepo)
	menuHandler := handler.NewMenuHandler(menuService)
	menuHandler.Register(mux)

	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	orderHandler := handler.NewOrderHandler(orderService)
	orderHandler.Register(mux)

	reportService := service.NewReportService(orderRepo, menuRepo)
	reportHandler := handler.NewReportHandler(reportService)
	reportHandler.Register(mux)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	})

	mux.HandleFunc("/test-json", func(w http.ResponseWriter, r *http.Request) {
		var data map[string]interface{}

		err := util.ReadJSON(filepath.Join(dataDir, "test.json"), &data)
		if err != nil {
			http.Error(w, "ReadJSON error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(data)
	})

	mux.HandleFunc("/debug/add-order", func(w http.ResponseWriter, r *http.Request) {
		var o models.Order
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		if err := orderRepo.Save(o); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(o)
	})

	// DEBUG DELETE ORDER
	mux.HandleFunc("/debug/delete-order", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}

		if err := orderRepo.Delete(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"deleted": id})
	})

	addr := fmt.Sprintf(":%d", *port)
	slog.Info("starting server", "addr", addr, "data_dir", dataDir)

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server failed", "err", err)
		fmt.Println("server failed:", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`Coffee Shop Management System

Usage:
  hot-coffee [--port <N>] [--dir <S>] 
  hot-coffee --help

Options:
  --help       Show this screen.
  --port N     Port number.
  --dir S      Path to the data directory.`)
}
