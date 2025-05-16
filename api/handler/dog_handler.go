package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/user-management/pkg/integration"
)

// DogHandler handles requests for dog-related endpoints
type DogHandler struct {
	dogClient integration.DogAPIClientInterface
}

// NewDogHandler creates a new dog handler
func NewDogHandler(dogClient integration.DogAPIClientInterface) *DogHandler {
	return &DogHandler{
		dogClient: dogClient,
	}
}

// GetBreeds returns all dog breeds
func (h *DogHandler) GetBreeds(c *gin.Context) {
	breeds, err := h.dogClient.GetBreeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get dog breeds: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    breeds,
	})
}

// GetBreedByID returns a dog breed by ID
func (h *DogHandler) GetBreedByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid breed ID format",
		})
		return
	}

	breed, err := h.dogClient.GetBreedByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get dog breed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    breed,
	})
}

// GetRandomImage returns a random dog image
func (h *DogHandler) GetRandomImage(c *gin.Context) {
	image, err := h.dogClient.GetRandomImage()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get random dog image: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    image,
	})
}

// GetBreedImages returns images for a specific dog breed
func (h *DogHandler) GetBreedImages(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid breed ID format",
		})
		return
	}

	images, err := h.dogClient.GetBreedImages(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get breed images: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    images,
	})
}