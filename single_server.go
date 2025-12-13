package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Allow the user to set the port via command line flag "-p"
	port := flag.String("p", "8081", "server port")
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Server on port %s received request\n", *port)
		fmt.Fprintf(w, "Hello from Server %s\n", *port)
	})

	fmt.Printf("Starting server on port %s...\n", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
