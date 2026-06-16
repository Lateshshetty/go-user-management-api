package middleware

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
)

var requestCounter uint64

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get("X-Request-ID")
		if id == "" {
			next := atomic.AddUint64(&requestCounter, 1)
			id = fmt.Sprintf("%d-%d", time.Now().UnixNano(), next)
		}

		c.Set("X-Request-ID", id)
		c.Locals("request_id", id)

		return c.Next()
	}
}
