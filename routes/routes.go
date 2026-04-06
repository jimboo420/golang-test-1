package routes

import (
	"gym-api/handlers"
	"net/http"
)

func SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Member routes
	mux.HandleFunc("GET /api/members", handlers.GetMembers)
	mux.HandleFunc("GET /api/members/{id}", handlers.GetMember)
	mux.HandleFunc("POST /api/members", handlers.CreateMember)
	mux.HandleFunc("PUT /api/members/{id}", handlers.UpdateMember)
	mux.HandleFunc("DELETE /api/members/{id}", handlers.DeleteMember)

	return mux
}
