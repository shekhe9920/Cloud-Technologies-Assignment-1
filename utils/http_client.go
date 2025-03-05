package utils

import (
	"io"
	"net/http"
)

// FetchData sends an HTTP GET request to the specified URL and returns the response body as a byte slice.
// It returns an error if the request fails or if there is an issue reading the response body.
//
// Parameters:
// - url (string): The URL to fetch data from.
//
// Returns:
// - ([]byte): The response body as a byte slice.
// - (error): An error if the request or reading fails.
func FetchData(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

// CheckAPIStatus checks the availability of an API by sending a simple GET request.
// If the request fails, it returns 500 to indicate that the service might be down.
// Otherwise, it returns the HTTP status code of the response.
//
// Parameters:
// - url (string): The URL of the API to check.
//
// Returns:
// - (int): The HTTP status code of the API response, or 500 if the request fails.
func CheckAPIStatus(url string) int {
	resp, err := http.Get(url)

	if err != nil {
		return 500 // Assuming service is down if error occurs
	}

	defer resp.Body.Close()
	return resp.StatusCode
}
