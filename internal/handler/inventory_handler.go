package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/internal/util"
	"hot-coffee/internal/validate"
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
		util.SendError(w, util.StatusMethodNotAllowed, "method not allowed")
	}
}

// /inventory/{id}  (GET, PUT, DELETE).
func (h *InventoryHandler) handleItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/inventory/")
	if id == "" {
		util.SendError(w, util.StatusBadRequest, "missing id")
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
		util.SendError(w, util.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *InventoryHandler) getAll(w http.ResponseWriter, _ *http.Request) {
	items, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to fetch inventory", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to fetch inventory items")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) getByID(w http.ResponseWriter, _ *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "inventory item not found")
			return
		}
		slog.Error("failed to get inventory item", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to get inventory item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) create(w http.ResponseWriter, r *http.Request) {
	var input models.InventoryItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	// validate like check.Check_Inventory in the sample
	if !validate.ValidateInventoryItem(w, input) {
		// ValidateInventoryItem already wrote the error response
		return
	}

	if err := h.svc.Create(input); err != nil {
		// e.g. duplicate id or validation error from service
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("inventory item created", "ingredient_id", input.IngredientID)
	writeJSON(w, http.StatusCreated, input)
}

func (h *InventoryHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var input models.InventoryItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	input.IngredientID = id

	// optional: reuse same validation rules on update
	if !validate.ValidateInventoryItem(w, input) {
		return
	}

	if err := h.svc.Update(input); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "inventory item not found")
			return
		}
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("inventory item updated", "ingredient_id", id)
	writeJSON(w, http.StatusOK, input)
}

func (h *InventoryHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Delete(id); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "inventory item not found")
			return
		}
		slog.Error("failed to delete inventory item", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to delete inventory item")
		return
	}

	// you can do 204 with no body, but this is fine too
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