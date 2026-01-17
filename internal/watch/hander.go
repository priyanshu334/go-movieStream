package watch

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service}
}

func (h *Handler) UpdateProgress(c *fiber.Ctx) error {
	var body struct {
		ProfileID   string `json:"profile_id"`
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
		Seconds     int    `json:"seconds"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}

	if err := h.service.UpdateProgress(
		body.ProfileID,
		body.ContentType,
		body.ContentID,
		body.Seconds,
	); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}

func (h *Handler) ContinueWatching(c *fiber.Ctx) error {
	profileID := c.Params("profileId")

	list, err := h.service.ContinueWatching(profileID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed"})
	}
	return c.JSON(list)
}
