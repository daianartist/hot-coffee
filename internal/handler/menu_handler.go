package handler

import (
	"encoding/json"
	util "hot-coffee/internal/util"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"log/slog"
	"net/http"
	"strings"
)

type MenuHandler struct {
	svc service.MenuService
}

func NewMenuHandler(svc service.MenuService) *MenuHandler {
	return &MenuHandler{svc: svc}
}

func (h *MenuHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/menu", h.handleCollection)
	mux.HandleFunc("/menu/", h.handleItem)
}

// /menu (GET, POST).
func (h *MenuHandler) handleCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getAll(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// /menu/{id} (GET, PUT, DELETE).
func (h *MenuHandler) handleItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/menu/")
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

func (h *MenuHandler) getAll(w http.ResponseWriter, _ *http.Request) {
	items, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to fetch menu items", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *MenuHandler) getByID(w http.ResponseWriter, _ *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to get menu item", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) create(w http.ResponseWriter, r *http.Request) {
	var input models.MenuItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.svc.Create(input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("menu item created", "product_id", input.ID)
	writeJSON(w, http.StatusCreated, input)
}

func (h *MenuHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var input models.MenuItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	input.ID = id

	if err := h.svc.Update(input); err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("menu item updated", "product_id", id)
	writeJSON(w, http.StatusOK, input)
}

func (h *MenuHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Delete(id); err != nil {
		if err == util.ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to delete menu item", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
