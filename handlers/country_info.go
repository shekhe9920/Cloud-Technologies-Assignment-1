package handlers

import (
	"country-info-service/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// CountryInfo represents the structure of a country's information retrieved from the external API.
type CountryInfo struct {
	Name struct {
		Common   string `json:"common"`   // Common name of the country
		Official string `json:"official"` // Official name of the country
	} `json:"name"`
	Continents []string          `json:"continents"` // List of continents the country belongs to
	Population int               `json:"population"` // Population count
	Languages  map[string]string `json:"languages"`  // Map of language codes to language names
	Borders    []string          `json:"borders"`    // List of border countries
	Flags      struct {
		Png string `json:"png"` // URL to PNG format of the country flag
		Svg string `json:"svg"` // URL to SVG format of the country flag
	} `json:"flags"`
	Capital []string `json:"capital"` // List of capital cities
}

// HandleCountryInfo handles HTTP requests to retrieve country information by country code.
//
// The function extracts the country code from the request URL, fetches data from an external API,
// decodes the JSON response, and returns the structured country information.
//
// @param w http.ResponseWriter - Response writer to send JSON response.
// @param r *http.Request - Incoming HTTP request.
func HandleCountryInfo(w http.ResponseWriter, r *http.Request) {
	// Extract country code from the URL path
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

	fmt.Println("Raw response:", string(respBody)) // debugging line

	// Decode JSON response
	var countryData []CountryInfo
	if err := json.Unmarshal(respBody, &countryData); err != nil {
		http.Error(w, `{"error": true, "message": "Error decoding response"}`, http.StatusInternalServerError)
		return
	}

	// Return the first country from the response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(countryData[0])
}
