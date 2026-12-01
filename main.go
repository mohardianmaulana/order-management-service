package main

import (
	"log"
	"net/http"
	"order-management-service/controllers"
	"order-management-service/databases"
	// "order-management-service/models"
	"order-management-service/routes"
)

func main() {
	databases.ConnectDatabase()

	// Inisialisasi controller
    userController := &controllers.UserController{}

    // Inisialisasi routes
    router := routes.SetupRoutes(userController)

    log.Fatal(http.ListenAndServe(":8080", router))

	// err := databases.DB.AutoMigrate(
	// 	&models.Users{},
	// 	&models.Products{},
	// 	&models.Orders{},
	// 	&models.Order_detail{},
	// )

	// if err != nil {
	// 	log.Fatal("Gagal membuat tabel:", err)
	// }

	// log.Println("Berhasil membuat tabel")
}