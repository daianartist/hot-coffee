package handler

import (
	"hot-coffee/internal/service"
	"log/slog"
	"net/http"
	"strings"
)

type InventoryHandler struct {
	svc service.InventoryService
}

func NewInventoryHandler(svc service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

func (h *InventoryHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/inventory", h.handleCollection)
	mux.HandleFunc("/inventory/", h.handleItem)
}

// /inventory  (GET, POST)
func (h *InventoryHandler) handleCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getAll(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// /inventory/{id}  (GET, PUT, DELETE)
func (h *InventoryHandler) handleItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/inventory/")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getByID(w, r, id)
	case http.MethodPut:
		h.update(w, r, id)
	case http.MethodDelete:
		h.delete(w, r, id)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *InventoryHandler) getAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to fetch inventory", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) getByID(w http.ResponseWriter, r *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		if err == dal.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to get inventory item", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
