package routes

import (
	"net/http"
	"order-management-service/controllers"
)

func SetupRoutes(orderHandler *controllers.UserController) *http.ServeMux {

    mux := http.NewServeMux()
	
    mux.HandleFunc("GET /users", orderHandler.GetUsers)
    mux.HandleFunc("POST /users", orderHandler.CreateUser)

    return mux
}