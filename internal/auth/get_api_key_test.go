package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://api.example.com/data", nil)
	req.Header.Set("Authorization", "ApiKey token123")
	req.Header.Set("User-Agent", "MyApp/1.0")

	if str, _ := GetAPIKey(req.Header); str == "token123" {
		t.Fatalf("expected: %v, got: %v", "token123", str)
	}

}
