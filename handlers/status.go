package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Track server start time
var startTime = time.Now()

// Status response structure
type StatusResponse struct {
	CountriesNowAPI  int    `json:"countriesnowapi"`
	RestCountriesAPI int    `json:"restcountriesapi"`
	Version          string `json:"version"`
	Uptime           int    `json:"uptime"`
}

// Handler function for diagnostics API
func HandleDiagnostics(w http.ResponseWriter, r *http.Request) {
	// Check external API statuses
	fmt.Println("Checking API: http://129.241.150.113:3500/api/v0.1/countries/population")
	countriesNowStatus := utils.CheckAPIStatus("http://129.241.150.113:3500/api/v0.1/countries/population")
	fmt.Println("Response Status:", countriesNowStatus)

	fmt.Println("Checking API: http://129.241.150.113:8080/v3.1/all")
	restCountriesStatus := utils.CheckAPIStatus("http://129.241.150.113:8080/v3.1/all")
	fmt.Println("Response Status:", restCountriesStatus)

	// Calculate uptime
	uptime := int(time.Since(startTime).Seconds())

	// Create response
	response := StatusResponse{
		CountriesNowAPI:  countriesNowStatus,
		RestCountriesAPI: restCountriesStatus,
		Version:          "v1",
		Uptime:           uptime,
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
