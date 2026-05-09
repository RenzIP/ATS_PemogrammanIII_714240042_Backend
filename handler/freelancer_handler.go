package handler

import (
	"strings"

	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"github.com/gofiber/fiber/v2"
)

func GetAllFreelancers(c *fiber.Ctx) error {
	params := listParams(c)
	data, total, err := repository.GetAllFreelancers(params)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data freelancer", err)
	}
	return sendList(c, "data freelancer berhasil diambil", data, params, total)
}

func GetFreelancerByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	data, err := repository.GetFreelancerByID(id)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data freelancer", err)
	}
	return sendOK(c, "data freelancer berhasil diambil", data)
}

func InsertFreelancer(c *fiber.Ctx) error {
	var payload model.Freelancer
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateFreelancer(payload, nil); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	payload.Nama = strings.TrimSpace(payload.Nama)
	payload.Email = strings.TrimSpace(payload.Email)
	payload.Telepon = strings.TrimSpace(payload.Telepon)
	payload.Skill = strings.TrimSpace(payload.Skill)

	data, err := repository.InsertFreelancer(&payload)
	if err != nil {
		return handleRepositoryError(c, "gagal menambahkan data freelancer", err)
	}
	return sendCreated(c, "data freelancer berhasil ditambahkan", data)
}

func UpdateFreelancer(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	var payload model.Freelancer
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateFreelancer(payload, &id); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	data, err := repository.UpdateFreelancer(id, &payload)
	if err != nil {
		return handleRepositoryError(c, "gagal mengubah data freelancer", err)
	}
	return sendOK(c, "data freelancer berhasil diubah", data)
}

func DeleteFreelancer(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	if err := repository.DeleteFreelancer(id); err != nil {
		return handleRepositoryError(c, "gagal menghapus data freelancer", err)
	}
	return sendOK(c, "data freelancer berhasil dihapus", nil)
}

func validateFreelancer(payload model.Freelancer, excludeID *uint) map[string]string {
	fields := map[string]string{}
	validateRequiredString(fields, "nama", payload.Nama, 3, 255)
	validateEmail(fields, payload.Email)
	validateOptionalString(fields, "telepon", payload.Telepon, 50)
	validateOptionalString(fields, "skill", payload.Skill, 255)
	validateNonNegative(fields, "rate_per_hour", payload.RatePerHour)
	if _, exists := fields["email"]; !exists {
		if used, err := repository.FreelancerEmailExists(payload.Email, excludeID); err != nil {
			fields["email"] = err.Error()
		} else if used {
			fields["email"] = "email sudah digunakan"
		}
	}
	return fields
}
