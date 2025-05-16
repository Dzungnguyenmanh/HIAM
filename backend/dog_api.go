package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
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

// DogImage represents a dog image returned from the Dog API
type DogImage struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// DogAPIClient is a client for the Dog API
type DogAPIClient struct {
	BaseURL    string
	HTTPClient *http.Client
	APIKey     string
}

// DogAPIClientInterface is an interface for the Dog API client
type DogAPIClientInterface interface {
	GetBreeds() ([]DogBreed, error)
	GetBreedByID(id int) (*DogBreed, error)
	GetRandomImage() (*DogImage, error)
	GetBreedImages(breedID int) ([]DogImage, error)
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

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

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

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var breed DogBreed
	if err := json.NewDecoder(resp.Body).Decode(&breed); err != nil {
		return nil, err
	}

	return &breed, nil
}

// GetRandomImage fetches a random dog image from the Dog API
func (c *DogAPIClient) GetRandomImage() (*DogImage, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/images/search", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var images []DogImage
	if err := json.NewDecoder(resp.Body).Decode(&images); err != nil {
		return nil, err
	}

	if len(images) == 0 {
		return nil, fmt.Errorf("no images returned")
	}

	return &images[0], nil
}

// GetBreedImages fetches images for a specific dog breed
func (c *DogAPIClient) GetBreedImages(breedID int) ([]DogImage, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/images/search", nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("breed_id", fmt.Sprintf("%d", breedID))
	q.Add("limit", "10")
	req.URL.RawQuery = q.Encode()

	req.Header.Set("x-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var images []DogImage
	if err := json.NewDecoder(resp.Body).Decode(&images); err != nil {
		return nil, err
	}

	return images, nil
}