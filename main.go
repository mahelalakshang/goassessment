package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/hello-world", HelloWorldHandler)

	log.Println("🚀 Server running on port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
