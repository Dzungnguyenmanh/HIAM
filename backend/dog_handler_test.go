package test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/pkg/integration"
)

// MockDogAPIClient is a mock implementation of the Dog API client
type MockDogAPIClient struct {
	breeds     []integration.DogBreed
	breed      *integration.DogBreed
	image      *integration.DogImage
	images     []integration.DogImage
	shouldFail bool
}

// NewMockDogAPIClient creates a new mock Dog API client
func NewMockDogAPIClient() *MockDogAPIClient {
	return &MockDogAPIClient{
		breeds: []integration.DogBreed{
			{
				ID:   1,
				Name: "Labrador Retriever",
				Weight: integration.BreedWeight{
					Imperial: "55 - 80",
					Metric:   "25 - 36",
				},
				Height: integration.BreedHeight{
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
				Weight: integration.BreedWeight{
					Imperial: "50 - 90",
					Metric:   "23 - 41",
				},
				Height: integration.BreedHeight{
					Imperial: "22 - 26",
					Metric:   "56 - 66",
				},
				BreedGroup:  "Herding",
				LifeSpan:    "10 - 12 years",
				Temperament: "Alert, Loyal, Obedient, Curious, Confident, Intelligent, Watchful, Courageous",
			},
		},
		breed: &integration.DogBreed{
			ID:   1,
			Name: "Labrador Retriever",
			Weight: integration.BreedWeight{
				Imperial: "55 - 80",
				Metric:   "25 - 36",
			},
			Height: integration.BreedHeight{
				Imperial: "21.5 - 24.5",
				Metric:   "55 - 62",
			},
			BreedGroup:  "Sporting",
			LifeSpan:    "10 - 13 years",
			Temperament: "Kind, Outgoing, Agile, Gentle, Intelligent, Trusting, Even Tempered",
		},
		image: &integration.DogImage{
			ID:     "test-image-id",
			URL:    "https://example.com/test-image.jpg",
			Width:  800,
			Height: 600,
		},
		images: []integration.DogImage{
			{
				ID:     "test-image-id-1",
				URL:    "https://example.com/test-image-1.jpg",
				Width:  800,
				Height: 600,
			},
			{
				ID:     "test-image-id-2",
				URL:    "https://example.com/test-image-2.jpg",
				Width:  800,
				Height: 600,
			},
		},
		shouldFail: false,
	}
}

// GetBreeds returns mock breed data
func (m *MockDogAPIClient) GetBreeds() ([]integration.DogBreed, error) {
	if m.shouldFail {
		return nil, errors.New("mock error")
	}
	return m.breeds, nil
}

// GetBreedByID returns a mock breed
func (m *MockDogAPIClient) GetBreedByID(id int) (*integration.DogBreed, error) {
	if m.shouldFail {
		return nil, errors.New("mock error")
	}
	for _, breed := range m.breeds {
		if breed.ID == id {
			return &breed, nil
		}
	}
	return m.breed, nil
}

// GetRandomImage returns a mock image
func (m *MockDogAPIClient) GetRandomImage() (*integration.DogImage, error) {
	if m.shouldFail {
		return nil, errors.New("mock error")
	}
	return m.image, nil
}

// GetBreedImages returns mock images
func (m *MockDogAPIClient) GetBreedImages(breedID int) ([]integration.DogImage, error) {
	if m.shouldFail {
		return nil, errors.New("mock error")
	}
	return m.images, nil
}

// Test for DogHandler
func TestDogHandler_GetBreeds(t *testing.T) {
	// Create a mock client
	mockClient := NewMockDogAPIClient()
	
	// Create a handler with the mock client
	dogHandler := handler.NewDogHandler(mockClient)
	
	// Set up the router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/dogs", dogHandler.GetBreeds)
	
	// Test successful response
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/dogs", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	// Verify success field
	success, ok := response["success"].(bool)
	if !ok || !success {
		t.Errorf("Expected success to be true, got %v", success)
	}
	
	// Verify data field
	data, ok := response["data"].([]interface{})
	if !ok {
		t.Errorf("Expected data to be an array")
	}
	
	if len(data) != 2 {
		t.Errorf("Expected 2 breeds, got %d", len(data))
	}
	
	// Test error response
	mockClient.shouldFail = true
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestDogHandler_GetBreedByID(t *testing.T) {
	// Create a mock client
	mockClient := NewMockDogAPIClient()
	
	// Create a handler with the mock client
	dogHandler := handler.NewDogHandler(mockClient)
	
	// Set up the router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/dogs/:id", dogHandler.GetBreedByID)
	
	// Test successful response
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/dogs/1", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	// Verify success field
	success, ok := response["success"].(bool)
	if !ok || !success {
		t.Errorf("Expected success to be true, got %v", success)
	}
	
	// Verify data field
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Errorf("Expected data to be an object")
	}
	
	name, ok := data["name"].(string)
	if !ok || name != "Labrador Retriever" {
		t.Errorf("Expected breed name to be 'Labrador Retriever', got %s", name)
	}
	
	// Test error response
	mockClient.shouldFail = true
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs/1", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Test invalid ID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs/invalid", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestDogHandler_GetRandomImage(t *testing.T) {
	// Create a mock client
	mockClient := NewMockDogAPIClient()
	
	// Create a handler with the mock client
	dogHandler := handler.NewDogHandler(mockClient)
	
	// Set up the router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/dogs/image/random", dogHandler.GetRandomImage)
	
	// Test successful response
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/dogs/image/random", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	// Verify success field
	success, ok := response["success"].(bool)
	if !ok || !success {
		t.Errorf("Expected success to be true, got %v", success)
	}
	
	// Verify data field
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Errorf("Expected data to be an object")
	}
	
	url, ok := data["url"].(string)
	if !ok || url != "https://example.com/test-image.jpg" {
		t.Errorf("Expected image URL to be 'https://example.com/test-image.jpg', got %s", url)
	}
	
	// Test error response
	mockClient.shouldFail = true
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs/image/random", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestDogHandler_GetBreedImages(t *testing.T) {
	// Create a mock client
	mockClient := NewMockDogAPIClient()
	
	// Create a handler with the mock client
	dogHandler := handler.NewDogHandler(mockClient)
	
	// Set up the router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/dogs/:id/images", dogHandler.GetBreedImages)
	
	// Test successful response
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/dogs/1/images", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	// Check the response body
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Error unmarshaling response: %v", err)
	}
	
	// Verify success field
	success, ok := response["success"].(bool)
	if !ok || !success {
		t.Errorf("Expected success to be true, got %v", success)
	}
	
	// Verify data field
	data, ok := response["data"].([]interface{})
	if !ok {
		t.Errorf("Expected data to be an array")
	}
	
	if len(data) != 2 {
		t.Errorf("Expected 2 images, got %d", len(data))
	}
	
	// Test error response
	mockClient.shouldFail = true
	
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs/1/images", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Test invalid ID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/dogs/invalid/images", nil)
	router.ServeHTTP(w, req)
	
	// Check the response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}
}