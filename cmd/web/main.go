package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Hello World!")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{id}", view)
	mux.HandleFunc("POST /add", add)
	mux.HandleFunc("/delete/{id}", delete)

	err := http.ListenAndServe(":4040", mux)
	if err != nil {
		log.Fatal(err)
	}
}
