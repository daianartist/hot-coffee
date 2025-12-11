package dal

import (
	"fmt"
	"log/slog"

	"hot-coffee/models"
)

type OrderRepo interface {
	Create(order *models.Order) error
	Get(id string) (*models.Order, error)
	GetAll() (*[]models.Order, error)
	Update(order *models.Order) error
	Delete(id string) error
	Close(id string) error
}

type orderRepo struct {
	storage *JSONStorage
	log     *slog.Logger
}

func NewOrderRepo(storage *JSONStorage, log *slog.Logger) *orderRepo {
	return &orderRepo{
		storage: storage,
		log:     log,
	}
}

func (r *orderRepo) loadOrders() (*[]models.Order, error) {
	var orders []models.Order
	if err := r.storage.Retrieve(&orders); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageOperation, err)
	}
	return &orders, nil
}

func (r *orderRepo) saveOrders(orders *[]models.Order) error {
	if err := r.storage.Save(orders); err != nil {
		return fmt.Errorf("%w: %v", ErrStorageOperation, err)
	}
	return nil
}

func (r *orderRepo) Create(order *models.Order) error {
	r.log.Info("creating new order", "order_id", order.ID)

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return err
	}

	*orders = append(*orders, *order)

	if err := r.saveOrders(orders); err != nil {
		r.log.Error("failed to save new order", "error", err, "order_id", order.ID)
		return err
	}

	return nil
}

func (r *orderRepo) Get(id string) (*models.Order, error) {
	r.log.Info("retrieving order", "order_id", id)

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return nil, err
	}

	for _, order := range *orders {
		if order.ID == id {
			orderCopy := order
			return &orderCopy, nil
		}
	}

	return nil, nil
}

func (r *orderRepo) GetAll() (*[]models.Order, error) {
	r.log.Info("retrieving all orders")

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return nil, err
	}

	return orders, nil
}

func (r *orderRepo) Update(order *models.Order) error {
	r.log.Info("updating order", "order_id", order.ID)

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return err
	}

	for i := range *orders {
		if (*orders)[i].ID == order.ID {
			(*orders)[i] = *order
			break
		}
	}

	if err := r.saveOrders(orders); err != nil {
		r.log.Error("failed to save updated order", "error", err, "order_id", order.ID)
		return err
	}

	return nil
}

func (r *orderRepo) Delete(id string) error {
	r.log.Info("deleting order", "order_id", id)

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return err
	}

	for i := range *orders {
		if (*orders)[i].ID == id {
			lastIdx := len(*orders) - 1
			(*orders)[i] = (*orders)[lastIdx]
			*orders = (*orders)[:lastIdx]
			break
		}
	}

	if err := r.saveOrders(orders); err != nil {
		r.log.Error("failed to save orders after deletion", "error", err, "order_id", id)
		return err
	}

	return nil
}

func (r *orderRepo) Close(id string) error {
	r.log.Info("closing order", "order_id", id)

	orders, err := r.loadOrders()
	if err != nil {
		r.log.Error("failed to load orders", "error", err)
		return err
	}

	for i := range *orders {
		if (*orders)[i].ID == id {
			(*orders)[i].Status = "closed"
			break
		}
	}

	if err := r.saveOrders(orders); err != nil {
		r.log.Error("failed to save orders after closing", "error", err, "order_id", id)
		return err
	}
	return nil
}
