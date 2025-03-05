package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Updated Population Data Structure
type PopulationResponse struct {
	Data []struct {
		Code             string `json:"code"`
		Country          string `json:"country"`
		Iso3             string `json:"iso3"`
		PopulationCounts []struct {
			Year  int `json:"year"`
			Value int `json:"value"`
		} `json:"populationCounts"`
	} `json:"data"`
}

// Handler function for population API
func HandlePopulation(w http.ResponseWriter, r *http.Request) {
	// Extract country code
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 || parts[4] == "" {
		http.Error(w, `{"error": true, "message": "Missing country code"}`, http.StatusBadRequest)
		return
	}
	countryCode := parts[4]

	// Fetch population data
	url := fmt.Sprintf("http://129.241.150.113:3500/api/v0.1/countries/population?country=%s", countryCode)
	fmt.Println("Fetching population data from:", url)
	respBody, err := utils.FetchData(url)

	if err != nil {
		fmt.Println("Error fetching population data:", err)
		http.Error(w, `{"error": true, "message": "Failed to fetch population data"}`, http.StatusInternalServerError)
		return
	}

	// 🚀 Print the raw API response (DEBUGGING)
	fmt.Println("Raw response from API:", string(respBody))

	// Decode response
	var populationData PopulationResponse
	if err := json.Unmarshal(respBody, &populationData); err != nil {
		fmt.Println("Error decoding JSON:", err)
		http.Error(w, `{"error": true, "message": "Error decoding response"}`, http.StatusInternalServerError)
		return
	}

	// Check if data is empty
	if len(populationData.Data) == 0 {
		http.Error(w, `{"error": true, "message": "No population data found"}`, http.StatusNotFound)
		return
	}

	// Extract population counts
	popCounts := populationData.Data[0].PopulationCounts

	// Compute mean population
	total := 0
	for _, p := range popCounts {
		total += p.Value
	}
	meanPop := total / len(popCounts)

	// Create response
	response := struct {
		Mean   int `json:"mean"`
		Values []struct {
			Year  int `json:"year"`
			Value int `json:"value"`
		} `json:"values"`
	}{
		Mean:   meanPop,
		Values: popCounts,
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
