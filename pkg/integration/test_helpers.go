package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestConfig chứa cấu hình cho các test tích hợp
type TestConfig struct {
	APIKey          string
	UseMockServer   bool
	MockServerURL   string
	mockServer      *httptest.Server
	originalEnvVars map[string]string
}

// NewTestConfig tạo cấu hình test mới
func NewTestConfig() *TestConfig {
	return &TestConfig{
		APIKey:        os.Getenv("DOG_API_KEY"),
		UseMockServer: os.Getenv("DOG_API_KEY") == "",
		originalEnvVars: map[string]string{
			"DOG_API_KEY":       os.Getenv("DOG_API_KEY"),
			"USE_MOCK_DOG_API":  os.Getenv("USE_MOCK_DOG_API"),
		},
	}
}

// Setup thiết lập môi trường test
func (c *TestConfig) Setup(t *testing.T) {
	if c.UseMockServer {
		// Tạo mock server nếu cần
		c.mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Xử lý các request tới mock server
			switch r.URL.Path {
			case "/breeds":
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[
					{
						"id": 1,
						"name": "Labrador Retriever",
						"weight": {"imperial": "55 - 80", "metric": "25 - 36"},
						"height": {"imperial": "21.5 - 24.5", "metric": "55 - 62"},
						"breed_group": "Sporting",
						"life_span": "10 - 13 years",
						"temperament": "Kind, Outgoing, Agile, Gentle, Intelligent, Trusting, Even Tempered",
						"origin": "Canada, United Kingdom",
						"reference_image_id": "B1uW7l5VX"
					},
					{
						"id": 2,
						"name": "German Shepherd",
						"weight": {"imperial": "50 - 90", "metric": "23 - 41"},
						"height": {"imperial": "22 - 26", "metric": "56 - 66"},
						"breed_group": "Herding",
						"life_span": "10 - 12 years",
						"temperament": "Alert, Loyal, Obedient, Curious, Confident, Intelligent, Watchful, Courageous",
						"origin": "Germany",
						"reference_image_id": "SJyBfg5NX"
					}
				]`)
				
			case "/breeds/1":
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `{
					"id": 1,
					"name": "Labrador Retriever",
					"weight": {"imperial": "55 - 80", "metric": "25 - 36"},
					"height": {"imperial": "21.5 - 24.5", "metric": "55 - 62"},
					"breed_group": "Sporting",
					"life_span": "10 - 13 years",
					"temperament": "Kind, Outgoing, Agile, Gentle, Intelligent, Trusting, Even Tempered",
					"origin": "Canada, United Kingdom",
					"reference_image_id": "B1uW7l5VX"
				}`)
				
			case "/images/search":
				w.Header().Set("Content-Type", "application/json")
				
				// Xử lý tham số query
				q := r.URL.Query()
				breedID := q.Get("breed_id")
				
				if breedID == "1" {
					// Trả về hình ảnh cho breed ID 1
					fmt.Fprintln(w, `[
						{
							"id": "lab-img-1",
							"url": "https://example.com/labrador1.jpg",
							"width": 800,
							"height": 600
						},
						{
							"id": "lab-img-2",
							"url": "https://example.com/labrador2.jpg",
							"width": 1024,
							"height": 768
						}
					]`)
				} else {
					// Trả về hình ảnh ngẫu nhiên
					fmt.Fprintln(w, `[
						{
							"id": "random-img-1",
							"url": "https://example.com/random-dog1.jpg",
							"width": 800,
							"height": 600
						}
					]`)
				}
				
			default:
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintln(w, `{"message": "Not found"}`)
			}
		}))
		
		// Lưu URL của mock server
		c.MockServerURL = c.mockServer.URL
		
		// Thiết lập biến môi trường
		os.Setenv("DOG_API_KEY", "mock-api-key")
		os.Setenv("USE_MOCK_DOG_API", "true")
		
		t.Logf("Test mock server running at %s", c.MockServerURL)
	}
}

// Teardown dọn dẹp sau khi test
func (c *TestConfig) Teardown() {
	// Dừng mock server nếu đang chạy
	if c.mockServer != nil {
		c.mockServer.Close()
		c.mockServer = nil
	}
	
	// Khôi phục biến môi trường
	for key, value := range c.originalEnvVars {
		os.Setenv(key, value)
	}
}

// CreateTestClient tạo client thích hợp cho test
func (c *TestConfig) CreateTestClient() DogAPIClientInterface {
	var client DogAPIClientInterface
	
	if c.UseMockServer {
		// Sử dụng client thực tế nhưng với mock server
		realClient := NewRealDogAPIClient("mock-api-key")
		realClient.SetBaseURL(c.MockServerURL)
		client = realClient
	} else if c.APIKey != "" {
		// Sử dụng client thực tế với API key thật
		client = NewRealDogAPIClient(c.APIKey)
	} else {
		// Fallback to mock client
		client = NewMockDogAPIClient()
	}
	
	return client
}

// SkipIfNoAPIKey bỏ qua test nếu không có API key
func SkipIfNoAPIKey(t *testing.T) {
	if os.Getenv("DOG_API_KEY") == "" {
		t.Skip("DOG_API_KEY environment variable not set")
	}
}

// RunIntegrationTest chạy test tích hợp với cấu hình thích hợp
func RunIntegrationTest(t *testing.T, testFunc func(t *testing.T, client DogAPIClientInterface)) {
	// Bỏ qua nếu không chạy test tích hợp
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	// Tạo cấu hình test
	config := NewTestConfig()
	
	// Thiết lập môi trường test
	config.Setup(t)
	
	// Đảm bảo dọn dẹp sau khi test
	defer config.Teardown()
	
	// Tạo client
	client := config.CreateTestClient()
	
	// Chạy test
	testFunc(t, client)
}