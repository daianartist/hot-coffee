package service

import (
	"sort"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type PopularItem struct {
	ProductID     string `json:"product_id"`
	Name          string `json:"name"`
	TotalQuantity int    `json:"total_quantity"`
}

type ReportService interface {
	TotalSales() (float64, error)
	PopularItems() ([]PopularItem, error)
}

type reportService struct {
	orderRepo dal.OrderRepo
	menuRepo  dal.MenuRepo
}

func NewReportService(orderRepo dal.OrderRepo, menuRepo dal.MenuRepo) ReportService {
	return &reportService{
		orderRepo: orderRepo,
		menuRepo:  menuRepo,
	}
}

// total += price(product_id) * quantity
func (s *reportService) TotalSales() (float64, error) {
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return 0, err
	}

	menuItems, err := s.menuRepo.GetAll()
	if err != nil {
		return 0, err
	}

	prices := make(map[string]float64, len(*menuItems))
	for _, mi := range *menuItems {
		prices[mi.ID] = mi.Price
	}

	var total float64
	for _, o := range *orders {
		if o.Status != models.StatusClosed {
			continue
		}
		for _, it := range o.Items {
			price, ok := prices[it.ProductID]
			if !ok {
				continue
			}
			total += price * float64(it.Quantity)
		}
	}

	return total, nil
}

func (s *reportService) PopularItems() ([]PopularItem, error) {
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}

	menuItems, err := s.menuRepo.GetAll()
	if err != nil {
		return nil, err
	}

	names := make(map[string]string, len(*menuItems))
	for _, mi := range *menuItems {
		names[mi.ID] = mi.Name
	}

	// product_id -> total quantity
	counts := make(map[string]int)
	for _, o := range *orders {
		if o.Status != models.StatusClosed {
			continue
		}
		for _, it := range o.Items {
			counts[it.ProductID] += it.Quantity
		}
	}

	result := make([]PopularItem, 0, len(counts))
	for productID, qty := range counts {
		result = append(result, PopularItem{
			ProductID:     productID,
			Name:          names[productID],
			TotalQuantity: qty,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].TotalQuantity > result[j].TotalQuantity
	})

	return result, nil
}
