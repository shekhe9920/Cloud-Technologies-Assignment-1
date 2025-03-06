package main

import (
	"country-info-service/handlers"
	"fmt"
	"log"
	"net/http"
)

// welcomeHandler serves a basic message when accessing "/".
func welcomeHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("Welcome to the Country Info API! Use /countryinfo/v1/status/ to check API status."))
	if err != nil {
		fmt.Println("Error writing response:", err)
	}
}

// main initializes and starts the HTTP server for the Country Info Service.
//
// The server registers the following API routes:
// - `/countryinfo/v1/info/{countryCode}`: Retrieves country information.
// - `/countryinfo/v1/population/{countryCode}`: Retrieves population data for a country.
// - `/countryinfo/v1/status/`: Provides server diagnostics and external API status.
//
// The server runs on port 8080.
//
// API Requests:
//
//	curl http://localhost:8080/countryinfo/v1/info/NO
//	curl http://localhost:8080/countryinfo/v1/population/NO
//	curl http://localhost:8080/countryinfo/v1/status/
func main() {
	// register API routes'
	http.HandleFunc("/", welcomeHandler)
	http.HandleFunc("/countryinfo/v1/info/", handlers.HandleCountryInfo)
	http.HandleFunc("/countryinfo/v1/population/", handlers.HandlePopulation)
	http.HandleFunc("/countryinfo/v1/status/", handlers.HandleDiagnostics)

	// start the HTTP server
	fmt.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
