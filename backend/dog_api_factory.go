package integration

import (
	"fmt"
	"log"
	"os"
)

// ClientType định nghĩa loại client cần sử dụng
type ClientType int

const (
	// MockClient sử dụng client giả lập
	MockClient ClientType = iota
	
	// RealClient sử dụng client thực tế kết nối với API
	RealClient
)

// DogAPIFactory là factory để tạo các client Dog API
type DogAPIFactory struct {
	clientType ClientType
	apiKey     string
}

// NewDogAPIFactory tạo mới factory với loại client được chỉ định
func NewDogAPIFactory(clientType ClientType, apiKey string) *DogAPIFactory {
	return &DogAPIFactory{
		clientType: clientType,
		apiKey:     apiKey,
	}
}

// CreateClient tạo một client mới dựa trên loại đã cấu hình
func (f *DogAPIFactory) CreateClient() (DogAPIClientInterface, error) {
	switch f.clientType {
	case MockClient:
		log.Println("Creating a mock Dog API client")
		return NewMockDogAPIClient(), nil
		
	case RealClient:
		if f.apiKey == "" {
			// Thử lấy API key từ biến môi trường nếu không được chỉ định
			f.apiKey = os.Getenv("DOG_API_KEY")
			if f.apiKey == "" {
				return nil, fmt.Errorf("API key is required for real Dog API client")
			}
		}
		
		log.Println("Creating a real Dog API client")
		return NewRealDogAPIClient(f.apiKey), nil
		
	default:
		return nil, fmt.Errorf("unknown client type: %d", f.clientType)
	}
}

// CreateDefaultClient tạo client với cấu hình mặc định dựa trên môi trường
func CreateDefaultClient() (DogAPIClientInterface, error) {
	// Lấy API key từ biến môi trường
	apiKey := os.Getenv("DOG_API_KEY")
	
	// Xác định loại client dựa trên môi trường
	clientType := MockClient
	if apiKey != "" && os.Getenv("USE_MOCK_DOG_API") != "true" {
		clientType = RealClient
	}
	
	// Tạo factory
	factory := NewDogAPIFactory(clientType, apiKey)
	
	// Tạo và trả về client
	return factory.CreateClient()
}