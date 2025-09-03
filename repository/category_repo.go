package repository

import (
	"database/sql"
	"project-app-inventaris-cli-aditff/models"
)

// CategoryRepository interface
type CategoryRepository interface {
	GetAll() ([]models.Category, error)
	GetByID(id int) (*models.Category, error)
	Add(k models.Category) error
	Update(k models.Category) error
	Delete(id int) error
}

type CategoryRepo struct {  // Ganti 'categoryRepo' menjadi 'CategoryRepo' (huruf kapital)
	db *sql.DB
}

// NewCategoryRepository create instance for Category repository
func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &CategoryRepo{db}  // Ganti 'categoryRepo' menjadi 'CategoryRepo'
}

// GetAll retrieve all Category data
func (r *CategoryRepo) GetAll() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name, description FROM Category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Category
	for rows.Next() {
		var k models.Category
		if err := rows.Scan(&k.ID, &k.Name, &k.Description); err != nil {
			return nil, err
		}
		result = append(result, k)
	}
	return result, nil
}

// GetByID retrieve 1 Category data based on ID
func (r *CategoryRepo) GetByID(id int) (*models.Category, error) {
	row := r.db.QueryRow("SELECT id, Name, description FROM Category WHERE id = $1", id)
	var k models.Category
	if err := row.Scan(&k.ID, &k.Name, &k.Description); err != nil {
		return nil, err
	}
	return &k, nil
}

// Add save new Category data to database
func (r *CategoryRepo) Add(k models.Category) error {
	_, err := r.db.Exec("INSERT INTO Category (Name, description) VALUES ($1, $2)", k.Name, k.Description)
	return err
}

// Update update Category data
func (r *CategoryRepo) Update(k models.Category) error {
	_, err := r.db.Exec("UPDATE Category SET name=$1, description=$2 WHERE id=$3", k.Name, k.Description, k.ID)
	return err
}

// Delete delete Category based on ID
func (r *CategoryRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM Category WHERE id = $1", id)
	return err
}
