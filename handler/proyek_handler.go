package handler

import (
	"strings"

	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"github.com/gofiber/fiber/v2"
)

func GetAllProyek(c *fiber.Ctx) error {
	params := listParams(c)
	data, total, err := repository.GetAllProyek(params)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data proyek", err)
	}
	return sendList(c, "data proyek berhasil diambil", data, params, total)
}

func GetProyekByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	data, err := repository.GetProyekByID(id)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data proyek", err)
	}
	return sendOK(c, "data proyek berhasil diambil", data)
}

func InsertProyek(c *fiber.Ctx) error {
	var payload model.Proyek
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateProyek(payload); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	payload.Judul = strings.TrimSpace(payload.Judul)
	payload.Deskripsi = strings.TrimSpace(payload.Deskripsi)
	data, err := repository.InsertProyek(&payload)
	if err != nil {
		return handleRepositoryError(c, "gagal menambahkan data proyek", err)
	}
	return sendCreated(c, "data proyek berhasil ditambahkan", data)
}

func UpdateProyek(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	var payload model.Proyek
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if fields := validateProyek(payload); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	payload.Judul = strings.TrimSpace(payload.Judul)
	payload.Deskripsi = strings.TrimSpace(payload.Deskripsi)
	data, err := repository.UpdateProyek(id, &payload)
	if err != nil {
		return handleRepositoryError(c, "gagal mengubah data proyek", err)
	}
	return sendOK(c, "data proyek berhasil diubah", data)
}

func DeleteProyek(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	if err := repository.DeleteProyek(id); err != nil {
		return handleRepositoryError(c, "gagal menghapus data proyek", err)
	}
	return sendOK(c, "data proyek berhasil dihapus", nil)
}

func validateProyek(payload model.Proyek) map[string]string {
	fields := map[string]string{}
	validateRequiredString(fields, "judul", payload.Judul, 3, 255)
	validateOptionalString(fields, "deskripsi", payload.Deskripsi, 2000)
	validateNonNegative(fields, "budget", payload.Budget)
	if payload.KlienID == 0 {
		fields["klien_id"] = "wajib diisi"
	} else if exists, err := repository.KlienExists(payload.KlienID); err != nil {
		fields["klien_id"] = err.Error()
	} else if !exists {
		fields["klien_id"] = "klien_id tidak ditemukan"
	}
	if payload.FreelancerID != nil {
		if exists, err := repository.FreelancerExists(*payload.FreelancerID); err != nil {
			fields["freelancer_id"] = err.Error()
		} else if !exists {
			fields["freelancer_id"] = "freelancer_id tidak ditemukan"
		}
	}
	if payload.Status == "" {
		fields["status"] = "wajib diisi"
	} else if !hasAllowedValue(payload.Status, model.ProjectStatusDraft, model.ProjectStatusOngoing, model.ProjectStatusCompleted, model.ProjectStatusCancelled) {
		fields["status"] = "nilai harus draft, ongoing, completed, atau cancelled"
	}
	return fields
}
