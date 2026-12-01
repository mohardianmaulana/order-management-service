package main

import (
	"log"
	"order-management-service/databases"
	"order-management-service/models"
)

func main() {
	databases.ConnectDatabase()

	err := databases.DB.AutoMigrate(
		&models.Users{},
		&models.Products{},
		&models.Orders{},
		&models.Order_detail{},
	)

	if err != nil {
		log.Fatal("Gagal membuat tabel:", err)
	}

	log.Println("Berhasil membuat tabel")
}