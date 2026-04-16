package platform

import (
	"github.com/gofiber/fiber/v2"
)

// Response is the standard API response envelope.
type Response struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Error      interface{} `json:"error"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// RespondOK sends a successful response with data.
func RespondOK(c *fiber.Ctx, data interface{}) error {
	return c.JSON(Response{
		Success: true,
		Data:    data,
		Error:   nil,
	})
}

// RespondCreated sends a 201 response with data.
func RespondCreated(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Response{
		Success: true,
		Data:    data,
		Error:   nil,
	})
}

// RespondPaginated sends a successful response with data and pagination info.
func RespondPaginated(c *fiber.Ctx, data interface{}, pagination Pagination) error {
	return c.JSON(Response{
		Success:    true,
		Data:       data,
		Error:      nil,
		Pagination: &pagination,
	})
}

// RespondError sends an error response using an AppError.
func RespondError(c *fiber.Ctx, err *AppError) error {
	return c.Status(err.Code).JSON(Response{
		Success: false,
		Data:    nil,
		Error: fiber.Map{
			"code":    err.Code,
			"message": err.Message,
			"detail":  err.Detail,
		},
	})
}

// RespondNoContent sends a 204 No Content response.
func RespondNoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}
