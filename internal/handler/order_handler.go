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

type OrderHandler struct {
	svc service.OrderService
}

func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/orders", h.handleCollection)
	mux.HandleFunc("/orders/", h.handleItem)
}

// ----------------------
// COLLECTION: /orders
// ----------------------
func (h *OrderHandler) handleCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getAll(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		util.SendError(w, util.StatusMethodNotAllowed, "method not allowed")
	}
}

// ----------------------
// ITEM: /orders/{id}
// ----------------------
func (h *OrderHandler) handleItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/orders/")
	if id == "" {
		util.SendError(w, util.StatusBadRequest, "missing id")
		return
	}

	// close endpoint: POST /orders/{id}/close
	if strings.HasSuffix(r.URL.Path, "/close") {
		id = strings.TrimSuffix(id, "/close")
		h.closeOrder(w, r, id)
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

// ----------------------
// HANDLERS
// ----------------------

func (h *OrderHandler) getAll(w http.ResponseWriter, _ *http.Request) {
	orders, err := h.svc.GetAll()
	if err != nil {
		slog.Error("failed to list orders", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to list orders")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) getByID(w http.ResponseWriter, _ *http.Request, id string) {
	order, err := h.svc.GetByID(id)
	if err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "order not found")
			return
		}
		slog.Error("failed to get order", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to get order")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) create(w http.ResponseWriter, r *http.Request) {
	var input models.Order
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	// validate like check.Check_Orders in the sample
	if !validate.ValidateOrder(w, input) {
		return
	}

	newOrder, err := h.svc.Create(input)
	if err != nil {
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("order created", "order_id", newOrder.ID)
	writeJSON(w, http.StatusCreated, newOrder)
}

func (h *OrderHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var input models.Order
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		util.SendError(w, util.StatusBadRequest, "invalid JSON body")
		return
	}

	input.ID = id

	// reuse same validation rules for updates
	if !validate.ValidateOrder(w, input) {
		return
	}

	if err := h.svc.Update(input); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "order not found")
			return
		}
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("order updated", "order_id", id)
	writeJSON(w, http.StatusOK, input)
}

func (h *OrderHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Delete(id); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "order not found")
			return
		}
		slog.Error("failed to delete order", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to delete order")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *OrderHandler) closeOrder(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.svc.Close(id); err != nil {
		if err == util.ErrNotFound {
			util.SendError(w, util.StatusNotFound, "order not found")
			return
		}
		util.SendError(w, util.StatusBadRequest, err.Error())
		return
	}

	slog.Info("order closed", "order_id", id)
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "closed",
		"id":     id,
	})
}
