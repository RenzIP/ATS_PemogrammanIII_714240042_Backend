package handler

import (
	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"github.com/gofiber/fiber/v2"
)

func GetAllPembayaran(c *fiber.Ctx) error {
	params := listParams(c)
	data, total, err := repository.GetAllPembayaran(params)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data pembayaran", err)
	}
	return sendList(c, "data pembayaran berhasil diambil", data, params, total)
}

func GetPembayaranByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	data, err := repository.GetPembayaranByID(id)
	if err != nil {
		return handleRepositoryError(c, "gagal mengambil data pembayaran", err)
	}
	return sendOK(c, "data pembayaran berhasil diambil", data)
}

func InsertPembayaran(c *fiber.Ctx) error {
	var payload model.Pembayaran
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if normalized, err := normalizeJSON(payload.Metadata); err != nil {
		return sendValidationError(c, map[string]string{"metadata": err.Error()})
	} else {
		payload.Metadata = normalized
	}
	if fields := validatePembayaran(payload); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	data, err := repository.InsertPembayaran(&payload)
	if err != nil {
		return handleRepositoryError(c, "gagal menambahkan data pembayaran", err)
	}
	return sendCreated(c, "data pembayaran berhasil ditambahkan", data)
}

func UpdatePembayaran(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	var payload model.Pembayaran
	if err := c.BodyParser(&payload); err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "payload tidak valid", err)
	}
	if normalized, err := normalizeJSON(payload.Metadata); err != nil {
		return sendValidationError(c, map[string]string{"metadata": err.Error()})
	} else {
		payload.Metadata = normalized
	}
	if fields := validatePembayaran(payload); len(fields) > 0 {
		return sendValidationError(c, fields)
	}

	data, err := repository.UpdatePembayaran(id, &payload)
	if err != nil {
		return handleRepositoryError(c, "gagal mengubah data pembayaran", err)
	}
	return sendOK(c, "data pembayaran berhasil diubah", data)
}

func DeletePembayaran(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return sendError(c, fiber.StatusBadRequest, "INVALID_ID", "id tidak valid", err)
	}
	if err := repository.DeletePembayaran(id); err != nil {
		return handleRepositoryError(c, "gagal menghapus data pembayaran", err)
	}
	return sendOK(c, "data pembayaran berhasil dihapus", nil)
}

func validatePembayaran(payload model.Pembayaran) map[string]string {
	fields := map[string]string{}
	if payload.ProyekID == 0 {
		fields["proyek_id"] = "wajib diisi"
	} else if exists, err := repository.ProyekExists(payload.ProyekID); err != nil {
		fields["proyek_id"] = err.Error()
	} else if !exists {
		fields["proyek_id"] = "proyek_id tidak ditemukan"
	}
	if payload.FreelancerID == 0 {
		fields["freelancer_id"] = "wajib diisi"
	} else if exists, err := repository.FreelancerExists(payload.FreelancerID); err != nil {
		fields["freelancer_id"] = err.Error()
	} else if !exists {
		fields["freelancer_id"] = "freelancer_id tidak ditemukan"
	}
	validateNonNegative(fields, "jumlah", payload.Jumlah)
	if payload.Status == "" {
		fields["status"] = "wajib diisi"
	} else if !hasAllowedValue(payload.Status, model.PaymentStatusPending, model.PaymentStatusCompleted, model.PaymentStatusFailed, model.PaymentStatusRefunded) {
		fields["status"] = "nilai harus pending, completed, failed, atau refunded"
	}
	return fields
}
