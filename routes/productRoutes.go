package routes

import (
	"net/http"
	"order-management-service/controllers"
)

func SetupRoutesProducts(orderHandler *controllers.ProductController) *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", orderHandler.GetProducts)
	mux.HandleFunc("POST /users", orderHandler.CreateProduct)

	return mux
}