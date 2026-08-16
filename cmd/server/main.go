package main

import (
	"log"
	"net/http"

	"tile-repair/internal/domain"
	"tile-repair/internal/httpapi"
	"tile-repair/internal/storage"
)

func main() {
	store := storage.NewMemoryStore()
	service := domain.NewService(store)
	handler := httpapi.NewHandler(service)

	log.Println("古建瓦件修配登记服务启动，监听 :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
