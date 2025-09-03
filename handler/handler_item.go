package handler

import (
	"fmt"
	"strconv"
	"time"

	"project-app-inventaris-cli-aditff/models"
	"project-app-inventaris-cli-aditff/service"
	"project-app-inventaris-cli-aditff/utils"
)

// ItemHandler manage CLI input for inventory Item features
type ItemHandler struct {
	Service service.ItemService
}

// NewItemHandler return new handler for Item
func NewItemHandler(s service.ItemService) *ItemHandler {
	return &ItemHandler{Service: s}
}

// List display all Item in table form
func (h *ItemHandler) List() {
	data, err := h.Service.GetAll()
	if err != nil {
		fmt.Println("Gagal ambil Item:", err)
		return
	}

	var rows [][]string
	for _, b := range data {
		days := int(time.Since(b.PurchaseDate).Hours() / 24)
		rows = append(rows, []string{
			strconv.Itoa(b.ID), b.Name, b.PurchaseDate.Format("2006-01-02"),
			fmt.Sprintf("Rp%.0f", b.Price), fmt.Sprintf("%d hari", days),
		})
	}
	utils.PrintTable([]string{"ID", "Name", "Tgl Beli", "Price", "Umur"}, rows)
}

// Add add Item based on CLI input
func (h *ItemHandler) Add() {
	name := utils.ReadInput("Name Item: ")
	categoryID, _ := strconv.Atoi(utils.ReadInput("ID Category: "))
	price, _ := strconv.ParseFloat(utils.ReadInput("Price: "), 64)
	tanggal := utils.ReadInput("Tanggal Beli (YYYY-MM-DD): ")
	tgl, _ := time.Parse("2006-01-02", tanggal)

	err := h.Service.Add(models.Item{
		Name: name, CategoryID: categoryID, Price: price, PurchaseDate: tgl,
	})
	if err != nil {
		fmt.Println("Gagal tambah Item:", err)
	} else {
		fmt.Println("✅ Item ditambahkan.")
	}
}

// Detail display 1 Item detail based on ID
func (h *ItemHandler) Detail() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Item: "))
	b, err := h.Service.GetByID(id)
	if err != nil {
		fmt.Println("Gagal ambil detail:", err)
		return
	}
	fmt.Printf("ID: %d\nName: %s\nCategory ID: %d\nPrice: Rp%.0f\nTanggal Beli: %s\n",
		b.ID, b.Name, b.CategoryID, b.Price, b.PurchaseDate.Format("2006-01-02"))
}

// Update update Item based on ID
func (h *ItemHandler) Update() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Item: "))
	name := utils.ReadInput("Name baru: ")
	categoryID, _ := strconv.Atoi(utils.ReadInput("ID Category baru: "))
	price, _ := strconv.ParseFloat(utils.ReadInput("Price baru: "), 64)
	tanggal := utils.ReadInput("Tanggal Beli baru (YYYY-MM-DD): ")
	tgl, _ := time.Parse("2006-01-02", tanggal)

	err := h.Service.Update(models.Item{
		ID: id, Name: name, CategoryID: categoryID, Price: price, PurchaseDate: tgl,
	})
	if err != nil {
		fmt.Println("Gagal update:", err)
	} else {
		fmt.Println("✅ Item berhasil diupdate.")
	}
}

// Delete delete Item based on ID
func (h *ItemHandler) Delete() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Item: "))
	err := h.Service.Delete(id)
	if err != nil {
		fmt.Println("Gagal hapus:", err)
	} else {
		fmt.Println("✅ Item dihapus.")
	}
}

// ItemPerluDiganti display Item with the age of use > 100 hari
func (h *ItemHandler) ItemPerluDiganti() {
	data, err := h.Service.ItemPerluDiganti()
	if err != nil {
		fmt.Println("Gagal ambil data:", err)
		return
	}

	var rows [][]string
	for _, b := range data {
		age := int(time.Since(b.PurchaseDate).Hours() / 24)
		rows = append(rows, []string{
			strconv.Itoa(b.ID), b.Name, b.PurchaseDate.Format("2006-01-02"),
			fmt.Sprintf("Rp%.0f", b.Price), fmt.Sprintf("%d hari", age),
		})
	}
	utils.PrintTable([]string{"ID", "Name", "Tgl Beli", "Price", "Umur"}, rows)
}

// LaporanTotal calculate total investation value after depreciation
func (h *ItemHandler) LaporanTotal() {
	total, err := h.Service.TotalInvestasi()
	if err != nil {
		fmt.Println("Gagal hitung:", err)
		return
	}
	fmt.Printf("Total nilai investasi: Rp%.2f\n", total)
}

// LaporanPerItem display 1 Item depreciation based on ID
func (h *ItemHandler) LaporanPerItem() {
	id, _ := strconv.Atoi(utils.ReadInput("ID Item: "))
	nilai, depresiasi, err := h.Service.DepresiasiItem(id)
	if err != nil {
		fmt.Println("Gagal ambil laporan:", err)
		return
	}
	fmt.Printf("Nilai sekarang: Rp%.2f\nDepresiasi: Rp%.2f\n", nilai, depresiasi)
}

// SearchItem search Item based on keyword
func (h *ItemHandler) SearchItem(keyword string) {
	data, err := h.Service.Search(keyword)
	if err != nil {
		fmt.Println("Gagal cari Item:", err)
		return
	}

	var rows [][]string
	for _, b := range data {
		rows = append(rows, []string{
			strconv.Itoa(b.ID), b.Name, b.PurchaseDate.Format("2006-01-02"),
			fmt.Sprintf("Rp%.0f", b.Price),
		})
	}
	utils.PrintTable([]string{"ID", "Name", "Tgl Beli", "Price"}, rows)
}
