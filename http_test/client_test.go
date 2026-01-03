package httptest

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"testing"
)

func TestGet(t *testing.T) {
	// Define the body data
	bodyData := []byte(`{"name": "SAP"}`)

	// Create a new request with the specified body
	req, err := http.NewRequest("GET", "http://localhost:8080/helloName", bytes.NewBuffer(bodyData))
	if err != nil {
		log.Println("Error creating request:", err)
		return
	}

	// Set content type if necessary
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("", err)
	}
	log.Println(string(body))
}
