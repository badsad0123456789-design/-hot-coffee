// internal/service/order_service.go
package main

import "fmt"

type OrderService interface {
	CreateOrder(order *Order) error
	GetAllOrders() ([]*Order, error)
	GetOrderByID(id string) (*Order, error)
	UpdateOrder(order *Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
}

type OrderServiceImpl struct {
	orderRepo     OrderRepository
	menuRepo      MenuRepository
	inventoryRepo InventoryRepository
}

func NewOrderService(orderRepo OrderRepository, menuRepo MenuRepository, inventoryRepo InventoryRepository) *OrderServiceImpl {
	return &OrderServiceImpl{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *OrderServiceImpl) CreateOrder(order *Order) error {
	requiredIngredients := make(map[string]float64)

	for _, item := range order.Items {
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			return err
		}
		if menuItem == nil {
			return fmt.Errorf("Invalid product ID in order items.")
		}

		for _, ing := range menuItem.Ingredients {
			requiredIngredients[ing.IngredientID] += ing.Quantity * float64(item.Quantity)
		}
	}

	inventory, err := s.inventoryRepo.GetAll()
	if err != nil {
		return err
	}

	inventoryMap := make(map[string]float64)
	for _, inv := range inventory {
		inventoryMap[inv.IngredientID] = inv.Quantity
	}

	for ingID, reqQty := range requiredIngredients {
		availQty, ok := inventoryMap[ingID]
		if !ok || availQty < reqQty {
			invItem, _ := s.inventoryRepo.GetByID(ingID)
			name := ingID
			unit := ""
			if invItem != nil {
				name = invItem.Name
				unit = invItem.Unit
			}
			return fmt.Errorf("Insufficient inventory for ingredient '%s'. Required: %.2f%s, Available: %.2f%s.", name, reqQty, unit, availQty, unit)
		}
	}

	if err := s.inventoryRepo.DeductIngredients(requiredIngredients); err != nil {
		return err
	}

	return s.orderRepo.Create(order)
}

func (s *OrderServiceImpl) GetAllOrders() ([]*Order, error) {
	return s.orderRepo.GetAll()
}

func (s *OrderServiceImpl) GetOrderByID(id string) (*Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderServiceImpl) UpdateOrder(order *Order) error {
	return s.orderRepo.Update(order)
}

func (s *OrderServiceImpl) DeleteOrder(id string) error {
	return s.orderRepo.Delete(id)
}

func (s *OrderServiceImpl) CloseOrder(id string) error {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}
	order.Status = "closed"
	return s.orderRepo.Update(order)
}
