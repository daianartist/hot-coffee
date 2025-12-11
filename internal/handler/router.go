package handler

import (
	"context"
	"net/http"
	"strings"
)

// Router настраивает маршруты с проверкой Content-Type.
func Router(orderHandler *OrderHandler, menuHandler *MenuHandler, invHandler *InvHandler) http.Handler {
	return checkJSONContentType(&customMux{
		handlers: map[string]http.HandlerFunc{
			"/reports/total-sales":   handleTotalSales(orderHandler),
			"/reports/popular-items": handlePopularItems(orderHandler),

			"/orders":       handleOrders(orderHandler),
			"/orders/close": handleCloseAllOrders(orderHandler),

			"/menu":      handleMenu(menuHandler),
			"/inventory": handleInventory(invHandler),
		},
		prefixHandlers: map[string]http.HandlerFunc{
			"/orders/":    handleOrdersWithID(orderHandler),
			"/menu/":      handleMenuWithID(menuHandler),
			"/inventory/": handleInventoryWithID(invHandler),
		},
	})
}

type customMux struct {
	handlers       map[string]http.HandlerFunc
	prefixHandlers map[string]http.HandlerFunc
}

func (m *customMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if handler, ok := m.handlers[r.URL.Path]; ok {
		handler(w, r)
		return
	}

	for prefix, handler := range m.prefixHandlers {
		if strings.HasPrefix(r.URL.Path, prefix) {
			handler(w, r)
			return
		}
	}

	http.NotFound(w, r)
}

func handleOrders(orderHandler *OrderHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			orderHandler.GetAllOrders(w, r)
		default:
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
		}
	}
}

func handleCloseAllOrders(orderHandler *OrderHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
			return
		}
		orderHandler.CloseAllOrders(w, r)
	}
}

func handleOrdersWithID(orderHandler *OrderHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/orders/")
		pathParts := strings.Split(path, "/")

		if len(pathParts) > 0 && pathParts[0] != "" {
			if len(pathParts) > 1 && pathParts[1] == "close" {
				if r.Method == http.MethodPost {
					r = r.WithContext(setPathValue(r.Context(), "id", pathParts[0]))
					orderHandler.CloseOrder(w, r)
					return
				}
			} else {
				switch r.Method {
				case http.MethodGet:
					r = r.WithContext(setPathValue(r.Context(), "id", pathParts[0]))
					orderHandler.GetOrder(w, r)
					return
				case http.MethodPut:
					r = r.WithContext(setPathValue(r.Context(), "id", pathParts[0]))
					orderHandler.PutOrder(w, r)
					return
				case http.MethodDelete:
					r = r.WithContext(setPathValue(r.Context(), "id", pathParts[0]))
					orderHandler.DeleteOrder(w, r)
					return
				}
			}
		}
		writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
	}
}

func handleMenu(menuHandler *MenuHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			menuHandler.CreateMenuItem(w, r)
		case http.MethodGet:
			menuHandler.GetAllMenu(w, r)
		default:
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
		}
	}
}

func handleMenuWithID(menuHandler *MenuHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/menu/")
		if id != "" {
			switch r.Method {
			case http.MethodGet:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				menuHandler.GetMenuItem(w, r)
				return
			case http.MethodPut:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				menuHandler.PutMenuItem(w, r)
				return
			case http.MethodDelete:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				menuHandler.DeleteMenuItem(w, r)
				return
			}
		}
		writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
	}
}

func handleInventory(invHandler *InvHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			invHandler.AddInventoryItem(w, r)
		case http.MethodGet:
			invHandler.GetAllInventory(w, r)
		default:
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
		}
	}
}

func handleInventoryWithID(invHandler *InvHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/inventory/")
		if id != "" {
			switch r.Method {
			case http.MethodGet:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				invHandler.GetInventory(w, r)
				return
			case http.MethodPut:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				invHandler.PutInventory(w, r)
				return
			case http.MethodDelete:
				r = r.WithContext(setPathValue(r.Context(), "id", id))
				invHandler.DeleteInventory(w, r)
				return
			}
		}
		writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
	}
}

func handleTotalSales(orderHandler *OrderHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
			return
		}
		orderHandler.GetTotalSales(w, r)
	}
}

func handlePopularItems(orderHandler *OrderHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErrorResponse(w, http.StatusBadRequest, "method not allowed for this endpoint")
			return
		}
		orderHandler.PopularItems(w, r)
	}
}

type contextKey string

const pathValueKey contextKey = "pathValue"

func setPathValue(ctx context.Context, key, value string) context.Context {
	newMap := make(map[string]string)
	
	v := ctx.Value(pathValueKey)
	if v != nil {
		if values, ok := v.(map[string]string); ok {
			for k, val := range values {
				newMap[k] = val
			}
		}
	}
	
	newMap[key] = value
	return context.WithValue(ctx, pathValueKey, newMap)
}

func GetPathValue(ctx context.Context, key string) string {
	v := ctx.Value(pathValueKey)
	if v == nil {
		return ""
	}
	if values, ok := v.(map[string]string); ok {
		return values[key]
	}
	return ""
}

func checkJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			contentType := r.Header.Get("Content-Type")
			if contentType != "application/json" {
				writeErrorResponse(w, http.StatusBadRequest, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
