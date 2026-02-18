package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
)

const defaultEndpointURL = "http://localhost:8080"

func baseURL() string {
	if v := os.Getenv("API_BASE_URL"); v != "" {
		return v
	}
	return defaultEndpointURL
}

type saveRequest struct {
	ExternalID  string `json:"external_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DateOfBirth string `json:"date_of_birth"`
}

type customerResponse struct {
	ExternalID  string `json:"external_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DateOfBirth string `json:"date_of_birth"`
}

// saveCustomer helper returns saved customer or fails the test.
func saveCustomer(t *testing.T, req saveRequest) customerResponse {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	resp, err := http.Post(baseURL()+"/save/", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /save/: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /save/ returned %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	var got customerResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return got
}

// getCustomer returns the customer by `id` or fails the test.
func getCustomer(t *testing.T, id string) customerResponse {
	t.Helper()
	resp, err := http.Get(fmt.Sprintf("%s/%s", baseURL(), id))
	if err != nil {
		t.Fatalf("GET /%s: %v", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /%s returned %d, want %d", id, resp.StatusCode, http.StatusOK)
	}

	var got customerResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return got
}

// TestSaveAndGet tests the full workflow - save and get.
func TestSaveAndGet(t *testing.T) {
	req := saveRequest{
		ExternalID:  "75d3f1f0-3124-4852-bf87-a50d73930ebd",
		Name:        "Tom Atom",
		Email:       "tom@example.com",
		DateOfBirth: "2020-01-01T12:12:34+00:00",
	}

	// Save.
	saved := saveCustomer(t, req)
	if saved.ExternalID != req.ExternalID {
		t.Errorf("saved external_id = %q, want %q", saved.ExternalID, req.ExternalID)
	}
	if saved.Name != req.Name {
		t.Errorf("saved name = %q, want %q", saved.Name, req.Name)
	}
	if saved.Email != req.Email {
		t.Errorf("saved email = %q, want %q", saved.Email, req.Email)
	}

	// Get and compare.
	got := getCustomer(t, req.ExternalID)
	if got.ExternalID != req.ExternalID {
		t.Errorf("got external_id = %q, want %q", got.ExternalID, req.ExternalID)
	}
	if got.Name != req.Name {
		t.Errorf("got name = %q, want %q", got.Name, req.Name)
	}
	if got.Email != req.Email {
		t.Errorf("got email = %q, want %q", got.Email, req.Email)
	}
}

// TestGetNonExistingCustomer tries to get a customer that doesn't exist.
func TestGetNonExistingCustomer(t *testing.T) {
	id := "00000000-0000-0000-0000-000000000000"
	resp, err := http.Get(fmt.Sprintf("%s/%s", baseURL(), id))
	if err != nil {
		t.Fatalf("GET /%s: %v", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// TestGetInvalidID tries to get a non-UUID ID.
func TestGetInvalidID(t *testing.T) {
	id := "notauuid"
	resp, err := http.Get(fmt.Sprintf("%s/%s", baseURL(), id))
	if err != nil {
		t.Fatalf("GET /%s: %v", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

// TestSaveMissingFields tests that all fields are mandatory.
func TestSaveMissingFields(t *testing.T) {
	tests := []struct {
		name string
		body saveRequest
	}{
		{
			name: "missing external_id",
			body: saveRequest{Name: "Test", Email: "test@example.com", DateOfBirth: "2000-01-01T00:00:00Z"},
		},
		{
			name: "missing name",
			body: saveRequest{ExternalID: "7001dc73-52f5-402d-b533-11c538d6400c", Email: "test@example.com", DateOfBirth: "2000-01-01T00:00:00Z"},
		},
		{
			name: "missing email",
			body: saveRequest{ExternalID: "7001dc73-52f5-402d-b533-11c538d6400c", Name: "Test", DateOfBirth: "2000-01-01T00:00:00Z"},
		},
		{
			name: "missing date of birth",
			body: saveRequest{ExternalID: "7001dc73-52f5-402d-b533-11c538d6400c", Name: "Test", Email: "test@example.com"},
		},
		{
			name: "all empty",
			body: saveRequest{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			resp, err := http.Post(
				baseURL()+"/save/",
				"application/json",
				bytes.NewReader(body),
			)
			if err != nil {
				t.Fatalf("POST /save/: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
		})
	}
}

// TestUpdateExistingCustomer save and then updates a customer.
func TestUpdateExistingCustomer(t *testing.T) {
	const id = "c88073f3-5cf1-404e-ae73-61bf3a04d9ea"

	// Save.
	original := saveRequest{
		ExternalID:  id,
		Name:        "Bob Dylan",
		Email:       "bob@dylan.com",
		DateOfBirth: "1950-08-21T00:00:00Z",
	}
	saveCustomer(t, original)

	// Update.
	updated := saveRequest{
		ExternalID:  id,
		Name:        "Karel Gott",
		Email:       "karel@gott.cz",
		DateOfBirth: "1945-06-20T01:01:01Z",
	}
	saveCustomer(t, updated)

	// Get - updated is expected.
	got := getCustomer(t, id)
	if got.Name != updated.Name {
		t.Errorf("name after update = %q, want %q", got.Name, updated.Name)
	}
	if got.Email != updated.Email {
		t.Errorf("email after update = %q, want %q", got.Email, updated.Email)
	}
	if got.DateOfBirth != updated.DateOfBirth {
		t.Errorf("date of birth after update = %q, want %q", got.DateOfBirth, updated.DateOfBirth)
	}
}
