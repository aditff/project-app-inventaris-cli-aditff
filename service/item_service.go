package service

import (
	"fmt"
	"math"
	"time"

	"project-app-inventaris-cli-aditff/models"
	"project-app-inventaris-cli-aditff/repository"
)

// ItemService interface
type ItemService interface {
	GetAll() ([]models.Item, error)
	GetByID(id int) (*models.Item, error)
	Add(b models.Item) error
	Update(b models.Item) error
	Delete(id int) error
	Search(keyword string) ([]models.Item, error)
	ItemPerluDiganti() ([]models.Item, error)
	TotalInvestasi() (float64, error)
	DepresiasiItem(id int) (float64, float64, error)
}

// ItemService implementation
type itemService struct {
	repo repository.ItemRepository
}

// NewItemService create instance for Item service
func NewItemService(r repository.ItemRepository) ItemService {
	return &itemService{repo: r} // Change to return pointer to itemService
}

// GetAll retrieve all Item data
func (s *itemService) GetAll() ([]models.Item, error) { // Pointer receiver (*itemService)
	return s.repo.GetAll()
}

// GetByID retrieve 1 Item data based on ID
func (s *itemService) GetByID(id int) (*models.Item, error) { // Pointer receiver (*itemService)
	return s.repo.GetByID(id)
}

// Add save new Item data with validation, name cannot be empty
func (s *itemService) Add(b models.Item) error { // Pointer receiver (*itemService)
	if b.Name == "" {
		return fmt.Errorf("name tidak boleh kosong")
	}
	return s.repo.Add(b)
}

// Update update Item data
func (s *itemService) Update(b models.Item) error { // Pointer receiver (*itemService)
	return s.repo.Update(b)
}

// Delete delete Item based on ID
func (s *itemService) Delete(id int) error { // Pointer receiver (*itemService)
	return s.repo.Delete(id)
}

// Search search Item based on keyword (name)
func (s *itemService) Search(keyword string) ([]models.Item, error) { // Pointer receiver (*itemService)
	return s.repo.Search(keyword)
}

// ItemPerluDiganti return Item with the age of use > 100 days
func (s *itemService) ItemPerluDiganti() ([]models.Item, error) { // Pointer receiver (*itemService)
	Items, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var result []models.Item
	now := time.Now()
	for _, b := range Items {
		if int(now.Sub(b.PurchaseDate).Hours()/24) > 100 {
			result = append(result, b)
		}
	}
	return result, nil
}

// TotalInvestasi calculate the total value of Item after depreciation
func (s *itemService) TotalInvestasi() (float64, error) { // Pointer receiver (*itemService)
	Items, err := s.repo.GetAll()
	if err != nil {
		return 0, err
	}

	now := time.Now()
	total := 0.0
	for _, b := range Items {
		age := now.Sub(b.PurchaseDate).Hours() / 24 / 365
		value := b.Price * math.Pow(0.8, age) // depresiasi saldo menurun 20%
		total += value
	}
	return total, nil
}

// DepresiasiItem calculate the present value and depreciation of 1 Item based on ID
func (s *itemService) DepresiasiItem(id int) (float64, float64, error) { // Pointer receiver (*itemService)
	b, err := s.repo.GetByID(id)
	if err != nil {
		return 0, 0, err
	}

	now := time.Now()
	age := now.Sub(b.PurchaseDate).Hours() / 24 / 365
	nilai := b.Price * math.Pow(0.8, age)
	depresiasi := b.Price - nilai
	return nilai, depresiasi, nil
}
