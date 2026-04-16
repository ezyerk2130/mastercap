package platform

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// Pagination holds pagination parameters parsed from query strings.
type Pagination struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

// Offset returns the SQL OFFSET value for this pagination.
func (p *Pagination) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// TotalPages returns the total number of pages.
func (p *Pagination) TotalPages() int {
	if p.Total == 0 {
		return 0
	}
	pages := p.Total / p.PerPage
	if p.Total%p.PerPage > 0 {
		pages++
	}
	return pages
}

// ParsePagination extracts page and per_page from query parameters.
func ParsePagination(c *fiber.Ctx) Pagination {
	page := parseIntParam(c.Query("page"), DefaultPage)
	perPage := parseIntParam(c.Query("per_page"), DefaultPerPage)

	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	return Pagination{
		Page:    page,
		PerPage: perPage,
	}
}

func parseIntParam(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return val
}
