package handler

import (
	"fmt"
	"strconv"

	"project-app-inventaris-cli-aditff/models"
	"project-app-inventaris-cli-aditff/service"
	"project-app-inventaris-cli-aditff/utils"
)

// CategoryHandler manage CLI input for inventory Category features
type CategoryHandler struct {
	Service service.CategoryService
}

// NewCategoryHandler return new handler instance for Category
func NewCategoryHandler(s service.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: s}
}

// List display all Category in table form
func (h *CategoryHandler) List() {
	data, err := h.Service.GetAll()
	if err != nil {
		fmt.Println("Gagal ambil data:", err)
		return
	}

	var rows [][]string
	for _, k := range data {
		rows = append(rows, []string{
			strconv.Itoa(k.ID), k.Name, k.Description,
		})
	}
	utils.PrintTable([]string{"ID", "Name", "Description"}, rows)
}

// Add add Category based on CLI input
func (h *CategoryHandler) Add() {
	name := utils.ReadInput("Name Category: ")
	description := utils.ReadInput("Description: ")
	err := h.Service.Add(models.Category{Name: name, Description: description})
	if err != nil {
		fmt.Println("Gagal tambah:", err)
	} else {
		fmt.Println("✅ Category ditambahkan.")
	}
}

// Detail display Category detail based on ID
func (h *CategoryHandler) Detail() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Category: "))
	data, err := h.Service.GetByID(id)
	if err != nil {
		fmt.Println("Gagal ambil detail:", err)
		return
	}
	fmt.Printf("ID: %d\nName: %s\nDescription: %s\n", data.ID, data.Name, data.Description)
}

// Update update Category based on ID
func (h *CategoryHandler) Update() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Category: "))
	name := utils.ReadInput("Name baru: ")
	description := utils.ReadInput("Description baru: ")
	err := h.Service.Update(models.Category{ID: id, Name: name, Description: description})
	if err != nil {
		fmt.Println("Gagal update:", err)
	} else {
		fmt.Println("✅ Category berhasil diupdate.")
	}
}

// Delete delete Category based on ID
func (h *CategoryHandler) Delete() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Category yang akan dihapus: "))
	err := h.Service.Delete(id)
	if err != nil {
		fmt.Println("Gagal hapus:", err)
	} else {
		fmt.Println("✅ Category berhasil dihapus.")
	}
}
