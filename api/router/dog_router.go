package router

import (
	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/pkg/integration"
)

// RegisterDogRoutes registers dog routes with the given router group
func RegisterDogRoutes(router *gin.RouterGroup, dogClient integration.DogAPIClientInterface) {
	dogHandler := handler.NewDogHandler(dogClient)

	dogs := router.Group("/dogs")
	{
		dogs.GET("", dogHandler.GetBreeds)
		dogs.GET("/:id", dogHandler.GetBreedByID)
		dogs.GET("/image/random", dogHandler.GetRandomImage)
		dogs.GET("/:id/images", dogHandler.GetBreedImages)
	}
}