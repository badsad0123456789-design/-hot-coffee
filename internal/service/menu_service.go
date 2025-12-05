// internal/service/menu_service.go
package main

type MenuService interface {
	CreateMenuItem(item *MenuItem) error
	GetAllMenuItems() ([]*MenuItem, error)
	GetMenuItemByID(id string) (*MenuItem, error)
	UpdateMenuItem(item *MenuItem) error
	DeleteMenuItem(id string) error
}

type MenuServiceImpl struct {
	menuRepo MenuRepository
}

func NewMenuService(menuRepo MenuRepository) *MenuServiceImpl {
	return &MenuServiceImpl{menuRepo: menuRepo}
}

func (s *MenuServiceImpl) CreateMenuItem(item *MenuItem) error {
	return s.menuRepo.Create(item)
}

func (s *MenuServiceImpl) GetAllMenuItems() ([]*MenuItem, error) {
	return s.menuRepo.GetAll()
}

func (s *MenuServiceImpl) GetMenuItemByID(id string) (*MenuItem, error) {
	return s.menuRepo.GetByID(id)
}

func (s *MenuServiceImpl) UpdateMenuItem(item *MenuItem) error {
	return s.menuRepo.Update(item)
}

func (s *MenuServiceImpl) DeleteMenuItem(id string) error {
	return s.menuRepo.Delete(id)
}
