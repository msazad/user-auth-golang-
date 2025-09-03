package utils

import (
	"context"
	"fmt"
	"time"
)

// AllowSignupRateLimit checks if the given IP can perform a signup request.
// Example: maxAttempts = 3 in 1 minute
func AllowSignupRateLimit(ip string, maxAttempts int, window time.Duration) (bool, error) {
	key := fmt.Sprintf("signup:%s", ip)
	Ctx:=context.Background()

	// Increment counter
	count, err := redisClient.Incr(Ctx, key).Result()
	if err != nil {
		return false, err
	}

	if count == 1 {
		// First attempt → set expiration window
		redisClient.Expire(Ctx, key, window)
	}

	if int(count) > maxAttempts {
		return false, nil // blocked
	}

	return true, nil // allowed
}
