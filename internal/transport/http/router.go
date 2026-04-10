package http

import (
	"net/http"

	"example.com/taskservice/internal/transport/http/docs"
	"example.com/taskservice/internal/transport/http/handlers"
	"github.com/gorilla/mux"
)

// NewRouter wires all HTTP routes.
func NewRouter(taskHandler *handlers.TaskHandler, docsHandler *docs.Handler) http.Handler {
	r := mux.NewRouter()

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/tasks", taskHandler.ListTasks).Methods(http.MethodGet)
	api.HandleFunc("/tasks", taskHandler.CreateTask).Methods(http.MethodPost)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.GetTask).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.UpdateTask).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.DeleteTask).Methods(http.MethodDelete)

	r.PathPrefix("/swagger/").Handler(docsHandler)

	return r
}
