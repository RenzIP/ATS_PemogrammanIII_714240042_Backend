package repository

import (
	"ats-freelance-backend/model"
	"gorm.io/gorm"
)

func GetAllPembayaran(params ListParams) ([]model.Pembayaran, int64, error) {
	db, err := db()
	if err != nil {
		return nil, 0, err
	}

	params = normalizeListParams(params)
	query := db.Model(&model.Pembayaran{}).Preload("Proyek").Preload("Freelancer")
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.ProyekID != nil {
		query = query.Where("proyek_id = ?", *params.ProyekID)
	}
	if params.FreelancerID != nil {
		query = query.Where("freelancer_id = ?", *params.FreelancerID)
	}
	query = applySort(query, params.Sort, map[string]string{
		"id": "id", "jumlah": "jumlah", "status": "status", "paid_at": "paid_at", "created_at": "created_at",
	}, "created_at desc")

	var data []model.Pembayaran
	total, err := paginate(query, params, &data)
	return data, total, err
}

func GetPembayaranByID(id uint) (*model.Pembayaran, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Pembayaran
	err = firstOrNotFound(db.Preload("Proyek").Preload("Freelancer").First(&data, id))
	return &data, err
}

func InsertPembayaran(data *model.Pembayaran) (*model.Pembayaran, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	if err := db.Create(data).Error; err != nil {
		return nil, err
	}
	return GetPembayaranByID(data.ID)
}

func UpdatePembayaran(id uint, payload *model.Pembayaran) (*model.Pembayaran, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Pembayaran
	if err := db.First(&data, id).Error; err != nil {
		return nil, err
	}

	data.ProyekID = payload.ProyekID
	data.FreelancerID = payload.FreelancerID
	data.Jumlah = payload.Jumlah
	data.Status = payload.Status
	data.Metadata = payload.Metadata
	data.PaidAt = payload.PaidAt

	if err := db.Save(&data).Error; err != nil {
		return nil, err
	}
	return GetPembayaranByID(data.ID)
}

func DeletePembayaran(id uint) error {
	db, err := db()
	if err != nil {
		return err
	}
	result := db.Delete(&model.Pembayaran{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
