package service

import (
	"fmt"
	"project-app-inventaris-cli-aditff/models"
	"project-app-inventaris-cli-aditff/repository"
)

// CategoryService interface
type CategoryService interface {
	GetAll() ([]models.Category, error)
	GetByID(id int) (*models.Category, error)
	Add(k models.Category) error
	Update(k models.Category) error
	Delete(id int) error
}

// CategoryService implementation
type categoryService struct {
	repo repository.CategoryRepository
}

// NewcategoryService create instance for category service
func NewCategoryService(r repository.CategoryRepository) CategoryService {
	return &categoryService{repo: r}
}

// GetAll retrieve all category data
func (s *categoryService) GetAll() ([]models.Category, error) {
	return s.repo.GetAll()
}

// GetByID retrieve 1 category data based on ID
func (s *categoryService) GetByID(id int) (*models.Category, error) {
	return s.repo.GetByID(id)
}

// Add save new category data with validation, name cannot be empty
func (s *categoryService) Add(k models.Category) error {
	if k.Name == "" {
		return fmt.Errorf("name tidak boleh kosong")
	}
	return s.repo.Add(k)
}

// Update update category data
func (s *categoryService) Update(k models.Category) error {
	return s.repo.Update(k)
}

// Delete delete category based on ID
func (s *categoryService) Delete(id int) error {
	return s.repo.Delete(id)
}
