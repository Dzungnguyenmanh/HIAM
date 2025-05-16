package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/api/router"
	"github.com/user-management/pkg/integration"
)

// Ví dụ về cách tích hợp Dog API vào ứng dụng chính
func setupDogAPIIntegration(r *gin.Engine) {
	// Khởi tạo API group
	apiGroup := r.Group("/api")

	// Kiểm tra xem có API key không
	apiKey := os.Getenv("DOG_API_KEY")

	var dogClient integration.DogAPIClientInterface

	if apiKey == "" {
		log.Println("WARNING: No DOG_API_KEY environment variable found. Using mock client.")
		log.Println("To use the real Dog API, please set the DOG_API_KEY environment variable.")
		
		// Nếu không có API key, sử dụng mock client
		dogClient = integration.NewMockDogAPIClient()
	} else {
		log.Println("Using real Dog API client with provided API key.")
		
		// Nếu có API key, sử dụng real client
		dogClient = integration.NewRealDogAPIClient(apiKey)
	}

	// Đăng ký routes cho Dog API
	router.RegisterDogRoutes(apiGroup, dogClient)

	log.Println("Dog API integration setup complete. Endpoints available at /api/dogs/*")
}

// Mã demo để chạy Dog API như một dịch vụ độc lập
func runDogAPIDemo() {
	// Tạo router Gin
	r := gin.Default()

	// Thiết lập middleware và cấu hình cơ bản
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	// Tạo API factory
	dogAPIFactory := integration.NewDogAPIFactory(integration.MockClient, "")

	// Tạo client từ factory
	dogClient, err := dogAPIFactory.CreateClient()
	if err != nil {
		log.Fatalf("Failed to create Dog API client: %v", err)
	}

	// Tạo handler
	dogHandler := handler.NewDogHandler(dogClient)

	// Thiết lập routes
	api := r.Group("/api")
	dogs := api.Group("/dogs")
	{
		dogs.GET("", dogHandler.GetBreeds)
		dogs.GET("/:id", dogHandler.GetBreedByID)
		dogs.GET("/image/random", dogHandler.GetRandomImage)
		dogs.GET("/:id/images", dogHandler.GetBreedImages)
	}

	// Thêm route chính
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to the Dog API Demo",
			"endpoints": []string{
				"/api/dogs - Get all dog breeds",
				"/api/dogs/:id - Get a specific dog breed",
				"/api/dogs/image/random - Get a random dog image",
				"/api/dogs/:id/images - Get images for a specific dog breed",
			},
		})
	})

	// Chạy server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Dog API Demo server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Hàm ví dụ chạy rộng hơn để kiểm tra các tính năng của Dog API
func testDogAPIFeatures() {
	// Kiểm tra API key
	apiKey := os.Getenv("DOG_API_KEY")
	if apiKey == "" {
		fmt.Println("WARNING: DOG_API_KEY environment variable not set. Using mock client.")
		
		// Sử dụng mock client
		client := integration.NewMockDogAPIClient()
		
		// Lấy danh sách giống chó
		breeds, err := client.GetBreeds()
		if err != nil {
			fmt.Printf("Error getting breeds: %v\n", err)
			return
		}
		
		fmt.Printf("Found %d dog breeds (mock data)\n", len(breeds))
		for i, breed := range breeds {
			if i >= 3 {
				fmt.Println("...")
				break
			}
			fmt.Printf("  %d. %s (%s)\n", i+1, breed.Name, breed.BreedGroup)
		}
		
		// Lấy hình ảnh ngẫu nhiên
		image, err := client.GetRandomImage()
		if err != nil {
			fmt.Printf("Error getting random image: %v\n", err)
		} else {
			fmt.Printf("Random dog image: %s\n", image.URL)
		}
		
		return
	}
	
	// Nếu có API key, sử dụng real client
	fmt.Println("Using real Dog API client with provided API key.")
	client := integration.NewRealDogAPIClient(apiKey)
	
	// Lấy danh sách giống chó
	breeds, err := client.GetBreeds()
	if err != nil {
		fmt.Printf("Error getting breeds: %v\n", err)
		return
	}
	
	fmt.Printf("Found %d dog breeds\n", len(breeds))
	for i, breed := range breeds {
		if i >= 5 {
			fmt.Println("...")
			break
		}
		fmt.Printf("  %d. %s", i+1, breed.Name)
		if breed.BreedGroup != "" {
			fmt.Printf(" (%s)", breed.BreedGroup)
		}
		fmt.Println()
	}
	
	// Nếu có giống chó, lấy thông tin chi tiết về giống đầu tiên
	if len(breeds) > 0 {
		breed := breeds[0]
		fmt.Printf("\nDetails about %s:\n", breed.Name)
		fmt.Printf("  Weight: %s (metric: %s)\n", breed.Weight.Imperial, breed.Weight.Metric)
		fmt.Printf("  Height: %s (metric: %s)\n", breed.Height.Imperial, breed.Height.Metric)
		fmt.Printf("  Life span: %s\n", breed.LifeSpan)
		fmt.Printf("  Temperament: %s\n", breed.Temperament)
		if breed.Origin != "" {
			fmt.Printf("  Origin: %s\n", breed.Origin)
		}
		
		// Lấy hình ảnh cho giống chó này
		images, err := client.GetBreedImages(breed.ID)
		if err != nil {
			fmt.Printf("Error getting images for %s: %v\n", breed.Name, err)
		} else {
			fmt.Printf("\nFound %d images for %s\n", len(images), breed.Name)
			for i, img := range images {
				if i >= 3 {
					fmt.Println("...")
					break
				}
				fmt.Printf("  %d. %s (%dx%d)\n", i+1, img.URL, img.Width, img.Height)
			}
		}
	}
	
	// Lấy hình ảnh ngẫu nhiên
	image, err := client.GetRandomImage()
	if err != nil {
		fmt.Printf("\nError getting random image: %v\n", err)
	} else {
		fmt.Printf("\nRandom dog image: %s (%dx%d)\n", image.URL, image.Width, image.Height)
	}
}