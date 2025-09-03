package repository

import (
	"database/sql"
	"project-app-inventaris-cli-aditff/models"
	"strings"
)

// ItemRepository interface
type ItemRepository interface {
	GetAll() ([]models.Item, error)
	GetByID(id int) (*models.Item, error)
	Add(b models.Item) error
	Update(b models.Item) error
	Delete(id int) error
	Search(keyword string) ([]models.Item, error)
}

type itemRepo struct {
	db *sql.DB
}

// NewItemRepository create instance for item repository
func NewItemRepository(db *sql.DB) ItemRepository {
	return &itemRepo{db}
}

// GetAll retrieve all item data
func (r *itemRepo) GetAll() ([]models.Item, error) {
	rows, err := r.db.Query("SELECT id, Name, Category_id, Price, tanggal_beli FROM Item")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Item
	for rows.Next() {
		var b models.Item
		if err := rows.Scan(&b.ID, &b.Name, &b.CategoryID, &b.Price, &b.PurchaseDate); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, nil
}

// GetByID retrieve 1 Item data based on ID
func (r *itemRepo) GetByID(id int) (*models.Item, error) {
	row := r.db.QueryRow("SELECT id, Name, Category_id, Price, tanggal_beli FROM Item WHERE id=$1", id)
	var b models.Item
	if err := row.Scan(&b.ID, &b.Name, &b.CategoryID, &b.Price, &b.PurchaseDate); err != nil {
		return nil, err
	}
	return &b, nil
}

// Add save new Item data to database
func (r *itemRepo) Add(b models.Item) error {
	_, err := r.db.Exec("INSERT INTO Item (Name, Category_id, Price, tanggal_beli) VALUES ($1, $2, $3, $4)",
		b.Name, b.CategoryID, b.Price, b.PurchaseDate)
	return err
}

// Update update Item data
func (r *itemRepo) Update(b models.Item) error {
	_, err := r.db.Exec("UPDATE Item SET Name=$1, Category_id=$2, Price=$3, tanggal_beli=$4 WHERE id=$5",
		b.Name, b.CategoryID, b.Price, b.PurchaseDate, b.ID)
	return err
}

// Delete delete item based on ID
func (r *itemRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM Item WHERE id=$1", id)
	return err
}

// Search search barang based on keyword (name)
func (r *itemRepo) Search(keyword string) ([]models.Item, error) {
	keyword = "%" + strings.ToLower(keyword) + "%"
	rows, err := r.db.Query("SELECT id, Name, Category_id, Price, tanggal_beli FROM Item WHERE LOWER(Name) LIKE $1", keyword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Item
	for rows.Next() {
		var b models.Item
		if err := rows.Scan(&b.ID, &b.Name, &b.CategoryID, &b.Price, &b.PurchaseDate); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, nil
}
