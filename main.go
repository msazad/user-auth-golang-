// main.go
package main

import (
	"fmt"
	"log"
	"userauth/config"
	"userauth/migration"
	"userauth/routes"
	"userauth/src/repository"
	"userauth/utils/database"
	utils "userauth/utils/util"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    _ "userauth/docs" // this is important
)

func main() {
	// Load configuration first
	config.LoadConfig()

	// Connect to the database
	db := database.GetInstancePostgres()
	if db == nil {
		log.Fatal("Failed to initialize database connection")
		return
	}

	// Perform database migrations
	migration.Migration()

	// Initialize repository
	repository.PgSQLInit()

	// Initialize Redis (Using utils package)
	utils.InitRedis()
	//redisClient := utils.GetRedisClient()

	// Set up Gin router
	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	// Set up routes
	routes.SetupRoutes(router)
	
	// Get port from config
	port := viper.GetString("port")

	// Start the server
	log.Printf("Starting server on port %s", port)
	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
