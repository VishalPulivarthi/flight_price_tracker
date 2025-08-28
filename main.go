package main

import (
	"flight-service/api"
	"flight-service/db"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	fmt.Println("Amadeus API Key:", os.Getenv("AMADEUS_API_KEY"))

	// Initialize SQLite database
	db.InitDB()

	// Start HTTP server
	http.HandleFunc("/flights", api.FlightsHandlerDynamic)
	fmt.Println("Flight Service running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
