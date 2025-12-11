package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	util "hot-coffee/internal/util"
	"hot-coffee/internal/validate"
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
		util.SendError(w, util.StatusMethodNotAllowed, "method not allowed")
	}
}

// /menu/{id} (GET, PUT, DELETE).
func (h *MenuHandler) handleItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/menu/")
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

func (h *MenuHandler) getAll(w http.ResponseWriter, _ *http.Request) {
	items, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to fetch menu items", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to fetch menu items")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *MenuHandler) getByID(w http.ResponseWriter, _ *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "menu item not found")
			return
		}
		slog.Error("failed to get menu item", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to get menu item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) create(w http.ResponseWriter, r *http.Request) {
	var input models.MenuItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	// like check.Check_Menu in the sample
	if !validate.ValidateMenuItem(w, input) {
		return
	}

	if err := h.svc.Create(input); err != nil {
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("menu item created", "product_id", input.ID)
	writeJSON(w, http.StatusCreated, input)
}

func (h *MenuHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var input models.MenuItem

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	input.ID = id

	if !validate.ValidateMenuItem(w, input) {
		return
	}

	if err := h.svc.Update(input); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "menu item not found")
			return
		}
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("menu item updated", "product_id", id)
	writeJSON(w, http.StatusOK, input)
}

func (h *MenuHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Delete(id); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "menu item not found")
			return
		}
		slog.Error("failed to delete menu item", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to delete menu item")
		return
	}

	// like their DeleteMenuItem: 204, no body
	w.WriteHeader(http.StatusNoContent)
}
