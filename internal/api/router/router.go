package router

import (
	"mafia/internal/api/handlers"
	"net/http"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handlers.RootHandler)

	mux.HandleFunc("GET /teachers/", handlers.GetTeachersHandler)
	mux.HandleFunc("POST /teachers/", handlers.GetTeachersHandler)
	mux.HandleFunc("PUT /teachers/", handlers.GetTeachersHandler)
	mux.HandleFunc("PATCH /teachers/", handlers.GetTeachersHandler)
	mux.HandleFunc("DELETE /teachers/", handlers.GetTeachersHandler)

	mux.HandleFunc("GET /teachers/{id}", handlers.GetOneTeacherHandler)
	return mux
}
