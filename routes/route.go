package routes

import (
	"net/http"
	"order-management-service/controllers"
)

func SetupRoutes(orderController *controllers.UserController, productController *controllers.ProductController,) *http.ServeMux {

    mux := http.NewServeMux()
	
    mux.HandleFunc("GET /users", orderController.GetUsers)
    mux.HandleFunc("POST /users", orderController.CreateUser)

    mux.HandleFunc("GET /products", productController.ListProducts)
    mux.HandleFunc("GET /products/{id}", productController.GetProductById)
    mux.HandleFunc("POST /products", productController.CreateProduct)
    mux.HandleFunc("PUT /products/{id}", productController.UpdateProduct)

    return mux
}