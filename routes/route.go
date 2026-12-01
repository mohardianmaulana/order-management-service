package routes

import (
	"net/http"
	"order-management-service/controllers"
)

func SetupRoutes(userController *controllers.UserController, productController *controllers.ProductController, orderController *controllers.OrderController) *http.ServeMux {

    mux := http.NewServeMux()
	
    mux.HandleFunc("GET /users", userController.GetUsers)
    mux.HandleFunc("POST /users", userController.CreateUser)

    mux.HandleFunc("GET /products", productController.ListProducts)
    mux.HandleFunc("GET /products/{id}", productController.GetProductById)
    mux.HandleFunc("POST /products", productController.CreateProduct)
    mux.HandleFunc("PUT /products/{id}", productController.UpdateProduct)

    mux.HandleFunc("POST /orders", orderController.CreateOrder)
    mux.HandleFunc("GET /orders", orderController.ListOrders)
    mux.HandleFunc("GET /orders/{id}", orderController.GetOrderDetail)
    mux.HandleFunc("PATCH /orders/{id}/cancel", orderController.CancelOrder)

    return mux
}