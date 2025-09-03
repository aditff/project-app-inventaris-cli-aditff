package models

import "time"

type Item struct {
	ID          int
	Name        string
	CategoryID  int
	Price       float64
	PurchaseDate time.Time
}
