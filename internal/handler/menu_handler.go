package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type MenuHandler struct {
	menuService service.MenuService
	log         *slog.Logger
}

func NewMenuHandler(menuService service.MenuService, log *slog.Logger) *MenuHandler {
	return &MenuHandler{
		menuService: menuService,
		log:         log,
	}
}

// ...existing code...

func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CreateMenuItem called")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("failed to read request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	var item models.MenuItem
	if err := json.Unmarshal(data, &item); err != nil {
		h.log.Error("invalid request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := item.IsValid(); err != nil {
		h.log.Error("invalid menu item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.menuService.CreateMenuItem(&item); err != nil {
		switch err {
		case service.ErrMenuItemAlreadyExists:
			h.log.Error("menu item already exists", slog.String("id", item.ID))
			writeErrorResponse(w, http.StatusBadRequest, "menu item already exists")
			return
		case service.ErrIngredientNotFound:
			h.log.Error("ingredient not found for menu item", slog.String("id", item.ID))
			writeErrorResponse(w, http.StatusBadRequest, "one or more ingredients not found")
			return
		default:
			h.log.Error("failed to create menu item", slog.Any("error", err))
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to create menu item")
			return
		}
	}

	h.log.Info("menu item created", slog.Any("item", item))
	writeJSONResponse(w, http.StatusCreated, item)
}

func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetMenuItem called")

	id := GetPathValue(r.Context(), "id")
	item, err := h.menuService.GetMenuItem(id)
	if err != nil {
		h.log.Error("failed to get menu item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get menu item")
		return
	}

	if item == nil {
		h.log.Error("menu item not found", slog.String("id", id))
		writeErrorResponse(w, http.StatusNotFound, "Menu item not found")
		return
	}

	h.log.Info("menu item retrieved", slog.Any("item", item))
	writeJSONResponse(w, http.StatusOK, item)
}

func (h *MenuHandler) GetAllMenu(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetAllMenu called")

	items, err := h.menuService.GetAllMenuItems()
	if err != nil {
		h.log.Error("failed to get all menu items", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get menu items")
		return
	}

	h.log.Info("menu items retrieved", slog.Int("count", len(*items)))
	writeJSONResponse(w, http.StatusOK, items)
}

func (h *MenuHandler) PutMenuItem(w http.ResponseWriter, r *http.Request) {
	h.log.Info("PutMenuItem called")

	id := GetPathValue(r.Context(), "id")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("failed to read request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	var item models.MenuItem
	if err := json.Unmarshal(data, &item); err != nil {
		h.log.Error("invalid request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := item.IsValid(); err != nil {
		h.log.Error("invalid menu item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	item.ID = id
	if err := h.menuService.UpdateMenuItem(id, &item); err != nil {
		switch err {
		case service.ErrMenuItemNotFound:
			h.log.Error("menu item not found", slog.String("id", id))
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Menu item not found: %s", id))
			return
		case service.ErrIngredientNotFound:
			h.log.Error("ingredient not found for menu item update", slog.String("id", id))
			writeErrorResponse(w, http.StatusBadRequest, "one or more ingredients not found")
			return
		default:
			h.log.Error("failed to update menu item", slog.Any("error", err))
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to update menu item")
			return
		}
	}

	h.log.Info("menu item updated", slog.Any("item", item))
	writeJSONResponse(w, http.StatusOK, item)
}

func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	h.log.Info("DeleteMenuItem called")

	id := GetPathValue(r.Context(), "id")

	// запрещаем удаление используемых блюд
	if h.menuService.IsMenuItemUsed(id) {
		h.log.Error("cannot delete menu item used in orders", slog.String("id", id))
		writeErrorResponse(w, http.StatusBadRequest, "cannot delete menu item used in orders")
		return
	}

	if err := h.menuService.DeleteMenuItem(id); err != nil {
		switch err {
		case service.ErrMenuItemNotFound:
			h.log.Error("menu item not found", slog.String("id", id))
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Menu item not found: %s", id))
			return
		default:
			h.log.Error("failed to delete menu item", slog.Any("error", err))
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete menu item")
			return
		}
	}

	h.log.Info("menu item deleted", slog.String("id", id))
	writeJSONResponse(w, http.StatusOK, response{Data: fmt.Sprintf("menu item deleted: %s", id)})
}
