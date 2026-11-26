package apitests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

type CatModel struct {
	Name      string `json:"name"`
	ID        string `json:"id,omitempty"`
	BirthDate string `json:"birthDate,omitempty"`
	Color     string `json:"color,omitempty"`
}

var baseURL = getBaseURL()

// getBaseURL keeps localhost as the default while allowing another API URL
// to be supplied by a CI environment.
func getBaseURL() string {
	if value := os.Getenv("API_BASE_URL"); value != "" {
		return value
	}
	return "http://localhost:8080/api"
}

// Global client with a proper timeout
var client = &http.Client{Timeout: 10 * time.Second}

// Wrapper to HTTP API calls, does the error handling and JSON decoding
func call(method, path string, reqBody any, code *int, result any) error {
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(method, baseURL+path, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request.
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if code != nil {
		*code = res.StatusCode
	}

	if result != nil {
		err = json.NewDecoder(res.Body).Decode(result)
	}

	return err
}
