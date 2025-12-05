// internal/service/report_service.go
package main

type ReportService interface {
	GetTotalSales() (float64, error)
	GetPopularItems() ([]map[string]interface{}, error)
}

type ReportServiceImpl struct {
	orderRepo OrderRepository
	menuRepo  MenuRepository
}

func NewReportService(orderRepo OrderRepository, menuRepo MenuRepository) *ReportServiceImpl {
	return &ReportServiceImpl{
		orderRepo: orderRepo,
		menuRepo:  menuRepo,
	}
}

func (s *ReportServiceImpl) GetTotalSales() (float64, error) {
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return 0, err
	}

	var total float64
	for _, order := range orders {
		if order.Status == "closed" {
			for _, item := range order.Items {
				menuItem, err := s.menuRepo.GetByID(item.ProductID)
				if err != nil {
					continue
				}
				if menuItem != nil {
					total += menuItem.Price * float64(item.Quantity)
				}
			}
		}
	}

	return total, nil
}

func (s *ReportServiceImpl) GetPopularItems() ([]map[string]interface{}, error) {
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}

	itemCounts := make(map[string]int)
	for _, order := range orders {
		if order.Status == "closed" {
			for _, item := range order.Items {
				itemCounts[item.ProductID] += item.Quantity
			}
		}
	}

	var popular []map[string]interface{}
	for productID, count := range itemCounts {
		menuItem, err := s.menuRepo.GetByID(productID)
		if err != nil || menuItem == nil {
			continue
		}
		popular = append(popular, map[string]interface{}{
			"product_id": productID,
			"name":       menuItem.Name,
			"count":      count,
		})
	}

	return popular, nil
}
