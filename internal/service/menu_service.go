package service

import (
	"hot-coffee/internal/repository"
	"hot-coffee/models"
)

type MenuService interface {
	CreateMenuItem(item *models.MenuItem) error
	GetAllMenuItems() ([]*models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	UpdateMenuItem(item *models.MenuItem) error
	DeleteMenuItem(id string) error
}

type MenuServiceImpl struct {
	menuRepo repository.MenuRepository
}

func NewMenuService(menuRepo repository.MenuRepository) *MenuServiceImpl {
	return &MenuServiceImpl{menuRepo: menuRepo}
}

func (s *MenuServiceImpl) CreateMenuItem(item *models.MenuItem) error {
	return s.menuRepo.Create(item)
}

func (s *MenuServiceImpl) GetAllMenuItems() ([]*models.MenuItem, error) {
	return s.menuRepo.GetAll()
}

func (s *MenuServiceImpl) GetMenuItemByID(id string) (*models.MenuItem, error) {
	return s.menuRepo.GetByID(id)
}

func (s *MenuServiceImpl) UpdateMenuItem(item *models.MenuItem) error {
	return s.menuRepo.Update(item)
}

func (s *MenuServiceImpl) DeleteMenuItem(id string) error {
	return s.menuRepo.Delete(id)
}
