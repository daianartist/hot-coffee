package dal

import (
	util "hot-coffee/internal/util"
	"hot-coffee/models"
	"sync"
)

type InventoryRepository interface {
	GetAll() ([]models.InventoryItem, error)
	GetByID(id string) (*models.InventoryItem, error)
	Save(item models.InventoryItem) error
	Update(item models.InventoryItem) error
	Delete(id string) error
}

type FileInventoryRepository struct {
	Path string
	mu   sync.Mutex
}

func NewFileInventoryRepository(path string) *FileInventoryRepository {
	return &FileInventoryRepository{Path: path}
}

func (r *FileInventoryRepository) GetAll() ([]models.InventoryItem, error) {
	var list []models.InventoryItem
	err := util.ReadJSON(r.Path, &list)
	return list, err
}

func (r *FileInventoryRepository) GetByID(id string) (*models.InventoryItem, error) {
	list, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.IngredientID == id {
			return &item, nil
		}
	}

	return nil, util.ErrNotFound
}

func (r *FileInventoryRepository) Save(item models.InventoryItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	list = append(list, item)
	return util.WriteJSON(r.Path, list)
}

func (r *FileInventoryRepository) Update(item models.InventoryItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	updated := false
	for i, inv := range list {
		if inv.IngredientID == item.IngredientID {
			list[i] = item
			updated = true
			break
		}
	}

	if !updated {
		return util.ErrNotFound
	}

	return util.WriteJSON(r.Path, list)
}

func (r *FileInventoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	newList := make([]models.InventoryItem, 0, len(list))
	found := false

	for _, inv := range list {
		if inv.IngredientID == id {
			found = true
			continue
		}
		newList = append(newList, inv)
	}

	if !found {
		return util.ErrNotFound
	}

	return util.WriteJSON(r.Path, newList)
}
