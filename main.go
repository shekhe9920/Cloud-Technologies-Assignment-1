package main

import (
	"country-info-service/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Register API routes
	http.HandleFunc("/countryinfo/v1/info/", handlers.HandleCountryInfo)
	http.HandleFunc("/countryinfo/v1/population/", handlers.HandlePopulation)
	http.HandleFunc("/countryinfo/v1/status/", handlers.HandleDiagnostics)

	fmt.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
