package catalog

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service}
}

func (h *Handler) AddMovie(c *fiber.Ctx) error {
	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Year        int    `json:"year"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{

			"error": "Invalid input",
		})
	}
	if err := h.service.AddMovie(
		body.Title,
		body.Description,
		body.Duration,
		body.Year,
	); err != nil {
		return c.Status(500).JSON(fiber.Map{

			"error": err.Error(),
		})
	}
	return c.SendStatus(201)

}

func (h *Handler) ListMovies(c *fiber.Ctx) error {
	movies, err := h.service.GetMovies()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch",
		})
	}
	return c.JSON(movies)
}

// ADMIN
func (h *Handler) AddSeries(c *fiber.Ctx) error {
	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	return h.service.Addseries(body.Title, body.Description)
}

func (h *Handler) AddSeason(c *fiber.Ctx) error {
	seriesID := c.Params("seriesId")

	var body struct {
		Number int `json:"number"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	return h.service.AddSeason(seriesID, body.Number)
}

func (h *Handler) AddEpisode(c *fiber.Ctx) error {
	seasonID := c.Params("seasonId")

	var body struct {
		Number   int    `json:"number"`
		Title    string `json:"title"`
		Duration int    `json:"duration"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	return h.service.AddEpisode(
		seasonID,
		body.Number,
		body.Title,
		body.Duration,
	)
}

// PUBLIC
func (h *Handler) ListSeries(c *fiber.Ctx) error {
	series, err := h.service.ListSeries()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed"})
	}
	return c.JSON(series)
}
