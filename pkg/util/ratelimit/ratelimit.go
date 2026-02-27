package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redis *redis.Client
}

func NewRateLimiter(redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{redis: redisClient}
}

// RateLimitConfig defines rate limiting rules
type RateLimitConfig struct {
	MaxAttempts int
	Window      time.Duration
	BlockTime   time.Duration // How long to block after max attempts
}

// Common rate limit configurations
var (
	// Per IP address limits
	IPRequestLimit = RateLimitConfig{
		MaxAttempts: 5,
		Window:      15 * time.Minute, // expired after 15 minutes
		BlockTime:   1 * time.Hour,
	}

	// Per email/phone limits
	ContactRequestLimit = RateLimitConfig{
		MaxAttempts: 3,
		Window:      10 * time.Minute,
		BlockTime:   30 * time.Minute,
	}

	// Per user ID limits (for logged-in users)
	UserRequestLimit = RateLimitConfig{
		MaxAttempts: 10,
		Window:      1 * time.Hour,
		BlockTime:   2 * time.Hour,
	}

	// Verification attempt limits (checking codes)
	VerifyAttemptLimit = RateLimitConfig{
		MaxAttempts: 5,
		Window:      15 * time.Minute,
		BlockTime:   1 * time.Hour,
	}

	// Global limit per code type
	GlobalCodeTypeLimit = RateLimitConfig{
		MaxAttempts: 1000,
		Window:      1 * time.Hour,
		BlockTime:   0, // No block, just reject
	}
)

// CheckRateLimit checks if the action is allowed and increments counter
func (rl *RateLimiter) CheckRateLimit(ctx context.Context, key string, config RateLimitConfig) (bool, int, error) {
	// Check if blocked
	blockKey := fmt.Sprintf("blocked:%s", key)
	blocked, err := rl.redis.Exists(ctx, blockKey).Result()
	if err != nil {
		return false, 0, err
	}
	if blocked > 0 {
		ttl, _ := rl.redis.TTL(ctx, blockKey).Result()
		return false, 0, fmt.Errorf("rate limit exceeded, try again in %v", ttl.Round(time.Second))
	}

	// Increment counter
	countKey := fmt.Sprintf("ratelimit:%s", key)
	count, err := rl.redis.Incr(ctx, countKey).Result() // increment counter
	if err != nil {
		return false, 0, err
	}

	// Set expiry on first request
	if count == 1 {
		rl.redis.Expire(ctx, countKey, config.Window)
	}

	// Check if limit exceeded
	if count > int64(config.MaxAttempts) {
		// Block the key
		if config.BlockTime > 0 {
			rl.redis.SetEx(ctx, blockKey, "1", config.BlockTime)
		}
		// Delete the counter
		rl.redis.Del(ctx, countKey)
		return false, config.MaxAttempts, fmt.Errorf("rate limit exceeded")
	}

	remaining := config.MaxAttempts - int(count)
	return true, remaining, nil
}

func (rl *RateLimiter) ResetRateLimit(ctx context.Context, key string) error {
	countKey := fmt.Sprintf("ratelimit:%s", key)
	return rl.redis.Del(ctx, countKey).Err()
}

// --------------------- USE THIS FOR CHECK MULTI RATE LIMIT --------------------- //

// RateLimitKeys generates keys for different rate limit types
type RateLimitKeys struct {
	IP       string
	Email    string
	Phone    string
	UserID   string
	CodeType string
}

func GenerateRateLimitKeys(ip, email, phone string, userID *uint64, codeType string) RateLimitKeys {
	keys := RateLimitKeys{
		IP:       fmt.Sprintf("ip:%s", ip),
		CodeType: fmt.Sprintf("codetype:%s", codeType),
	}

	if email != "" {
		keys.Email = fmt.Sprintf("email:%s", email)
	}
	if phone != "" {
		keys.Phone = fmt.Sprintf("phone:%s", phone)
	}
	if userID != nil {
		keys.UserID = fmt.Sprintf("user:%d", *userID)
	}

	return keys
}

// CheckAllLimits checks multiple rate limits and returns detailed error
func (rl *RateLimiter) CheckAllLimits(ctx context.Context, keys RateLimitKeys) error {
	// Check IP limit
	if allowed, _, err := rl.CheckRateLimit(ctx, keys.IP, IPRequestLimit); !allowed {
		return fmt.Errorf("IP rate limit: %w", err)
	}

	// Check email limit if provided
	if keys.Email != "" {
		if allowed, _, err := rl.CheckRateLimit(ctx, keys.Email, ContactRequestLimit); !allowed {
			return fmt.Errorf("email rate limit: %w", err)
		}
	}

	// Check phone limit if provided
	if keys.Phone != "" {
		if allowed, _, err := rl.CheckRateLimit(ctx, keys.Phone, ContactRequestLimit); !allowed {
			return fmt.Errorf("phone rate limit: %w", err)
		}
	}

	// Check user limit if provided
	if keys.UserID != "" {
		if allowed, _, err := rl.CheckRateLimit(ctx, keys.UserID, UserRequestLimit); !allowed {
			return fmt.Errorf("user rate limit: %w", err)
		}
	}

	// Check global code type limit
	if allowed, _, _ := rl.CheckRateLimit(ctx, keys.CodeType, GlobalCodeTypeLimit); !allowed {
		return fmt.Errorf("service busy, please try again later")
	}

	return nil
}
