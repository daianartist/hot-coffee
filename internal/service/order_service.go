package service

import (
	"errors"
	"fmt"
	"hot-coffee/internal/dal"
	util "hot-coffee/internal/util"
	"hot-coffee/models"
	"time"
)

type OrderService interface {
	GetAll() ([]models.Order, error)
	GetByID(id string) (*models.Order, error)
	Create(order models.Order) (*models.Order, error)
	Update(order models.Order) error
	Delete(id string) error
	Close(id string) error
}

type orderService struct {
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewOrderService(
	orderRepo dal.OrderRepository,
	menuRepo dal.MenuRepository,
	inventoryRepo dal.InventoryRepository,
) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *orderService) GetAll() ([]models.Order, error) {
	return s.orderRepo.GetAll()
}

func (s *orderService) GetByID(id string) (*models.Order, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.orderRepo.GetByID(id)
}

func (s *orderService) Create(order models.Order) (*models.Order, error) {
	if err := validateOrder(order); err != nil {
		return nil, err
	}

	requiredIngredients := make(map[string]float64) // ingredientID -> total quantity

	for _, item := range order.Items {
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			if err == util.ErrNotFound {
				return nil, fmt.Errorf("invalid product ID in order items: %s", item.ProductID)
			}
			return nil, err
		}

		for _, ing := range menuItem.Ingredients {
			requiredIngredients[ing.IngredientID] += ing.Quantity * float64(item.Quantity)
		}
	}

	// checking for each required ingredient.
	inventoryState := make(map[string]*models.InventoryItem)

	for ingredientID, needed := range requiredIngredients {
		invItem, err := s.inventoryRepo.GetByID(ingredientID)
		if err != nil {
			if err == util.ErrNotFound {
				return nil, fmt.Errorf("ingredient '%s' not found in inventory", ingredientID)
			}
			return nil, err
		}

		if invItem.Quantity < needed {
			return nil, fmt.Errorf(
				"insufficient inventory for ingredient '%s'. Required: %.2f, Available: %.2f",
				invItem.Name,
				needed,
				invItem.Quantity,
			)
		}

		inventoryState[ingredientID] = invItem
	}

	// deduct ingredients from inventory.
	for ingredientID, needed := range requiredIngredients {
		invItem := inventoryState[ingredientID]
		invItem.Quantity -= needed
		if err := s.inventoryRepo.Update(*invItem); err != nil {
			return nil, fmt.Errorf("failed to update inventory for ingredient '%s': %w", ingredientID, err)
		}
	}

	// fill order fields (ID, status, created_at) and save.
	order.ID = generateOrderID()
	order.Status = "open"
	order.CreatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.orderRepo.Save(order); err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *orderService) Update(order models.Order) error {
	if order.ID == "" {
		return errors.New("id is required")
	}
	if err := validateOrder(order); err != nil {
		return err
	}
	return s.orderRepo.Update(order)
}

func (s *orderService) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.orderRepo.Delete(id)
}

func (s *orderService) Close(id string) error {
	if id == "" {
		return errors.New("id is required")
	}

	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}

	if order.Status == "closed" {
		return nil
	}

	order.Status = "closed"
	return s.orderRepo.Update(*order)
}

// helpers

func validateOrder(order models.Order) error {
	if order.CustomerName == "" {
		return errors.New("customer_name is required")
	}
	if len(order.Items) == 0 {
		return errors.New("order must contain at least one item")
	}
	for _, it := range order.Items {
		if it.ProductID == "" {
			return errors.New("product_id is required for all items")
		}
		if it.Quantity <= 0 {
			return errors.New("quantity must be positive")
		}
	}
	return nil
}

func generateOrderID() string {
	return fmt.Sprintf("order-%d", time.Now().UnixNano())
}
