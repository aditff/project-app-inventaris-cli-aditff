package cmd

import (
	"fmt"
	"project-app-inventaris-cli-aditff/utils"

	"github.com/spf13/cobra"
)

// Execute run root command CLI
func Execute() error {
	return rootCmd.Execute()
}

// rootCmd is am main command CLI
var rootCmd = &cobra.Command{
	Use:   "inventaris",
	Short: "Aplikasi Sistem Inventaris Kantor CLI",
	Run: func(cmd *cobra.Command, args []string) {
		for {
			utils.ClearScreen()
			fmt.Println("========== SISTEM INVENTARIS KANTOR ==========")
			fmt.Println("1. Kelola Category Item")
			fmt.Println("2. Kelola Item Inventaris")
			fmt.Println("3. Laporan & Pengecekan")
			fmt.Println("4. Cari Item")
			fmt.Println("0. Keluar")
			fmt.Println("==============================================")
			choice := utils.ReadInput("Pilih menu: ")

			switch choice {
			case "1":
				handleCategoryMenu()
			case "2":
				handleItemMenu()
			case "3":
				handleLaporanMenu()
			case "4":
				keyword := utils.ReadInput("Masukkan kata kunci pencarian: ")
				itemHandler.SearchItem(keyword)
			case "0":
				fmt.Println("Terima kasih telah menggunakan aplikasi ini.")
				return
			default:
				fmt.Println("Pilihan tidak valid.")
			}
			utils.PromptEnter()
		}
	},
}

// handleCategoryMenu handle sub-menu Category
func handleCategoryMenu() {
	for {
		utils.ClearScreen()
		fmt.Println("--- Menu Category Item ---")
		fmt.Println("1. Lihat semua Category")
		fmt.Println("2. Tambah Category")
		fmt.Println("3. Lihat detail Category")
		fmt.Println("4. Update Category")
		fmt.Println("5. Hapus Category")
		fmt.Println("0. Kembali")
		choice := utils.ReadInput("Pilih menu Category: ")

		switch choice {
		case "1":
			categoryHandler.List()
		case "2":
			categoryHandler.Add()
		case "3":
			categoryHandler.Detail()
		case "4":
			categoryHandler.Update()
		case "5":
			categoryHandler.Delete()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
		utils.PromptEnter()
	}
}

// handleItemMenu handle sub-menu Item
func handleItemMenu() {
	for {
		utils.ClearScreen()
		fmt.Println("--- Menu Item Inventaris ---")
		fmt.Println("1. Lihat semua Item")
		fmt.Println("2. Tambah Item")
		fmt.Println("3. Lihat detail Item")
		fmt.Println("4. Update Item")
		fmt.Println("5. Hapus Item")
		fmt.Println("0. Kembali")
		choice := utils.ReadInput("Pilih menu Item: ")

		switch choice {
		case "1":
			itemHandler.List()
		case "2":
			itemHandler.Add()
		case "3":
			itemHandler.Detail()
		case "4":
			itemHandler.Update()
		case "5":
			itemHandler.Delete()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
		utils.PromptEnter()
	}
}

// handleLaporanMenu handle sub-menu report
func handleLaporanMenu() {
	for {
		utils.ClearScreen()
		fmt.Println("--- Menu Laporan & Pengecekan ---")
		fmt.Println("1. Item yang perlu diganti (>100 hari)")
		fmt.Println("2. Total nilai investasi & depresiasi semua item")
		fmt.Println("3. Laporan investasi & depresiasi berdasarkan ID")
		fmt.Println("0. Kembali")
		choice := utils.ReadInput("Pilih menu laporan: ")

		switch choice {
		case "1":
			itemHandler.ItemPerluDiganti()
		case "2":
			itemHandler.LaporanTotal()
		case "3":
			itemHandler.LaporanPerItem()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
		utils.PromptEnter()
	}
}
