package service

import (
	"errors"
	"project-app-inventaris-cli-aditff/models"
	"testing"
	"time"
)

type fakeItemRepo struct{}

func (f *fakeItemRepo) GetAll() ([]models.Item, error) {
	return []models.Item{{ID: 1, Name: "Laptop", Price: 1000000, PurchaseDate: time.Now().AddDate(0, 0, -200)}}, nil
}
func (f *fakeItemRepo) GetByID(id int) (*models.Item, error) {
	return &models.Item{ID: id, Name: "Laptop", Price: 1000000, PurchaseDate: time.Now().AddDate(0, 0, -300)}, nil
}
func (f *fakeItemRepo) Add(b models.Item) error {
	if b.Name == "" {
		return errors.New("Name kosong")
	}
	return nil
}
func (f *fakeItemRepo) Update(b models.Item) error { return nil }
func (f *fakeItemRepo) Delete(id int) error          { return nil }
func (f *fakeItemRepo) Search(k string) ([]models.Item, error) {
	return []models.Item{{ID: 1, Name: "Cari", Price: 123, PurchaseDate: time.Now()}}, nil
}

func TestItemService(t *testing.T) {
	svc := NewItemService(&fakeItemRepo{})

	list, _ := svc.GetAll()
	if len(list) == 0 {
		t.Error("Item kosong")
	}

	err := svc.Add(models.Item{Name: ""})
	if err == nil {
		t.Error("Seharusnya error karena Name kosong")
	}

	_, _, err = svc.DepresiasiItem(1)
	if err != nil {
		t.Error("Gagal hitung depresiasi")
	}

	ganti, _ := svc.ItemPerluDiganti()
	if len(ganti) == 0 {
		t.Error("Seharusnya ada Item yang perlu diganti")
	}
}
