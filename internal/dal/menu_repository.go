package dal

import (
	"hot-coffee/internal/util"
	"hot-coffee/models"
	"sync"
)

type MenuRepository interface {
	GetAll() ([]models.MenuItem, error)
	GetByID(id string) (*models.MenuItem, error)
	Save(item models.MenuItem) error
	Update(item models.MenuItem) error
	Delete(id string) error
}

type FileMenuRepository struct {
	Path string
	mu   sync.Mutex
}

func NewFileMenuRepository(path string) *FileMenuRepository {
	return &FileMenuRepository{Path: path}
}

func (r *FileMenuRepository) GetAll() ([]models.MenuItem, error) {
	var list []models.MenuItem
	if err := util.ReadJSON(r.Path, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.MenuItem{}
	}
	return list, nil
}

func (r *FileMenuRepository) GetByID(id string) (*models.MenuItem, error) {
	list, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, m := range list {
		if m.ID == id {
			item := m
			return &item, nil
		}
	}

	return nil, util.ErrNotFound
}

func (r *FileMenuRepository) Save(item models.MenuItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	list = append(list, item)
	return util.WriteJSON(r.Path, list)
}

func (r *FileMenuRepository) Update(item models.MenuItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	updated := false
	for i, m := range list {
		if m.ID == item.ID {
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

func (r *FileMenuRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list, err := r.GetAll()
	if err != nil {
		return err
	}

	newList := make([]models.MenuItem, 0, len(list))
	found := false

	for _, m := range list {
		if m.ID == id {
			found = true
			continue
		}
		newList = append(newList, m)
	}

	if !found {
		return util.ErrNotFound
	}

	return util.WriteJSON(r.Path, newList)
}
