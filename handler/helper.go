package handler

import (
	"encoding/json"
	"errors"
	"net/mail"
	"strconv"
	"strings"

	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"github.com/gofiber/fiber/v2"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func sendOK(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(model.Response{Message: message, Data: data})
}

func sendList(c *fiber.Ctx, message string, data interface{}, params repository.ListParams, total int64) error {
	return c.JSON(model.Response{
		Message: message,
		Data:    data,
		Meta: &model.Meta{
			Page:  params.Page,
			Limit: params.Limit,
			Total: total,
		},
	})
}

func sendCreated(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(model.Response{Message: message, Data: data})
}

func sendError(c *fiber.Ctx, status int, code string, message string, err error) error {
	detail := model.ErrorResponse{Code: code, Message: message}
	if err != nil {
		detail.Message = err.Error()
	}
	return c.Status(status).JSON(model.Response{
		Message: message,
		Error:   detail,
	})
}

func sendValidationError(c *fiber.Ctx, fields map[string]string) error {
	return c.Status(fiber.StatusBadRequest).JSON(model.Response{
		Message: "validasi input gagal",
		Error: model.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "validasi input gagal",
			Fields:  fields,
		},
	})
}

func handleRepositoryError(c *fiber.Ctx, action string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return sendError(c, fiber.StatusNotFound, "NOT_FOUND", "data tidak ditemukan", nil)
	}
	if errors.Is(err, repository.ErrDatabaseUnavailable) {
		return sendError(c, fiber.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "database belum tersedia", err)
	}
	return sendError(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", action, err)
}

func parseID(c *fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	return uint(id), err
}

func listParams(c *fiber.Ctx) repository.ListParams {
	params := repository.ListParams{
		Page:   c.QueryInt("page", 1),
		Limit:  c.QueryInt("limit", 10),
		Search: c.Query("search"),
		Status: c.Query("status"),
		Sort:   c.Query("sort"),
	}

	if value := c.Query("klien_id"); value != "" {
		if id, err := strconv.ParseUint(value, 10, 64); err == nil {
			parsed := uint(id)
			params.KlienID = &parsed
		}
	}
	if value := c.Query("freelancer_id"); value != "" {
		if id, err := strconv.ParseUint(value, 10, 64); err == nil {
			parsed := uint(id)
			params.FreelancerID = &parsed
		}
	}
	if value := c.Query("proyek_id"); value != "" {
		if id, err := strconv.ParseUint(value, 10, 64); err == nil {
			parsed := uint(id)
			params.ProyekID = &parsed
		}
	}

	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	return params
}

func validateRequiredString(fields map[string]string, key string, value string, min int, max int) {
	value = strings.TrimSpace(value)
	if value == "" {
		fields[key] = "wajib diisi"
		return
	}
	if len(value) < min {
		fields[key] = "minimal " + strconv.Itoa(min) + " karakter"
		return
	}
	if len(value) > max {
		fields[key] = "maksimal " + strconv.Itoa(max) + " karakter"
	}
}

func validateOptionalString(fields map[string]string, key string, value string, max int) {
	if len(strings.TrimSpace(value)) > max {
		fields[key] = "maksimal " + strconv.Itoa(max) + " karakter"
	}
}

func validateEmail(fields map[string]string, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		fields["email"] = "wajib diisi"
		return
	}
	if len(value) > 255 {
		fields["email"] = "maksimal 255 karakter"
		return
	}
	if _, err := mail.ParseAddress(value); err != nil {
		fields["email"] = "format email tidak valid"
	}
}

func validateNonNegative(fields map[string]string, key string, value int64) {
	if value < 0 {
		fields[key] = "tidak boleh negatif"
	}
}

func hasAllowedValue(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

func normalizeJSON(value datatypes.JSON) (datatypes.JSON, error) {
	if len(value) == 0 {
		return nil, nil
	}
	if !json.Valid(value) {
		return nil, errors.New("metadata harus berupa JSON valid")
	}
	return value, nil
}
