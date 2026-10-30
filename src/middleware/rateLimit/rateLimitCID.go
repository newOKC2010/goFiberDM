package ratelimit

import (
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RateLimitByCID - rate limit ตาม CID (ใช้กับ request-otp)
func RateLimitByCID(maxRequests int, duration time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body struct {
			CID string `json:"cid"`
		}
		if err := c.BodyParser(&body); err != nil || body.CID == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "ไม่พบ cid"})
		}

		now := time.Now()

		globalLock.Lock()
		lim, exists := cidLimits[body.CID]
		if !exists {
			lim = &UserRateLimit{count: 0, resetTime: now.Add(duration)}
			cidLimits[body.CID] = lim
		}
		globalLock.Unlock()

		lim.mu.Lock()
		defer lim.mu.Unlock()

		if now.After(lim.resetTime) {
			lim.count = 0
			lim.resetTime = now.Add(duration)
		}
		if lim.count >= maxRequests {
			log.Printf("Rate limit CID: %s path=%s", body.CID, c.Path())
			return c.Status(429).JSON(fiber.Map{
				"success": false,
				"message": fmt.Sprintf("เกินขีดจำกัด %d ครั้งต่อ %v", maxRequests, duration),
			})
		}
		lim.count++
		// คืน body กลับให้ handler ถัดไปอ่านได้
		c.Request().SetBody(c.Body())
		return c.Next()
	}
}
