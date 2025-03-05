package utils

import (
	"io"
	"net/http"
)

// FetchData makes an HTTP request and returns response body as bytes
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

// CheckAPIStatus makes a simple request to check if an API is online
func CheckAPIStatus(url string) int {
	resp, err := http.Get(url)
	if err != nil {
		return 500 // Assume service is down if error occurs
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
