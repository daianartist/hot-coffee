package service

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type OrderService interface {
	CreateOrder(order *models.Order) (models.Order, error)
	GetOrder(id string) (*models.Order, error)
	GetAllOrders() (*[]models.Order, error)
	UpdateOrder(id string, order *models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
	CloseAllOrders() error
	NewOrderID(name string) string
	GetTotalSales() (*models.Sales, error)
	PopularItems() (*models.PopularItems, error)
	IsMenuItemUsed(id string) bool
}

var (
	ErrOrderNotFound  = errors.New("order not found")
	ErrOrderExists    = errors.New("order already exists")
	ErrOrderClosed    = errors.New("order is already closed")
	ErrOrderNotClosed = errors.New("order is not closed")
)

type orderService struct {
	orderRepo   dal.OrderRepo
	menuService MenuService
	invService  InvService
	log         *slog.Logger
}

func NewOrderService(orderRepo dal.OrderRepo, menuService MenuService, invService InvService, log *slog.Logger) orderService {
	return orderService{
		orderRepo:   orderRepo,
		menuService: menuService,
		invService:  invService,
		log:         log,
	}
}

func (r orderService) CreateOrder(order *models.Order) (models.Order, error) {
	r.log.Info("CreateOrder called")

	for _, item := range order.Items {
		ok, err := r.menuService.IsMenuAvailable(item.ProductID, item.Quantity)
		if err != nil {
			if errors.Is(err, ErrMenuItemNotFound) {
				return models.Order{}, fmt.Errorf("product %s not found", item.ProductID)
			}
			return models.Order{}, err
		}

		if !ok {
			return models.Order{}, fmt.Errorf("product %s is not available", item.ProductID)
		}
	}

	customer_name := strings.ReplaceAll(strings.ToLower(order.CustomerName), " ", "_")
	order.ID = r.NewOrderID(customer_name)
	order.Status = models.StatusOpen
	order.CreatedAt = time.Now().Format(time.RFC3339)

	if err := r.orderRepo.Create(order); err != nil {
		return models.Order{}, err
	}

	return *order, nil
}

func (r orderService) CloseOrder(id string) error {
	r.log.Info("CloseOrder called")

	order, err := r.orderRepo.Get(id)
	if err != nil {
		return err
	}

	if order == nil {
		return ErrOrderNotFound
	}

	if order.Status == models.StatusClosed {
		return ErrOrderClosed
	}

	for _, item := range order.Items {
		menuItem, err := r.menuService.GetMenuItem(item.ProductID)
		if err != nil {
			return err
		}

		if menuItem == nil {
			return fmt.Errorf("menu item %s not found", item.ProductID)
		}

		if err := r.invService.DeductIngredients(menuItem.Ingredients, item.Quantity); err != nil {
			return err
		}
	}

	if err := r.orderRepo.Close(id); err != nil {
		return err
	}
	return nil
}

func (r orderService) CloseAllOrders() error {
	r.log.Info("CloseAllOrders called")

	orders, err := r.orderRepo.GetAll()
	if err != nil {
		return err
	}

	for _, order := range *orders {
		if order.Status != models.StatusClosed {
			for _, item := range order.Items {
				menuItem, err := r.menuService.GetMenuItem(item.ProductID)
				if err != nil {
					return err
				}
				if menuItem == nil {
					return fmt.Errorf("menu item %s not found", item.ProductID)
				}
				if err := r.invService.DeductIngredients(menuItem.Ingredients, item.Quantity); err != nil {
					return err
				}
			}

			if err := r.orderRepo.Close(order.ID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (r orderService) GetOrder(id string) (*models.Order, error) {
	r.log.Info("GetOrder called")

	order, err := r.orderRepo.Get(id)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r orderService) GetAllOrders() (*[]models.Order, error) {
	r.log.Info("GetAllOrders called")

	orders, err := r.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r orderService) UpdateOrder(id string, order *models.Order) error {
	r.log.Info("UpdateOrder called")

	existing, err := r.GetOrder(id)
	if err != nil {
		return err
	}

	if existing == nil {
		return ErrOrderNotFound
	}

	if existing.Status == models.StatusClosed {
		return ErrOrderClosed
	}

	if existing.Status == models.StatusClosed {
		return ErrOrderClosed
	}

	existing.CustomerName = order.CustomerName
	existing.Items = order.Items

	if err := r.orderRepo.Update(existing); err != nil {
		return err
	}

	return nil
}

func (r orderService) DeleteOrder(id string) error {
	r.log.Info("DeleteOrder called")

	order, err := r.orderRepo.Get(id)
	if err != nil {
		return err
	}

	if order == nil {
		return ErrOrderNotFound
	}

	if order.Status == models.StatusClosed {
		return errors.New("cannot delete closed orders")
	}

	if err := r.orderRepo.Delete(id); err != nil {
		return err
	}
	return nil
}

func (r orderService) NewOrderID(name string) string {
	return fmt.Sprintf("order-%s-%d", name, time.Now().Unix())
}

func (r orderService) GetTotalSales() (*models.Sales, error) {
	orders, err := r.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var totalRevenue float64
	var totalItemsSold int

	for _, order := range *orders {
		for _, item := range order.Items {
			price, err := r.menuService.GetPriceByID(item.ProductID)
			if err != nil {
				continue
			}
			totalRevenue += price * float64(item.Quantity)
			totalItemsSold += item.Quantity
		}
	}

	return &models.Sales{
		TotalRevenue:   totalRevenue,
		TotalItemsSold: totalItemsSold,
		TimeReceived:   time.Now().Format(time.RFC3339),
	}, nil
}

func (r orderService) PopularItems() (*models.PopularItems, error) {
	orders, err := r.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}

	itemCount := make(map[string]int)
	for _, order := range *orders {
		for _, item := range order.Items {
			itemCount[item.ProductID] += item.Quantity
		}
	}

	var popularItems []models.MenuItem
	for productID := range itemCount {
		menuItem, err := r.menuService.GetMenuItem(productID)
		if err != nil {
			return nil, err
		}
		popularItems = append(popularItems, *menuItem)
	}

	return &models.PopularItems{List: popularItems}, nil
}

func (r orderService) IsMenuItemUsed(id string) bool {
	orders, err := r.orderRepo.GetAll()
	if err != nil {
		return false
	}

	for _, order := range *orders {
		for _, item := range order.Items {
			if item.ProductID == id {
				return true
			}
		}
	}
	return false
}
