package integration

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// BaseDogAPIURL là URL cơ sở cho Dog API
	BaseDogAPIURL = "https://api.thedogapi.com/v1"
	
	// DefaultTimeout là thời gian chờ mặc định cho API requests
	DefaultTimeout = 10 * time.Second
	
	// DefaultLimit là giới hạn mặc định cho số lượng kết quả trả về
	DefaultLimit = 25
)

// RealDogAPIClient là cài đặt thực tế của Dog API client
type RealDogAPIClient struct {
	baseURL    string
	httpClient *http.Client
	apiKey     string
}

// NewRealDogAPIClient tạo một client thực tế mới
func NewRealDogAPIClient(apiKey string) *RealDogAPIClient {
	return &RealDogAPIClient{
		baseURL: BaseDogAPIURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		apiKey: apiKey,
	}
}

// GetBreeds lấy tất cả các giống chó từ API
func (c *RealDogAPIClient) GetBreeds() ([]DogBreed, error) {
	// Tạo URL request
	requestURL := fmt.Sprintf("%s/breeds", c.baseURL)
	
	// Tạo HTTP request
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Thêm header API key
	req.Header.Set("x-api-key", c.apiKey)
	
	// Gửi request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()
	
	// Kiểm tra status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}
	
	// Parse response
	var breeds []DogBreed
	if err := json.NewDecoder(resp.Body).Decode(&breeds); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}
	
	return breeds, nil
}

// GetBreedByID lấy thông tin về một giống chó cụ thể theo ID
func (c *RealDogAPIClient) GetBreedByID(id int) (*DogBreed, error) {
	// Tạo URL request
	requestURL := fmt.Sprintf("%s/breeds/%d", c.baseURL, id)
	
	// Tạo HTTP request
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Thêm header API key
	req.Header.Set("x-api-key", c.apiKey)
	
	// Gửi request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()
	
	// Kiểm tra status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}
	
	// Parse response
	var breed DogBreed
	if err := json.NewDecoder(resp.Body).Decode(&breed); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}
	
	return &breed, nil
}

// GetRandomImage lấy hình ảnh ngẫu nhiên về chó
func (c *RealDogAPIClient) GetRandomImage() (*DogImage, error) {
	// Tạo URL request
	requestURL := fmt.Sprintf("%s/images/search", c.baseURL)
	
	// Tạo HTTP request
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Thêm header API key
	req.Header.Set("x-api-key", c.apiKey)
	
	// Gửi request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()
	
	// Kiểm tra status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}
	
	// Parse response
	var images []DogImage
	if err := json.NewDecoder(resp.Body).Decode(&images); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}
	
	if len(images) == 0 {
		return nil, fmt.Errorf("no images returned")
	}
	
	return &images[0], nil
}

// GetBreedImages lấy hình ảnh cho một giống chó cụ thể
func (c *RealDogAPIClient) GetBreedImages(breedID int) ([]DogImage, error) {
	// Tạo URL request
	requestURL := fmt.Sprintf("%s/images/search", c.baseURL)
	
	// Thêm query parameters
	params := url.Values{}
	params.Add("breed_id", strconv.Itoa(breedID))
	params.Add("limit", strconv.Itoa(DefaultLimit))
	
	// Thêm query string vào URL
	requestURL = fmt.Sprintf("%s?%s", requestURL, params.Encode())
	
	// Tạo HTTP request
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Thêm header API key
	req.Header.Set("x-api-key", c.apiKey)
	
	// Gửi request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()
	
	// Kiểm tra status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}
	
	// Parse response
	var images []DogImage
	if err := json.NewDecoder(resp.Body).Decode(&images); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}
	
	return images, nil
}

// SetTimeout thiết lập thời gian chờ cho HTTP client
func (c *RealDogAPIClient) SetTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}

// SetBaseURL thiết lập URL cơ sở khác (hữu ích cho môi trường test)
func (c *RealDogAPIClient) SetBaseURL(baseURL string) {
	c.baseURL = baseURL
}

// GetAPIUsage lấy thông tin về việc sử dụng API
func (c *RealDogAPIClient) GetAPIUsage() (map[string]interface{}, error) {
	// Tạo URL request
	requestURL := fmt.Sprintf("%s/votes", c.baseURL)
	
	// Tạo HTTP request
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	
	// Thêm header API key
	req.Header.Set("x-api-key", c.apiKey)
	
	// Gửi request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()
	
	// Kiểm tra status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}
	
	// Lấy thông tin headers
	headers := make(map[string]interface{})
	for k, v := range resp.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}
	
	// Lấy giới hạn sử dụng từ headers
	limitCount := resp.Header.Get("x-ratelimit-limit")
	limitRemaining := resp.Header.Get("x-ratelimit-remaining")
	
	// Parse các giới hạn thành số nếu có thể
	var limitCountInt, limitRemainingInt int
	if limitCount != "" {
		if count, err := strconv.Atoi(limitCount); err == nil {
			limitCountInt = count
		}
	}
	
	if limitRemaining != "" {
		if remaining, err := strconv.Atoi(limitRemaining); err == nil {
			limitRemainingInt = remaining
		}
	}
	
	// Trả về thông tin sử dụng API
	return map[string]interface{}{
		"limit": limitCountInt,
		"remaining": limitRemainingInt,
		"headers": headers,
	}, nil
}

// Debug ghi log thông tin để debug
func (c *RealDogAPIClient) Debug(enable bool) {
	if enable {
		log.Println("Dog API client debug mode enabled")
		log.Printf("Base URL: %s", c.baseURL)
		log.Printf("API Key length: %d", len(c.apiKey))
		log.Printf("Timeout: %v", c.httpClient.Timeout)
	}
}