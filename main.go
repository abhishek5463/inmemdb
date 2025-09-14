package main

import (
	"log"
	"net/http"

	"github.com/abhishek5463/inmemdb/api"
	"github.com/abhishek5463/inmemdb/repo"
	"github.com/abhishek5463/inmemdb/service"
	"github.com/gorilla/mux"
)

func main() {

	inmemRepo := repo.NewInMemoryDB()

	var svc service.Service
	{
		svc = service.NewService(inmemRepo)
		svc = service.NewLoggingMiddleware(svc)
		svc = service.NewInstrumentingMiddleware(svc)
	}

	h := api.NewHandler(svc)

	r := mux.NewRouter()

	r.HandleFunc("/records", h.UpsertHandler).Methods("POST")
	r.HandleFunc("/records/{key}", h.GetHandler).Methods("GET")
	r.HandleFunc("/records/{key}", h.DeleteHandler).Methods("DELETE")

	log.Println("🚀 server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
