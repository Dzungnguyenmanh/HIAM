package integration

import (
	"errors"
	"sync"
)

// MockDogAPIClient là một cài đặt giả lập của Dog API client
type MockDogAPIClient struct {
	mu             sync.RWMutex
	breeds         []DogBreed
	images         map[int][]DogImage
	randomImages   []DogImage
	randomImageIdx int
	failureMode    bool
}

// NewMockDogAPIClient tạo một client giả lập mới với dữ liệu mẫu
func NewMockDogAPIClient() *MockDogAPIClient {
	client := &MockDogAPIClient{
		breeds: []DogBreed{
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
				Origin:      "Canada, United Kingdom",
				ReferenceID: "B1uW7l5VX",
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
				Origin:      "Germany",
				ReferenceID: "SJyBfg5NX",
			},
			{
				ID:   3,
				Name: "Golden Retriever",
				Weight: BreedWeight{
					Imperial: "55 - 75",
					Metric:   "25 - 34",
				},
				Height: BreedHeight{
					Imperial: "21.5 - 24",
					Metric:   "55 - 61",
				},
				BreedGroup:  "Sporting",
				LifeSpan:    "10 - 12 years",
				Temperament: "Intelligent, Kind, Reliable, Friendly, Trustworthy, Confident",
				Origin:      "United Kingdom",
				ReferenceID: "HJGlug5VX",
			},
		},
		images:         make(map[int][]DogImage),
		randomImageIdx: 0,
		failureMode:    false,
	}

	// Thêm dữ liệu hình ảnh mẫu
	client.images[1] = []DogImage{
		{
			ID:     "lab-img-1",
			URL:    "https://example.com/labrador1.jpg",
			Width:  800,
			Height: 600,
		},
		{
			ID:     "lab-img-2",
			URL:    "https://example.com/labrador2.jpg",
			Width:  1024,
			Height: 768,
		},
	}

	client.images[2] = []DogImage{
		{
			ID:     "gs-img-1",
			URL:    "https://example.com/german-shepherd1.jpg",
			Width:  800,
			Height: 600,
		},
		{
			ID:     "gs-img-2",
			URL:    "https://example.com/german-shepherd2.jpg",
			Width:  1024,
			Height: 768,
		},
	}

	client.images[3] = []DogImage{
		{
			ID:     "gr-img-1",
			URL:    "https://example.com/golden-retriever1.jpg",
			Width:  800,
			Height: 600,
		},
		{
			ID:     "gr-img-2",
			URL:    "https://example.com/golden-retriever2.jpg",
			Width:  1024,
			Height: 768,
		},
	}

	client.randomImages = []DogImage{
		{
			ID:     "random-img-1",
			URL:    "https://example.com/random-dog1.jpg",
			Width:  800,
			Height: 600,
		},
		{
			ID:     "random-img-2",
			URL:    "https://example.com/random-dog2.jpg",
			Width:  1024,
			Height: 768,
		},
		{
			ID:     "random-img-3",
			URL:    "https://example.com/random-dog3.jpg",
			Width:  640,
			Height: 480,
		},
	}

	return client
}

// SetFailureMode thiết lập chế độ lỗi cho client
func (m *MockDogAPIClient) SetFailureMode(fail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failureMode = fail
}

// GetBreeds trả về tất cả các giống chó
func (m *MockDogAPIClient) GetBreeds() ([]DogBreed, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.failureMode {
		return nil, errors.New("mock API error: failed to get breeds")
	}

	// Trả về bản sao để tránh sửa đổi dữ liệu nội bộ
	result := make([]DogBreed, len(m.breeds))
	copy(result, m.breeds)
	return result, nil
}

// GetBreedByID trả về giống chó theo ID
func (m *MockDogAPIClient) GetBreedByID(id int) (*DogBreed, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.failureMode {
		return nil, errors.New("mock API error: failed to get breed by ID")
	}

	for _, breed := range m.breeds {
		if breed.ID == id {
			breedCopy := breed // Tạo bản sao
			return &breedCopy, nil
		}
	}

	return nil, errors.New("breed not found")
}

// GetRandomImage trả về hình ảnh ngẫu nhiên
func (m *MockDogAPIClient) GetRandomImage() (*DogImage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.failureMode {
		return nil, errors.New("mock API error: failed to get random image")
	}

	if len(m.randomImages) == 0 {
		return nil, errors.New("no random images available")
	}

	// Lấy hình ảnh hiện tại và tăng chỉ số cho lần sau
	image := m.randomImages[m.randomImageIdx]
	m.randomImageIdx = (m.randomImageIdx + 1) % len(m.randomImages)

	imageCopy := image // Tạo bản sao
	return &imageCopy, nil
}

// GetBreedImages trả về hình ảnh cho một giống chó cụ thể
func (m *MockDogAPIClient) GetBreedImages(breedID int) ([]DogImage, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.failureMode {
		return nil, errors.New("mock API error: failed to get breed images")
	}

	images, ok := m.images[breedID]
	if !ok {
		return nil, errors.New("no images found for breed")
	}

	// Trả về bản sao để tránh sửa đổi dữ liệu nội bộ
	result := make([]DogImage, len(images))
	copy(result, images)
	return result, nil
}

// AddBreed thêm giống chó mới (phương thức chỉ dành cho mục đích kiểm tra)
func (m *MockDogAPIClient) AddBreed(breed DogBreed) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.breeds = append(m.breeds, breed)
}

// AddBreedImage thêm hình ảnh mới cho một giống chó (phương thức chỉ dành cho mục đích kiểm tra)
func (m *MockDogAPIClient) AddBreedImage(breedID int, image DogImage) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.images[breedID] = append(m.images[breedID], image)
}

// ClearBreeds xóa tất cả giống chó (phương thức chỉ dành cho mục đích kiểm tra)
func (m *MockDogAPIClient) ClearBreeds() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.breeds = []DogBreed{}
}

// ClearImages xóa tất cả hình ảnh (phương thức chỉ dành cho mục đích kiểm tra)
func (m *MockDogAPIClient) ClearImages() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.images = make(map[int][]DogImage)
}