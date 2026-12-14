package service

import (
	"encoding/json"
	"net/http"
)

type createUrlInput struct {
	URL string `json:"url"`
}

func CreateUrlHandler(w http.ResponseWriter, r *http.Request) (ipt string, error error) {
	if r.Method != http.MethodPost {
		http.Error(w, "Methods not allowed", http.StatusMethodNotAllowed)
		return "",nil 
	}

	var input createUrlInput
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return "", err
	}

	if input.URL == "" {
		http.Error(w, "URL not provided", http.StatusBadRequest)
		return "", err
	}
	return input.URL, nil

}
