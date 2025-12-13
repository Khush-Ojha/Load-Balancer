package main

import (
	"fmt"
	"log"
	"net/http"
)

func startServer(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Received request on %s\n", port)
		fmt.Fprintf(w, "Hello from Server %s\n", port)
	})
	log.Fatal(http.ListenAndServe(port, mux))
}

func main() {
	go startServer(":8081")
	go startServer(":8082")
	startServer(":8083")
}
