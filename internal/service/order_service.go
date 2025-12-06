package service

import (
	"fmt"
	"hot-coffee/internal/repository"
	"hot-coffee/models"
)

type OrderService interface {
	CreateOrder(order *models.Order) error
	GetAllOrders() ([]*models.Order, error)
	GetOrderByID(id string) (*models.Order, error)
	UpdateOrder(order *models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
}

type OrderServiceImpl struct {
	orderRepo     repository.OrderRepository
	menuRepo      repository.MenuRepository
	inventoryRepo repository.InventoryRepository
}

func NewOrderService(orderRepo repository.OrderRepository, menuRepo repository.MenuRepository, inventoryRepo repository.InventoryRepository) *OrderServiceImpl {
	return &OrderServiceImpl{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *OrderServiceImpl) CreateOrder(order *models.Order) error {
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

func (s *OrderServiceImpl) GetAllOrders() ([]*models.Order, error) {
	return s.orderRepo.GetAll()
}

func (s *OrderServiceImpl) GetOrderByID(id string) (*models.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderServiceImpl) UpdateOrder(order *models.Order) error {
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
