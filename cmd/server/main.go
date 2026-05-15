package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/risav/advertgo/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	defaultHandler := handler.DefaultHandler{}
	mux.Handle("/", &defaultHandler)
	// mux.Handle("/", http.NotFoundHandler())

	userHandler := handler.NewUserHandler()
	mux.HandleFunc("/user", userHandler.GetAllUser)

	port := ":8080"
	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	fmt.Printf("starting the go Server on port: %s....", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
