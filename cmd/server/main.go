package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := "8080"
	fmt.Printf("Server starting on :%s\n", port)
	// TODO: implement in Phase 2
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
