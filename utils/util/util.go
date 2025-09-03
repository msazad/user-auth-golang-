package utils

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"

	"github.com/redis/go-redis/v9"
)

var (
	redisClient *redis.Client
	once        sync.Once
)

// InitRedis initializes the Redis client
func InitRedis() {
	once.Do(func() {

		redisHost := viper.GetString("redis.host") // Fetch from environment yaml
		redisPort := viper.GetString("redis.port")

		if redisHost == "" || redisPort == "" {
			log.Fatal(" Redis configuration is missing")
		}
		redisClient = redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
			Password: "", // Leave empty if no password
			DB:       0,  // Default DB
		})

		// Test Redis connection
		ctx := context.Background()
		_, err := redisClient.Ping(ctx).Result()
		if err != nil {
			log.Fatalf("Failed to connect to Redis: %v", err)
		}

		log.Println(" Connected to Redis successfully")
	})
}

// GetRedisClient returns the Redis client instance
func GetRedisClient() *redis.Client {
	if redisClient == nil {
		InitRedis()
	}
	return redisClient
}

//just for backup admin/role
// checkUserRole checks if the current user has the required role
// func CheckUserRole(c *gin.Context, requiredRole string) bool {

// 	roleInterface, exists := c.Get("userRole")

// 	if !exists {
// 		c.JSON(http.StatusInternalServerError, response.ErrorMessage(constant.INTERNALSERVERERROR, errors.New("role not found in context")))
// 		return false
// 	}

// 	role, ok := roleInterface.(string)
// 	fmt.Println(role)

// 	if !ok || role != requiredRole {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: You don't have permission to perform this action"})
// 		return false
// 	}

// 	return true
// }
