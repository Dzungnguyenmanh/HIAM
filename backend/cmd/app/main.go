package main

import (
	"log"

	"github.com/example/iam-system/api"
)

func main() {
	// Create a new server
	server := api.NewServer()

	// Start the server
	log.Fatal(server.Start())
}