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

type InvHandler struct {
	invService service.InvService
	log        *slog.Logger
}

func NewInvHandler(invService service.InvService, log *slog.Logger) *InvHandler {
	return &InvHandler{
		invService: invService,
		log:        log,
	}
}

func (h *InvHandler) AddInventoryItem(w http.ResponseWriter, r *http.Request) {
	h.log.Info("AddInventoryItem called")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("failed to read request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to read request body")
		return
	}

	var item models.InventoryItem
	if err := json.Unmarshal(data, &item); err != nil {
		h.log.Error("invalid request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := item.IsValid(); err != nil {
		h.log.Error("invalid inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.invService.CreateInvItem(&item); err != nil {
		if err == service.ErrInventoryItemExists {
			h.log.Error("inventory item already exists", slog.String("id", item.IngredientID))
			writeErrorResponse(w, http.StatusBadRequest, "inventory item already exists")
			return
		}
		h.log.Error("failed to create inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create inventory item")
		return
	}

	h.log.Info("inventory item created", slog.Any("item", item))
	writeJSONResponse(w, http.StatusCreated, item)
}

func (h *InvHandler) GetInventory(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetInventory called")

	id := GetPathValue(r.Context(), "id")
	item, err := h.invService.GetInvItem(id)
	if err != nil {
		if err == service.ErrInventoryItemNotFound {
			h.log.Error("inventory item not found", "id", id)
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Inventory item not found: %s", id))
			return
		}
		h.log.Error("failed to get inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get inventory item")
		return
	}

	h.log.Info("inventory item retrieved", slog.Any("item", item))
	writeJSONResponse(w, http.StatusOK, item)
}

func (h *InvHandler) GetAllInventory(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetAllInventory called")

	items, err := h.invService.GetAllInvItems()
	if err != nil {
		h.log.Error("failed to get inventory", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get inventory")
		return
	}

	h.log.Info("inventory retrieved", slog.Int("count", len(*items)))
	writeJSONResponse(w, http.StatusOK, items)
}

func (h *InvHandler) PutInventory(w http.ResponseWriter, r *http.Request) {
	h.log.Info("PutInventory called")

	id := GetPathValue(r.Context(), "id")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("failed to read request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to read request body")
		return
	}

	var item models.InventoryItem
	if err := json.Unmarshal(data, &item); err != nil {
		h.log.Error("invalid request body", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := item.IsValid(); err != nil {
		h.log.Error("invalid inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	item.IngredientID = id
	if err := h.invService.UpdateInvItem(id, &item); err != nil {
		if err == service.ErrInventoryItemNotFound {
			h.log.Error("inventory item not found", "id", id)
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Inventory item not found: %s", id))
			return
		}
		h.log.Error("failed to update inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update inventory item")
		return
	}

	h.log.Info("inventory item updated", slog.Any("item", item))
	writeJSONResponse(w, http.StatusOK, item)
}

func (h *InvHandler) DeleteInventory(w http.ResponseWriter, r *http.Request) {
	h.log.Info("DeleteInventory called")

	id := GetPathValue(r.Context(), "id")

	if err := h.invService.DeleteInvItem(id); err != nil {
		if err == service.ErrInventoryItemNotFound {
			h.log.Error("inventory item not found", "id", id)
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Inventory item not found: %s", id))
			return
		}
		h.log.Error("failed to delete inventory item", slog.Any("error", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete inventory item")
		return
	}

	h.log.Info("inventory item deleted", "id", id)
	writeJSONResponse(w, http.StatusOK, response{Data: fmt.Sprintf("inventory item deleted: %s", id)})
}
