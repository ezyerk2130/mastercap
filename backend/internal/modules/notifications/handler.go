package notifications

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
)

// Handler handles HTTP endpoints for the notifications module.
type Handler struct {
	service *Service
	cfg     *config.Config
}

// RegisterRoutes registers notification endpoints on the given routers.
func RegisterRoutes(public fiber.Router, protected fiber.Router, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	svc := NewService(pool, rdb, cfg)
	h := &Handler{service: svc, cfg: cfg}

	// Public webhook endpoint (verified by WhatsApp verify token).
	public.Get("/webhooks/whatsapp", h.VerifyWebhook)
	public.Post("/webhooks/whatsapp", h.HandleWebhook)
}

// VerifyWebhook handles Meta's GET verification challenge.
func (h *Handler) VerifyWebhook(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token == h.cfg.WhatsAppVerifyToken {
		return c.SendString(challenge)
	}
	return fiber.NewError(fiber.StatusForbidden, "verification failed")
}

// HandleWebhook processes incoming WhatsApp messages, parses commands, and routes
// them to the appropriate handler via the service layer.
func (h *Handler) HandleWebhook(c *fiber.Ctx) error {
	body := c.Body()

	cmd, err := ParseIncomingMessage(body)
	if err != nil {
		log.Error().Err(err).Msg("notifications: failed to parse incoming whatsapp message")
		// Return 200 to Meta so they don't retry on parse errors.
		return c.SendStatus(fiber.StatusOK)
	}

	// No actionable message in the payload (e.g., status update).
	if cmd == nil {
		return c.SendStatus(fiber.StatusOK)
	}

	// Handle the command asynchronously-ish: we process inline but always return 200
	// to Meta quickly. For production scale, this should be enqueued as an Asynq job.
	go func() {
		if err := h.service.HandleCommand(c.UserContext(), *cmd); err != nil {
			log.Error().Err(err).
				Str("from", cmd.From).
				Str("command", cmd.Command).
				Msg("notifications: failed to handle whatsapp command")
		}
	}()

	return c.SendStatus(fiber.StatusOK)
}
