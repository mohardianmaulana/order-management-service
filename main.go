package main

import (
	"log"
	"net/http"
	"order-management-service/controllers"
	"order-management-service/databases"
	"order-management-service/repositories"
	"order-management-service/services"

	// "order-management-service/models"
	"order-management-service/routes"
)

func main() {
	databases.ConnectDatabase()

	// Repository
    userRepository := repositories.NewUserRepository(databases.DB)
    productRepository := repositories.NewProductRepository(databases.DB)
    orderRepository := repositories.NewOrderRepository(databases.DB)

    // Service
    userService := services.NewUserService(userRepository)
    productService := services.NewProductService(productRepository)
    orderService := services.NewOrderService(orderRepository)

    // Controller
    userController := controllers.NewUserController(userService)
    productController := controllers.NewProductController(productService)
    orderController := controllers.NewOrderController(orderService)

    // Inisialisasi routes
    router := routes.SetupRoutes(userController, productController, orderController)

	log.Println("Server berjalan di port 8080")

    log.Fatal(http.ListenAndServe(":8080", router))

	// Uncomment bagian ini untuk migrate tabel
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