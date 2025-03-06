package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test /status endpoint
func TestHandleDiagnostics(t *testing.T) {
	req, err := http.NewRequest("GET", "/countryinfo/v1/status/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleDiagnostics)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

// Test /info endpoint
func TestHandleCountryInfo(t *testing.T) {
	req, err := http.NewRequest("GET", "/countryinfo/v1/info/no", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleCountryInfo)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

// Test /population endpoint
func TestHandlePopulation(t *testing.T) {
	req, err := http.NewRequest("GET", "/countryinfo/v1/population/no", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandlePopulation)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
