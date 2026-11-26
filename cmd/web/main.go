package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":4040", "HTTP Port for (local)host")
	flag.Parse()

	fmt.Println("Hello World!")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{id}", view)
	mux.HandleFunc("POST /add", add)
	mux.HandleFunc("/delete/{id}", delete)

	log.Printf("Server currently running on port: %s", *addr)

	err := http.ListenAndServe(*addr, mux)

	log.Fatal(err)
}
