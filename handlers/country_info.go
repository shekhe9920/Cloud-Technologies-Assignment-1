package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Struct for Country Info Response (Updated)
type CountryInfo struct {
	Name struct {
		Common   string `json:"common"`
		Official string `json:"official"`
	} `json:"name"`
	Continents []string          `json:"continents"`
	Population int               `json:"population"`
	Languages  map[string]string `json:"languages"`
	Borders    []string          `json:"borders"`
	Flags      struct {
		Png string `json:"png"`
		Svg string `json:"svg"`
	} `json:"flags"`
	Capital []string `json:"capital"`
}

// Handler function for country info API
func HandleCountryInfo(w http.ResponseWriter, r *http.Request) {
	// Extract country code from URL
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 || parts[4] == "" {
		http.Error(w, `{"error": true, "message": "Missing country code"}`, http.StatusBadRequest)
		return
	}
	countryCode := parts[4]

	// Fetch country data from external API
	url := fmt.Sprintf("http://129.241.150.113:8080/v3.1/alpha/%s", countryCode)
	fmt.Println("Fetching country info from:", url)
	respBody, err := utils.FetchData(url)

	if err != nil {
		fmt.Println("Error fetching country info:", err)
		http.Error(w, `{"error": true, "message": "Failed to fetch country info"}`, http.StatusInternalServerError)
		return
	}

	fmt.Println("Raw response:", string(respBody)) // Debugging line

	// Decode JSON response
	var countryData []CountryInfo
	if err := json.Unmarshal(respBody, &countryData); err != nil {
		http.Error(w, `{"error": true, "message": "Error decoding response"}`, http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(countryData[0])
}
