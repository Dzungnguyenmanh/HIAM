package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/user-management/pkg/integration"
)

// DogAPICredentialHelper giúp quản lý thông tin xác thực cho Dog API
type DogAPICredentialHelper struct {
	apiKey        string
	isKeyVerified bool
}

// NewDogAPICredentialHelper tạo một helper mới
func NewDogAPICredentialHelper() *DogAPICredentialHelper {
	return &DogAPICredentialHelper{
		apiKey:        os.Getenv("DOG_API_KEY"),
		isKeyVerified: false,
	}
}

// HasAPIKey kiểm tra xem đã có API key chưa
func (h *DogAPICredentialHelper) HasAPIKey() bool {
	return h.apiKey != "" && len(strings.TrimSpace(h.apiKey)) > 5
}

// SetAPIKey thiết lập API key
func (h *DogAPICredentialHelper) SetAPIKey(apiKey string) {
	h.apiKey = apiKey
	h.isKeyVerified = false
	
	// Cập nhật biến môi trường để các thành phần khác có thể sử dụng
	os.Setenv("DOG_API_KEY", apiKey)
}

// VerifyAPIKey kiểm tra xem API key có hợp lệ không
func (h *DogAPICredentialHelper) VerifyAPIKey() (bool, error) {
	if !h.HasAPIKey() {
		return false, fmt.Errorf("no API key provided")
	}
	
	// Tạo client với API key hiện tại
	client := integration.NewRealDogAPIClient(h.apiKey)
	
	// Thử gọi một API đơn giản để kiểm tra key
	_, err := client.GetBreeds()
	if err != nil {
		return false, fmt.Errorf("API key verification failed: %w", err)
	}
	
	// Nếu không có lỗi, key hợp lệ
	h.isKeyVerified = true
	return true, nil
}

// GetAPIClient tạo client phù hợp dựa trên trạng thái hiện tại
func (h *DogAPICredentialHelper) GetAPIClient() integration.DogAPIClientInterface {
	if !h.HasAPIKey() {
		// Nếu không có API key, sử dụng mock client
		return integration.NewMockDogAPIClient()
	}
	
	// Nếu có API key, sử dụng real client
	return integration.NewRealDogAPIClient(h.apiKey)
}

// GetAPIClientWithFallback tạo client thực tế nếu có thể, nếu không thì fallback về mock
func (h *DogAPICredentialHelper) GetAPIClientWithFallback() integration.DogAPIClientInterface {
	if !h.HasAPIKey() {
		// Nếu không có API key, sử dụng mock client
		return integration.NewMockDogAPIClient()
	}
	
	// Tạo client thực tế
	realClient := integration.NewRealDogAPIClient(h.apiKey)
	
	// Kiểm tra xem client có hoạt động không
	if !h.isKeyVerified {
		// Thử xác minh key nếu chưa được xác minh
		ok, _ := h.VerifyAPIKey()
		if !ok {
			// Nếu xác minh thất bại, sử dụng mock client
			return integration.NewMockDogAPIClient()
		}
	}
	
	return realClient
}

// GetAPIKey trả về API key hiện tại
func (h *DogAPICredentialHelper) GetAPIKey() string {
	return h.apiKey
}

// IsKeyVerified kiểm tra xem key đã được xác minh chưa
func (h *DogAPICredentialHelper) IsKeyVerified() bool {
	return h.isKeyVerified
}