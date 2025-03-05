package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// PopulationResponse represents the structure of population data retrieved from the external API.
type PopulationResponse struct {
	Data []struct {
		Code             string `json:"code"`    // country code (e.g., "NO" for Norway)
		Country          string `json:"country"` // full country name
		Iso3             string `json:"iso3"`    // ISO3 country code
		PopulationCounts []struct {
			Year  int `json:"year"`  // year of population data
			Value int `json:"value"` // population count for the given year
		} `json:"populationCounts"`
	} `json:"data"`
}

// HandlePopulation handles HTTP requests to retrieve population data for a specific country.
//
// The function extracts the country code from the request URL, fetches population data from an external API,
// calculates the mean population over the available years, and returns a JSON response.
//
// @param w http.ResponseWriter - Response writer to send JSON response.
// @param r *http.Request - Incoming HTTP request.
func HandlePopulation(w http.ResponseWriter, r *http.Request) {
	// Extract country code from the URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 || parts[4] == "" {
		http.Error(w, `{"error": true, "message": "Missing country code"}`, http.StatusBadRequest)
		return
	}
	countryCode := parts[4]

	// Construct API URL
	url := fmt.Sprintf("http://129.241.150.113:3500/api/v0.1/countries/population?country=%s", countryCode)
	fmt.Println("Fetching population data from:", url)

	// fetching population data from the external API
	respBody, err := utils.FetchData(url)
	if err != nil {
		fmt.Println("Error fetching population data:", err)
		http.Error(w, `{"error": true, "message": "Failed to fetch population data"}`, http.StatusInternalServerError)
		return
	}

	fmt.Println("Raw response from API:", string(respBody)) // debugging

	// decode JSON response
	var populationData PopulationResponse
	if err := json.Unmarshal(respBody, &populationData); err != nil {
		fmt.Println("Error decoding JSON:", err)
		http.Error(w, `{"error": true, "message": "Error decoding response"}`, http.StatusInternalServerError)
		return
	}

	// Checking if the response contains population data
	if len(populationData.Data) == 0 {
		http.Error(w, `{"error": true, "message": "No population data found"}`, http.StatusNotFound)
		return
	}

	// extracting population counts
	popCounts := populationData.Data[0].PopulationCounts

	// mean population
	total := 0
	for _, p := range popCounts {
		total += p.Value
	}
	meanPop := total / len(popCounts)

	// response structure
	response := struct {
		Mean   int `json:"mean"` // mean population over available years
		Values []struct {
			Year  int `json:"year"`  // year of population data
			Value int `json:"value"` // population count
		} `json:"values"`
	}{
		Mean:   meanPop,
		Values: popCounts,
	}

	// return of JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
