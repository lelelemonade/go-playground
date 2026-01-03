package httptest

import (
	"encoding/json"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"testing"
)

type Request struct {
	Name string `json:"name"`
}

type Response struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func TestHttp(t *testing.T) {
	http.HandleFunc("/hello", Hello)
	http.HandleFunc("/helloName", HelloName)
	http.ListenAndServe(":8080", nil)
}

func HelloName(w http.ResponseWriter, r *http.Request) {
	var request Request
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := Response{
		Message: "Hello, " + request.Name,
		Status:  200,
	}
	// w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func Hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, %s!", r.URL.Path[1:])
}
