package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// startTime records the time when the server started.
var startTime = time.Now()

// StatusResponse represents the structure of the diagnostics API response.
type StatusResponse struct {
	CountriesNowAPI  int    `json:"countriesnowapi"`  // Status of CountriesNow API
	RestCountriesAPI int    `json:"restcountriesapi"` // Status of RestCountries API
	Version          string `json:"version"`          // API version
	Uptime           int    `json:"uptime"`           // Server uptime in seconds
}

// HandleDiagnostics handles HTTP requests for the diagnostics API.
// It checks the availability of external APIs, calculates the server uptime,
// and responds with the current status in JSON format.
//
// @param w http.ResponseWriter - Response writer to send JSON response
// @param r *http.Request - Incoming HTTP request
func HandleDiagnostics(w http.ResponseWriter, r *http.Request) {
	// Check external API statuses
	fmt.Println("Checking API: http://129.241.150.113:3500/api/v0.1/countries/population")
	countriesNowStatus := utils.CheckAPIStatus("http://129.241.150.113:3500/api/v0.1/countries/population")
	fmt.Println("Response Status:", countriesNowStatus)

	fmt.Println("Checking API: http://129.241.150.113:8080/v3.1/all")
	restCountriesStatus := utils.CheckAPIStatus("http://129.241.150.113:8080/v3.1/all")
	fmt.Println("Response Status:", restCountriesStatus)

	// Calculate uptime in seconds
	uptime := int(time.Since(startTime).Seconds())

	// Create the status response
	response := StatusResponse{
		CountriesNowAPI:  countriesNowStatus,
		RestCountriesAPI: restCountriesStatus,
		Version:          "v1",
		Uptime:           uptime,
	}

	// Setting JSON response headers and return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
