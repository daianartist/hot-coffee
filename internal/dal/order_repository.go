package dal

import (
	"errors"
	"hot-coffee/internal/util"
	"hot-coffee/models"
	"sync"
)

type OrderRepository interface {
	GetAll() ([]models.Order, error)
	GetByID(id string) (*models.Order, error)
	Save(order models.Order) error
	Update(order models.Order) error
	Delete(id string) error
}

type FileOrderRepository struct {
	Path string
	mu   sync.Mutex
}

func NewFileOrderRepository(path string) *FileOrderRepository {
	return &FileOrderRepository{Path: path}
}

func (r *FileOrderRepository) GetAll() ([]models.Order, error) {
	var list []models.Order
	err := util.ReadJSON(r.Path, &list)
	return list, err
}

func (r *FileOrderRepository) GetByID(id string) (*models.Order, error) {
	list, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, o := range list {
		if o.ID == id {
			return &o, nil
		}
	}

	return nil, errors.New("order not found")
}

func (r *FileOrderRepository) Save(order models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	list = append(list, order)
	return util.WriteJSON(r.Path, list)
}

func (r *FileOrderRepository) Update(order models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	updated := false
	for i, o := range list {
		if o.ID == order.ID {
			list[i] = order
			updated = true
			break
		}
	}

	if !updated {
		return errors.New("order not found")
	}

	return util.WriteJSON(r.Path, list)
}

func (r *FileOrderRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	newList := []models.Order{}
	for _, o := range list {
		if o.ID != id {
			newList = append(newList, o)
		}
	}

	return util.WriteJSON(r.Path, newList)
}
