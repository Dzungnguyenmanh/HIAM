package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// DogBreed represents a dog breed returned from the Dog API
type DogBreed struct {
	Weight      BreedWeight `json:"weight"`
	Height      BreedHeight `json:"height"`
	ID          int         `json:"id"`
	Name        string      `json:"name"`
	BreedGroup  string      `json:"breed_group"`
	LifeSpan    string      `json:"life_span"`
	Temperament string      `json:"temperament"`
	Origin      string      `json:"origin"`
	ReferenceID string      `json:"reference_image_id"`
}

// BreedWeight represents the weight of a dog breed
type BreedWeight struct {
	Imperial string `json:"imperial"`
	Metric   string `json:"metric"`
}

// BreedHeight represents the height of a dog breed
type BreedHeight struct {
	Imperial string `json:"imperial"`
	Metric   string `json:"metric"`
}

// DogAPIClient is a client for the Dog API
type DogAPIClient struct {
	BaseURL    string
	HTTPClient *http.Client
	APIKey     string
}

// NewDogAPIClient creates a new Dog API client
func NewDogAPIClient(apiKey string) *DogAPIClient {
	return &DogAPIClient{
		BaseURL: "https://api.thedogapi.com/v1",
		HTTPClient: &http.Client{
			Timeout: time.Second * 10,
		},
		APIKey: apiKey,
	}
}

// GetBreeds fetches all dog breeds from the Dog API
func (c *DogAPIClient) GetBreeds() ([]DogBreed, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/breeds", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var breeds []DogBreed
	if err := json.NewDecoder(resp.Body).Decode(&breeds); err != nil {
		return nil, err
	}

	return breeds, nil
}

// GetBreedByID fetches a specific dog breed by ID
func (c *DogAPIClient) GetBreedByID(id int) (*DogBreed, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/breeds/"+fmt.Sprintf("%d", id), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var breed DogBreed
	if err := json.NewDecoder(resp.Body).Decode(&breed); err != nil {
		return nil, err
	}

	return &breed, nil
}

// DogAPIHandler is a handler for the Dog API
type DogAPIHandler struct {
	client DogAPIClientInterface
}

// DogAPIClientInterface is an interface for the Dog API client
type DogAPIClientInterface interface {
	GetBreeds() ([]DogBreed, error)
	GetBreedByID(id int) (*DogBreed, error)
}

// NewDogAPIHandler creates a new Dog API handler
func NewDogAPIHandler(client DogAPIClientInterface) *DogAPIHandler {
	return &DogAPIHandler{client: client}
}

// GetBreeds handles the GET /api/dogs request
func (h *DogAPIHandler) GetBreeds(c *gin.Context) {
	breeds, err := h.client.GetBreeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, breeds)
}

// GetBreedByID handles the GET /api/dogs/:id request
func (h *DogAPIHandler) GetBreedByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	// Convert id to int
	var idInt int
	if _, err := fmt.Sscanf(id, "%d", &idInt); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID must be an integer"})
		return
	}

	breed, err := h.client.GetBreedByID(idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, breed)
}

// MockDogAPIClient is a mock implementation of the Dog API client
type MockDogAPIClient struct {
	DogAPIClient
}

// GetBreeds returns mock breed data
func (m *MockDogAPIClient) GetBreeds() ([]DogBreed, error) {
	return []DogBreed{
		{
			ID:   1,
			Name: "Labrador Retriever",
			Weight: BreedWeight{
				Imperial: "55 - 80",
				Metric:   "25 - 36",
			},
			Height: BreedHeight{
				Imperial: "21.5 - 24.5",
				Metric:   "55 - 62",
			},
			BreedGroup:  "Sporting",
			LifeSpan:    "10 - 13 years",
			Temperament: "Kind, Outgoing, Agile, Gentle, Intelligent, Trusting, Even Tempered",
		},
		{
			ID:   2,
			Name: "German Shepherd",
			Weight: BreedWeight{
				Imperial: "50 - 90",
				Metric:   "23 - 41",
			},
			Height: BreedHeight{
				Imperial: "22 - 26",
				Metric:   "56 - 66",
			},
			BreedGroup:  "Herding",
			LifeSpan:    "10 - 12 years",
			Temperament: "Alert, Loyal, Obedient, Curious, Confident, Intelligent, Watchful, Courageous",
		},
	}, nil
}

// GetBreedByID returns a mock breed
func (m *MockDogAPIClient) GetBreedByID(id int) (*DogBreed, error) {
	breeds, _ := m.GetBreeds()
	for _, breed := range breeds {
		if breed.ID == id {
			return &breed, nil
		}
	}
	return nil, fmt.Errorf("breed not found")
}

// Test for DogAPIHandler
func TestDogAPIHandler_GetBreeds(t *testing.T) {
	// Create a mock client
	mockClient := &MockDogAPIClient{}
	
	// Create a handler with the mock client
	handler := NewDogAPIHandler(mockClient)
	
	// Create a test context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Call the handler
	handler.GetBreeds(c)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var breeds []DogBreed
	if err := json.Unmarshal(w.Body.Bytes(), &breeds); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	if len(breeds) != 2 {
		t.Errorf("Expected 2 breeds, got %d", len(breeds))
	}
	
	if breeds[0].Name != "Labrador Retriever" {
		t.Errorf("Expected breed name 'Labrador Retriever', got '%s'", breeds[0].Name)
	}
}

func TestDogAPIHandler_GetBreedByID(t *testing.T) {
	// Create a mock client
	mockClient := &MockDogAPIClient{}
	
	// Create a handler with the mock client
	handler := NewDogAPIHandler(mockClient)
	
	// Create a test context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Set up the context with parameters
	c.Params = gin.Params{
		{Key: "id", Value: "1"},
	}
	
	// Call the handler
	handler.GetBreedByID(c)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var breed DogBreed
	if err := json.Unmarshal(w.Body.Bytes(), &breed); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	if breed.ID != 1 {
		t.Errorf("Expected breed ID 1, got %d", breed.ID)
	}
	
	if breed.Name != "Labrador Retriever" {
		t.Errorf("Expected breed name 'Labrador Retriever', got '%s'", breed.Name)
	}
}

// Integration test with real API
func TestDogAPIIntegration(t *testing.T) {
	// Skip if not running integration tests
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Get API key from environment variable
	apiKey := os.Getenv("DOG_API_KEY")
	if apiKey == "" {
		t.Skip("DOG_API_KEY environment variable not set")
	}

	// Create a real client
	client := NewDogAPIClient(apiKey)

	// Test GetBreeds
	breeds, err := client.GetBreeds()
	if err != nil {
		t.Fatalf("Error getting breeds: %v", err)
	}

	if len(breeds) == 0 {
		t.Error("Expected at least one breed, got none")
	}

	// Test GetBreedByID
	if len(breeds) > 0 {
		breedID := breeds[0].ID
		breed, err := client.GetBreedByID(breedID)
		if err != nil {
			t.Fatalf("Error getting breed by ID: %v", err)
		}

		if breed.ID != breedID {
			t.Errorf("Expected breed ID %d, got %d", breedID, breed.ID)
		}
	}
}