package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

type OrderHandler struct {
	orderService service.OrderService
	menuService  service.MenuService
	invService   service.InvService
	log          *slog.Logger
}

func NewOrderHandler(orderService service.OrderService, menuService service.MenuService, invService service.InvService, log *slog.Logger) *OrderHandler {
	return &OrderHandler{orderService: orderService, menuService: menuService, invService: invService, log: log}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CreateOrder called")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error(fmt.Sprintf("error reading request body: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to read request body")
		return
	}

	var order models.Order
	if err = json.Unmarshal(data, &order); err != nil {
		h.log.Error(fmt.Sprintf("error unmarshalling order: %v", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := order.IsValid(); err != nil {
		h.log.Error(fmt.Sprintf("invalid order: %v", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	order, err = h.orderService.CreateOrder(&order)
	if err != nil {
		h.log.Error(fmt.Sprintf("error creating order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.log.Info(fmt.Sprintf("order created: %v", order))
	writeJSONResponse(w, http.StatusCreated, order)
}

func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CloseOrder called")

	id := GetPathValue(r.Context(), "id")

	// тело не требуется
	if r.ContentLength > 0 {
		if _, err := io.ReadAll(r.Body); err != nil {
			h.log.Error(fmt.Sprintf("error reading request body: %v", err))
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to read request body")
			return
		}
	}

	if err := h.orderService.CloseOrder(id); err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.log.Error(fmt.Sprintf("order not found: %s", id))
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Order not found: %s", id))
			return
		}
		if errors.Is(err, service.ErrOrderClosed) {
			h.log.Error(fmt.Sprintf("order already closed: %s", id))
			writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("order already closed: %s", id))
			return
		}
		h.log.Error(fmt.Sprintf("error closing order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.log.Info(fmt.Sprintf("order closed: %s", id))
	writeJSONResponse(w, http.StatusOK, response{Data: fmt.Sprintf("order closed: %s", id)})
}

func (h *OrderHandler) CloseAllOrders(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CloseAllOrders called")

	if err := h.orderService.CloseAllOrders(); err != nil {
		h.log.Error(fmt.Sprintf("error closing all orders: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.log.Info("all orders closed")
	writeJSONResponse(w, http.StatusOK, response{Data: "All orders closed"})
}

func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetAllOrders called")

	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		h.log.Error(fmt.Sprintf("error getting orders: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get orders")
		return
	}

	h.log.Info(fmt.Sprintf("orders retrieved: %v", orders))
	writeJSONResponse(w, http.StatusOK, orders)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetOrder called")

	id := GetPathValue(r.Context(), "id")
	order, err := h.orderService.GetOrder(id)
	if err != nil {
		h.log.Error(fmt.Sprintf("error getting order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get order")
		return
	}

	if order == nil {
		h.log.Error(fmt.Sprintf("order not found: %s", id))
		writeErrorResponse(w, http.StatusNotFound, "Order not found")
		return
	}

	h.log.Info(fmt.Sprintf("order retrieved: %v", order))
	writeJSONResponse(w, http.StatusOK, order)
}

func (h *OrderHandler) PutOrder(w http.ResponseWriter, r *http.Request) {
	h.log.Info("PutOrder called")

	id := GetPathValue(r.Context(), "id")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error(fmt.Sprintf("error reading request body: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to read request body")
		return
	}

	var order models.Order
	if err = json.Unmarshal(data, &order); err != nil {
		h.log.Error(fmt.Sprintf("error unmarshalling order: %v", err))
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := order.IsValid(); err != nil {
		h.log.Error(fmt.Sprintf("invalid order: %v", err))
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	order.ID = id

	if err := h.orderService.UpdateOrder(id, &order); err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.log.Error(fmt.Sprintf("order not found: %s", id))
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Order not found: %s", id))
			return
		}
		h.log.Error(fmt.Sprintf("error updating order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update order")
		return
	}

	updated, err := h.orderService.GetOrder(id)
	if err != nil {
		h.log.Error(fmt.Sprintf("error getting updated order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get updated order")
		return
	}

	h.log.Info(fmt.Sprintf("order updated: %v", updated))
	writeJSONResponse(w, http.StatusOK, updated)
}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	h.log.Info("DeleteOrder called")

	id := GetPathValue(r.Context(), "id")
	if err := h.orderService.DeleteOrder(id); err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.log.Error(fmt.Sprintf("order not found: %s", id))
			writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Order not found: %s", id))
			return
		}
		if err.Error() == "cannot delete closed orders" {
			h.log.Error(fmt.Sprintf("cannot delete closed order: %s", id))
			writeErrorResponse(w, http.StatusBadRequest, "cannot delete closed orders")
			return
		}
		h.log.Error(fmt.Sprintf("error deleting order: %v", err))
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.log.Info(fmt.Sprintf("order deleted: %s", id))
	writeJSONResponse(w, http.StatusOK, response{Data: fmt.Sprintf("order deleted: %s", id)})
}

func (h *OrderHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	h.log.Info("GetTotalSales called")

	report, err := h.orderService.GetTotalSales()
	if err != nil {
		h.log.Error("error getting total sales", "error", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get total sales")
		return
	}

	h.log.Info("Total Sales generated", "total_revenue", report.TotalRevenue, "total_items", report.TotalItemsSold)
	writeJSONResponse(w, http.StatusOK, report)
}

func (h *OrderHandler) PopularItems(w http.ResponseWriter, r *http.Request) {
	h.log.Info("PopularItems called")

	report, err := h.orderService.PopularItems()
	if err != nil {
		h.log.Error("error getting popular items", "error", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get popular items")
		return
	}

	h.log.Info("Popular Items generated", "item_count", len(report.List))
	writeJSONResponse(w, http.StatusOK, report)
}
