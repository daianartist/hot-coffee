package validate

import (
	"hot-coffee/internal/util"
	"hot-coffee/models"
	"net/http"
)

func ValidateOrder(w http.ResponseWriter, order models.Order) bool {
	if order.CustomerName == "" {
		util.SendError(w, util.StatusBadRequest, "customer name cannot be empty")
		return false
	}

	if len(order.Items) == 0 {
		util.SendError(w, util.StatusBadRequest, "an order must contain at least one item")
		return false
	}

	// Validate each individual item
	for _, it := range order.Items {
		if !ValidateOrderItem(w, it) {
			return false
		}
	}

	return true
}

// ValidateOrderItem checks a single order item.
func ValidateOrderItem(w http.ResponseWriter, item models.OrderItem) bool {
	if item.ProductID == "" {
		util.SendError(w, util.StatusBadRequest, "product_id is required")
		return false
	}

	if item.Quantity <= 0 {
		util.SendError(w, util.StatusBadRequest, "quantity must be greater than zero")
		return false
	}

	return true
}
