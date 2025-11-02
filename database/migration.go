package database

import "go-final-task/models"

func RunMigration() {
	// CREATE TABLES IF NOT EXISTS
	DB.AutoMigrate(&models.User{}, &models.Toko{}, &models.Alamat{}, &models.Provinsi{}, &models.Kota{}, &models.Kecamatan{}, &models.Kelurahan{}, &models.Kategori{}, &models.Produk{}, &models.Transaksi{})
}
