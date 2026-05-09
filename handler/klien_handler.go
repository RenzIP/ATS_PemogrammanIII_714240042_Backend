package handler

import (
	"strings"

	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"github.com/gofiber/fiber/v2"
)

func GetAllKlien(c *fiber.Ctx) error {
	params := listParams(c)
	data, total, err := repository.GetAllKlien(params)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data klien", err)
	}
	return sendList(c, "data klien berhasil diambil", data, params, total)
}

func GetKlienByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	data, err := repository.GetKlienByID(id)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data klien", err)
	}
	return sendOK(c, "data klien berhasil diambil", data)
}

func InsertKlien(c *fiber.Ctx) error {
	var payload model.Klien
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateKlien(payload, nil); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	payload.Nama = strings.TrimSpace(payload.Nama)
	payload.Email = strings.TrimSpace(payload.Email)
	payload.Telepon = strings.TrimSpace(payload.Telepon)
	payload.Alamat = strings.TrimSpace(payload.Alamat)

	data, err := repository.InsertKlien(&payload)
	if err != nil {
		return handleRepositoryError(c, "gagal menambahkan data klien", err)
	}
	return sendCreated(c, "data klien berhasil ditambahkan", data)
}

func UpdateKlien(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	var payload model.Klien
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateKlien(payload, &id); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	data, err := repository.UpdateKlien(id, &payload)
	if err != nil {
		return handleRepositoryError(c, "gagal mengubah data klien", err)
	}
	return sendOK(c, "data klien berhasil diubah", data)
}

func DeleteKlien(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	if err := repository.DeleteKlien(id); err != nil {
		return handleRepositoryError(c, "gagal menghapus data klien", err)
	}
	return sendOK(c, "data klien berhasil dihapus", nil)
}

func validateKlien(payload model.Klien, excludeID *uint) map[string]string {
	fields := map[string]string{}
	validateRequiredString(fields, "nama", payload.Nama, 3, 255)
	validateEmail(fields, payload.Email)
	validateOptionalString(fields, "telepon", payload.Telepon, 50)
	validateOptionalString(fields, "alamat", payload.Alamat, 1000)
	if _, exists := fields["email"]; !exists {
		if used, err := repository.KlienEmailExists(payload.Email, excludeID); err != nil {
			fields["email"] = err.Error()
		} else if used {
			fields["email"] = "email sudah digunakan"
		}
	}
	return fields
}
