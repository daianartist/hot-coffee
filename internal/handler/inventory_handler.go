package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	util "hot-coffee/internal/util"
	"hot-coffee/models"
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

// /inventory  (GET, POST).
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

// /inventory/{id}  (GET, PUT, DELETE).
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

func (h *InventoryHandler) getAll(w http.ResponseWriter, _ *http.Request) {
	items, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to fetch inventory", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) getByID(w http.ResponseWriter, _ *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to get inventory item", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) create(w http.ResponseWriter, r *http.Request) {
	var input models.InventoryItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.svc.Create(input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("inventory item created", "ingredient_id", input.IngredientID)
	writeJSON(w, http.StatusCreated, input)
}

func (h *InventoryHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var input models.InventoryItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	input.IngredientID = id

	if err := h.svc.Update(input); err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("inventory item updated", "ingredient_id", id)
	writeJSON(w, http.StatusOK, input)
}

func (h *InventoryHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Delete(id); err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to delete inventory item", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":        "deleted",
		"ingredient_id": id,
	})
}

// Utility JSON responder.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
