package service

import (
	"errors"
	"project-app-inventaris-cli-aditff/models"
	"testing"
)

type fakeCategoryRepo struct{}

func (f *fakeCategoryRepo) GetAll() ([]models.Category, error) {
	return []models.Category{{ID: 1, Name: "Elektronik", Description: "Alat elektronik"}}, nil
}
func (f *fakeCategoryRepo) GetByID(id int) (*models.Category, error) {
	return &models.Category{ID: id, Name: "Dummy", Description: "Desc"}, nil
}
func (f *fakeCategoryRepo) Add(k models.Category) error {
	if k.Name == "" {
		return errors.New("Name kosong")
	}
	return nil
}
func (f *fakeCategoryRepo) Update(k models.Category) error { return nil }
func (f *fakeCategoryRepo) Delete(id int) error            { return nil }

func TestCategoryService(t *testing.T) {
	svc := NewCategoryService(&fakeCategoryRepo{})

	data, err := svc.GetAll()
	if err != nil || len(data) == 0 {
		t.Error("Gagal ambil data Category")
	}

	if err := svc.Add(models.Category{Name: ""}); err == nil {
		t.Error("Seharusnya gagal karena Name kosong")
	}

	detail, err := svc.GetByID(1)
	if err != nil || detail.ID != 1 {
		t.Error("Detail gagal")
	}
}
