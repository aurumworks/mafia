package router

import (
	"mafia/internal/api/handlers"
	"net/http"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", handlers.RootHandler)

	mux.HandleFunc("GET /teachers/", handlers.GetTeachersHandler)
	mux.HandleFunc("POST /teachers/", handlers.AddTeacherHandler)
	mux.HandleFunc("PUT /teachers/{id}", handlers.PatchTeachershandler)
	mux.HandleFunc("PATCH /teachers/{id}", handlers.PatchTeachershandler)
	mux.HandleFunc("DELETE /teachers/", handlers.GetTeachersHandler)

	mux.HandleFunc("GET /teachers/{id}", handlers.GetOneTeacherHandler)
	return mux
}
